package horizon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// Client fetches operations from Horizon.
type Client struct {
	testnetURL string
	mainnetURL string
	httpClient *http.Client
	userAgent  string
}

// NewClient creates a new Horizon client.
func NewClient(testnetURL, mainnetURL, version string) *Client {
	return &Client{
		testnetURL: testnetURL,
		mainnetURL: mainnetURL,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		userAgent: fmt.Sprintf("poltergeist-astral/%s", version),
	}
}

// SetHTTPClient allows injecting a custom HTTP client (for testing).
func (c *Client) SetHTTPClient(client *http.Client) {
	c.httpClient = client
}

// SetHTTPTimeout sets the HTTP timeout
func (c *Client) SetHTTPTimeout(timeout time.Duration) {
	c.httpClient.Timeout = timeout
}

// FetchOperations fetches operations for an account.
// Returns operations, number scanned, truncated flag, and error.
func (c *Client) FetchOperations(ctx context.Context, network, account string, maxOps int) ([]Operation, int, bool, error) {
	if maxOps > 1000 {
		maxOps = 1000
	}

	baseURL := c.testnetURL
	if network == "mainnet" {
		baseURL = c.mainnetURL
	}

	var allOps []Operation
	scanned := 0
	truncated := false
	nextHref := fmt.Sprintf("%s/accounts/%s/operations?order=desc&limit=200&include_failed=true", baseURL, account)

	for len(allOps) < maxOps && nextHref != "" {
		if scanned >= maxOps {
			truncated = true
			break
		}

		// Resolve relative URLs against baseURL
		resolvedHref := nextHref
		if nextHref != "" && nextHref[0] == '/' {
			resolvedHref = baseURL + nextHref
		}

		ops, nextLink, err := c.fetchPage(ctx, resolvedHref)
		if err != nil {
			return nil, scanned, false, err
		}

		for _, op := range ops {
			if len(allOps) >= maxOps {
				truncated = true
				break
			}
			allOps = append(allOps, op)
			scanned++
		}

		if len(ops) < 200 || len(allOps) >= maxOps {
			if len(ops) == 200 && len(allOps) >= maxOps {
				truncated = true
			}
			// If there's a next link, it means there's more data on the server
			if nextLink != "" && len(allOps) < maxOps {
				truncated = true
			}
			break
		}

		nextHref = nextLink
	}

	// Sort by time ascending
	sort.Slice(allOps, func(i, j int) bool {
		return allOps[i].CreatedAt.Before(allOps[j].CreatedAt)
	})

	return allOps, scanned, truncated, nil
}

// fetchPage fetches a single page of operations with retry logic.
func (c *Client) fetchPage(ctx context.Context, href string) ([]Operation, string, error) {
	var lastErr error

	for attempt := 0; attempt <= 2; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(100 * time.Duration(attempt) * time.Millisecond):
			case <-ctx.Done():
				return nil, "", ctx.Err()
			}
		}

		req, err := http.NewRequestWithContext(ctx, "GET", href, nil)
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("User-Agent", c.userAgent)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = NewUpstreamError(fmt.Sprintf("network error: %v", err))
			if attempt < 2 {
				continue
			}
			return nil, "", lastErr
		}
		defer func() {
			_ = resp.Body.Close()
		}()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, "", NewUpstreamError(fmt.Sprintf("read error: %v", err))
		}

		switch resp.StatusCode {
		case 200:
			var respData OperationsResponse
			if err := json.Unmarshal(body, &respData); err != nil {
				return nil, "", NewUpstreamError(fmt.Sprintf("malformed JSON: %v", err))
			}
			nextHref := respData.Links.Next.Href
			return respData.Embedded.Records, nextHref, nil

		case 404:
			return nil, "", NewNotFoundError("account")

		case 429:
			retryAfter := resp.Header.Get("Retry-After")
			return nil, "", NewRateLimitError(retryAfter)

		case 500, 502, 503, 504:
			lastErr = NewUpstreamError(fmt.Sprintf("server error: %d", resp.StatusCode))
			if attempt < 2 {
				continue
			}
			return nil, "", lastErr

		default:
			return nil, "", NewUpstreamError(fmt.Sprintf("unexpected status: %d", resp.StatusCode))
		}
	}

	return nil, "", lastErr
}

package horizon

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// AccountMetadata contains enriched account information from Horizon
type AccountMetadata struct {
	ID                 string    `json:"id"`
	AccountID          string    `json:"account_id"`
	Balance            string    `json:"balance"`
	SequenceNum        string    `json:"sequence"`
	SubentryCount      int       `json:"subentry_count"`
	CreatedAt          time.Time `json:"created_at"`
	SignerCount        int       `json:"signer_count"`
	IsMultisig         bool      `json:"is_multisig"`
	InflationDest      string    `json:"inflation_dest,omitempty"`
	HomeDomain         string    `json:"home_domain,omitempty"`
	Flags              int       `json:"flags"`
	FetchedAt          time.Time `json:"fetched_at"`
	FetchError         string    `json:"fetch_error,omitempty"`
	HasValidHomeDomain bool      `json:"has_valid_home_domain"`
	HasInflationSet    bool      `json:"has_inflation_set"`
}

// FetchAccountMetadata fetches account metadata from Horizon
func (c *Client) FetchAccountMetadata(ctx context.Context, network, accountID string) (*AccountMetadata, error) {
	if network != "testnet" && network != "mainnet" {
		return nil, fmt.Errorf("invalid network: %s", network)
	}

	url := c.testnetURL
	if network == "mainnet" {
		url = c.mainnetURL
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/accounts/%s", url, accountID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch account metadata: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		var data map[string]interface{}
		if err := json.Unmarshal(body, &data); err != nil {
			return nil, fmt.Errorf("failed to parse account metadata: %w", err)
		}

		metadata := &AccountMetadata{
			AccountID: accountID,
			FetchedAt: time.Now().UTC(),
		}

		// Extract fields
		if id, ok := data["id"].(string); ok {
			metadata.ID = id
		}

		if balance, ok := data["balances"].([]interface{}); ok && len(balance) > 0 {
			if b, ok := balance[0].(map[string]interface{}); ok {
				if bal, ok := b["balance"].(string); ok {
					metadata.Balance = bal
				}
			}
		}

		if seq, ok := data["sequence"].(string); ok {
			metadata.SequenceNum = seq
		}

		if subcount, ok := data["subentry_count"].(float64); ok {
			metadata.SubentryCount = int(subcount)
		}

		if createdAt, ok := data["created_at"].(string); ok {
			if t, err := time.Parse(time.RFC3339, createdAt); err == nil {
				metadata.CreatedAt = t.UTC()
			}
		}

		// Count signers
		if signers, ok := data["signers"].([]interface{}); ok {
			metadata.SignerCount = len(signers)
			metadata.IsMultisig = len(signers) > 1
		}

		if inflationDest, ok := data["inflation_dest"].(string); ok {
			metadata.InflationDest = inflationDest
			metadata.HasInflationSet = inflationDest != ""
		}

		if homeDomain, ok := data["home_domain"].(string); ok {
			metadata.HomeDomain = homeDomain
			metadata.HasValidHomeDomain = homeDomain != ""
		}

		if flags, ok := data["flags"].(map[string]interface{}); ok {
			if authRequired, ok := flags["auth_required"].(bool); ok && authRequired {
				metadata.Flags |= 1
			}
			if authRevocable, ok := flags["auth_revocable"].(bool); ok && authRevocable {
				metadata.Flags |= 2
			}
			if clawbackEnabled, ok := flags["clawback_enabled"].(bool); ok && clawbackEnabled {
				metadata.Flags |= 4
			}
		}

		return metadata, nil

	case http.StatusNotFound:
		return nil, NewNotFoundError(accountID)

	case http.StatusTooManyRequests:
		retryAfter := resp.Header.Get("Retry-After")
		return nil, NewRateLimitError(retryAfter)

	default:
		return nil, NewUpstreamError(fmt.Sprintf("account metadata fetch failed with status %d", resp.StatusCode))
	}
}

// MetadataCache stores account metadata with TTL
type MetadataCache struct {
	cache map[string]*CachedMetadata
	ttl   time.Duration
}

// CachedMetadata holds cached account metadata with fetch timestamp.
type CachedMetadata struct {
	Data      *AccountMetadata
	FetchedAt time.Time
}

// NewMetadataCache creates a new metadata cache with given TTL
func NewMetadataCache(ttl time.Duration) *MetadataCache {
	return &MetadataCache{
		cache: make(map[string]*CachedMetadata),
		ttl:   ttl,
	}
}

// Get returns cached metadata if available and not expired
func (mc *MetadataCache) Get(cacheKey string) *AccountMetadata {
	cached, ok := mc.cache[cacheKey]
	if !ok {
		return nil
	}

	if time.Since(cached.FetchedAt) > mc.ttl {
		delete(mc.cache, cacheKey)
		return nil
	}

	return cached.Data
}

// Set stores metadata in cache
func (mc *MetadataCache) Set(cacheKey string, metadata *AccountMetadata) {
	mc.cache[cacheKey] = &CachedMetadata{
		Data:      metadata,
		FetchedAt: time.Now().UTC(),
	}
}

// Clear removes all cached entries
func (mc *MetadataCache) Clear() {
	mc.cache = make(map[string]*CachedMetadata)
}

// GetOrFetch returns cached metadata or fetches fresh data
func (mc *MetadataCache) GetOrFetch(ctx context.Context, client *Client, network, accountID string) (*AccountMetadata, error) {
	cacheKey := fmt.Sprintf("%s:%s", network, accountID)

	if cached := mc.Get(cacheKey); cached != nil {
		return cached, nil
	}

	metadata, err := client.FetchAccountMetadata(ctx, network, accountID)
	if err != nil {
		return nil, err
	}

	mc.Set(cacheKey, metadata)
	return metadata, nil
}

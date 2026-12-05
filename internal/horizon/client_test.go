package horizon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchOperationsPagination(t *testing.T) {
	t.Helper()

	// Build 3 pages of test data
	page1 := OperationsResponse{
		Links: struct {
			Next struct {
				Href string `json:"href"`
			} `json:"next"`
		}{},
	}
	page1.Links.Next.Href = "/page2"
	page1.Embedded.Records = make([]Operation, 200)
	for i := 0; i < 200; i++ {
		page1.Embedded.Records[i] = Operation{
			ID:                    "op1_" + string(rune(i)),
			Type:                  "payment",
			CreatedAt:             time.Now().Add(time.Duration(i) * time.Minute),
			TransactionHash:       "hash1",
			TransactionSuccessful: true,
			SourceAccount:         "GABC1234567890",
			Amount:                "100",
		}
	}

	page2 := OperationsResponse{}
	page2.Links.Next.Href = "/page3"
	page2.Embedded.Records = make([]Operation, 200)
	for i := 0; i < 200; i++ {
		page2.Embedded.Records[i] = Operation{
			ID:                    "op2_" + string(rune(i)),
			Type:                  "payment",
			CreatedAt:             time.Now().Add(time.Duration(200+i) * time.Minute),
			TransactionHash:       "hash2",
			TransactionSuccessful: true,
			SourceAccount:         "GABC1234567890",
			Amount:                "100",
		}
	}

	page3 := OperationsResponse{}
	page3.Links.Next.Href = "/page4"
	page3.Embedded.Records = make([]Operation, 100)
	for i := 0; i < 100; i++ {
		page3.Embedded.Records[i] = Operation{
			ID:                    "op3_" + string(rune(i)),
			Type:                  "payment",
			CreatedAt:             time.Now().Add(time.Duration(400+i) * time.Minute),
			TransactionHash:       "hash3",
			TransactionSuccessful: true,
			SourceAccount:         "GABC1234567890",
			Amount:                "100",
		}
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/page2" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(page2)
		} else if r.URL.Path == "/page3" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(page3)
		} else {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(page1)
		}
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	ops, scanned, truncated, err := client.FetchOperations(context.Background(), "testnet", "GABC1234567890", 1000)

	if err != nil {
		t.Fatalf("FetchOperations failed: %v", err)
	}
	if scanned != 500 {
		t.Errorf("scanned: got %d, want 500", scanned)
	}
	if !truncated {
		t.Error("truncated should be true (more data existed)")
	}
	if len(ops) != 500 {
		t.Errorf("ops count: got %d, want 500", len(ops))
	}
}

func TestFetchOperations404(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":"not found"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	_, _, _, err := client.FetchOperations(context.Background(), "testnet", "GNOTFOUND", 100)

	if err == nil {
		t.Fatal("expected error for 404")
	}
	herr, ok := err.(*HorizonError)
	if !ok || herr.Type != ErrTypeNotFound {
		t.Errorf("error type: got %T, want *HorizonError with ErrTypeNotFound", err)
	}
}

func TestFetchOperations429(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"detail":"rate limited"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	_, _, _, err := client.FetchOperations(context.Background(), "testnet", "GABC1234567890", 100)

	if err == nil {
		t.Fatal("expected error for 429")
	}
	herr, ok := err.(*HorizonError)
	if !ok || herr.Type != ErrTypeRateLimited {
		t.Errorf("error type: got %T, want *HorizonError with ErrTypeRateLimited", err)
	}
	if herr.RetryAfter != "60" {
		t.Errorf("RetryAfter: got %q, want %q", herr.RetryAfter, "60")
	}
}

func TestFetchOperations500Retry(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 2 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"detail":"error"}`))
			return
		}
		resp := OperationsResponse{}
		resp.Embedded.Records = []Operation{
			{
				ID:                    "op1",
				Type:                  "payment",
				CreatedAt:             time.Now(),
				TransactionHash:       "hash1",
				TransactionSuccessful: true,
				SourceAccount:         "GABC1234567890",
				Amount:                "100",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	ops, _, _, err := client.FetchOperations(context.Background(), "testnet", "GABC1234567890", 100)

	if err != nil {
		t.Fatalf("FetchOperations failed: %v", err)
	}
	if len(ops) != 1 {
		t.Errorf("ops count: got %d, want 1", len(ops))
	}
	if attempts != 2 {
		t.Errorf("attempts: got %d, want 2", attempts)
	}
}

func TestFetchOperationsContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"_embedded":{"records":[]}}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	client := NewClient(server.URL, server.URL, "test")
	_, _, _, err := client.FetchOperations(ctx, "testnet", "GABC1234567890", 100)

	if err != context.Canceled {
		t.Errorf("error: got %v, want context.Canceled", err)
	}
}

func TestFetchOperationsMalformedJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{invalid json}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	_, _, _, err := client.FetchOperations(context.Background(), "testnet", "GABC1234567890", 100)

	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
	herr, ok := err.(*HorizonError)
	if !ok || herr.Type != ErrTypeUpstream {
		t.Errorf("error type: got %T, want *HorizonError with ErrTypeUpstream", err)
	}
}

func TestFetchOperationsIncludeFailed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("include_failed") != "true" {
			t.Error("include_failed not set to true")
		}
		resp := OperationsResponse{}
		resp.Embedded.Records = []Operation{
			{
				ID:                    "op1",
				Type:                  "payment",
				CreatedAt:             time.Now(),
				TransactionHash:       "hash1",
				TransactionSuccessful: false,
				SourceAccount:         "GABC1234567890",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	ops, _, _, err := client.FetchOperations(context.Background(), "testnet", "GABC1234567890", 100)

	if err != nil {
		t.Fatalf("FetchOperations failed: %v", err)
	}
	if len(ops) != 1 {
		t.Errorf("ops count: got %d, want 1", len(ops))
	}
	if ops[0].TransactionSuccessful {
		t.Error("failed operation should have TransactionSuccessful=false")
	}
}

func TestFetchOperationsMaxOps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := OperationsResponse{}
		resp.Embedded.Records = make([]Operation, 200)
		for i := 0; i < 200; i++ {
			resp.Embedded.Records[i] = Operation{
				ID:                    "op" + string(rune(i)),
				Type:                  "payment",
				CreatedAt:             time.Now(),
				TransactionHash:       "hash1",
				TransactionSuccessful: true,
				SourceAccount:         "GABC1234567890",
			}
		}
		resp.Links.Next.Href = "/next"
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "test")
	ops, _, truncated, err := client.FetchOperations(context.Background(), "testnet", "GABC1234567890", 250)

	if err != nil {
		t.Fatalf("FetchOperations failed: %v", err)
	}
	if len(ops) != 250 {
		t.Errorf("ops count: got %d, want 250", len(ops))
	}
	if !truncated {
		t.Error("truncated should be true")
	}
}

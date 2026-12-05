package horizon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchAccountMetadataSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "GA7VREQ6IJJTMP7VYUM5EDVPJQ6VOLTJWUYESVZSXVmaurice7P7MDEVAT",
			"account_id": "GA7VREQ6IJJTMP7VYUM5EDVPJQ6VOLTJWUYESVZSXVmaurice7P7MDEVAT",
			"balances": [{"balance": "1000.5000000"}],
			"sequence": "12345678901234567",
			"subentry_count": 5,
			"created_at": "2023-01-15T10:30:00Z",
			"signers": [{"key": "GA7V...", "type": "ed25519_public_key", "weight": 1}],
			"inflation_dest": "GA7V...",
			"home_domain": "example.com",
			"flags": {"auth_required": true, "auth_revocable": false, "clawback_enabled": false}
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	metadata, err := client.FetchAccountMetadata(ctx, "testnet", "GA7VREQ6IJJTMP7VYUM5EDVPJQ6VOLTJWUYESVZSXVmaurice7P7MDEVAT")
	if err != nil {
		t.Fatalf("FetchAccountMetadata failed: %v", err)
	}

	if metadata.Balance != "1000.5000000" {
		t.Errorf("Expected balance 1000.5000000, got %s", metadata.Balance)
	}

	if metadata.SignerCount != 1 {
		t.Errorf("Expected 1 signer, got %d", metadata.SignerCount)
	}

	if !metadata.HasInflationSet {
		t.Error("Expected inflation to be set")
	}

	if metadata.HomeDomain != "example.com" {
		t.Errorf("Expected home domain example.com, got %s", metadata.HomeDomain)
	}

	if metadata.Flags != 1 {
		t.Errorf("Expected flags 1 (auth_required), got %d", metadata.Flags)
	}
}

func TestFetchAccountMetadataNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"status": 404}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	_, err := client.FetchAccountMetadata(ctx, "testnet", "INVALID_ACCOUNT")
	if err == nil {
		t.Error("Expected error for 404, got nil")
	}
}

func TestFetchAccountMetadataRateLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"status": 429}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	_, err := client.FetchAccountMetadata(ctx, "testnet", "GA7V...")
	if err == nil {
		t.Error("Expected rate limit error, got nil")
	}
}

func TestFetchAccountMetadataMultisig(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "GA7V...",
			"signers": [
				{"key": "GA7V1", "type": "ed25519_public_key", "weight": 2},
				{"key": "GA7V2", "type": "ed25519_public_key", "weight": 2},
				{"key": "GA7V3", "type": "ed25519_public_key", "weight": 1}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	metadata, err := client.FetchAccountMetadata(ctx, "testnet", "GA7V...")
	if err != nil {
		t.Fatalf("FetchAccountMetadata failed: %v", err)
	}

	if metadata.SignerCount != 3 {
		t.Errorf("Expected 3 signers, got %d", metadata.SignerCount)
	}

	if !metadata.IsMultisig {
		t.Error("Expected IsMultisig to be true")
	}
}

func TestMetadataCacheGet(t *testing.T) {
	cache := NewMetadataCache(1 * time.Minute)

	metadata := &AccountMetadata{
		ID:        "GA7V...",
		AccountID: "GA7V...",
		Balance:   "500.0",
	}

	cache.Set("testnet:GA7V...", metadata)

	cached := cache.Get("testnet:GA7V...")
	if cached == nil {
		t.Error("Expected cached metadata, got nil")
	}

	if cached.Balance != "500.0" {
		t.Errorf("Expected balance 500.0, got %s", cached.Balance)
	}
}

func TestMetadataCacheExpiry(t *testing.T) {
	cache := NewMetadataCache(10 * time.Millisecond)

	metadata := &AccountMetadata{
		ID: "GA7V...",
	}

	cache.Set("testnet:GA7V...", metadata)

	// Should be cached immediately
	cached := cache.Get("testnet:GA7V...")
	if cached == nil {
		t.Error("Expected cached metadata immediately")
	}

	// Wait for expiry
	time.Sleep(20 * time.Millisecond)

	// Should be expired
	cached = cache.Get("testnet:GA7V...")
	if cached != nil {
		t.Error("Expected nil after expiry")
	}
}

func TestMetadataCacheMissing(t *testing.T) {
	cache := NewMetadataCache(1 * time.Minute)

	cached := cache.Get("testnet:MISSING")
	if cached != nil {
		t.Error("Expected nil for missing entry")
	}
}

func TestMetadataCacheClear(t *testing.T) {
	cache := NewMetadataCache(1 * time.Minute)

	cache.Set("testnet:GA7V1", &AccountMetadata{ID: "GA7V1"})
	cache.Set("testnet:GA7V2", &AccountMetadata{ID: "GA7V2"})

	if cache.Get("testnet:GA7V1") == nil {
		t.Error("Expected cached entry before clear")
	}

	cache.Clear()

	if cache.Get("testnet:GA7V1") != nil {
		t.Error("Expected nil after clear")
	}

	if cache.Get("testnet:GA7V2") != nil {
		t.Error("Expected nil after clear")
	}
}

func TestMetadataCacheGetOrFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "GA7V...",
			"account_id": "GA7V...",
			"balances": [{"balance": "250.0"}]
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	cache := NewMetadataCache(1 * time.Minute)
	ctx := context.Background()

	// First fetch should call the server
	metadata1, err := cache.GetOrFetch(ctx, client, "testnet", "GA7V...")
	if err != nil {
		t.Fatalf("First GetOrFetch failed: %v", err)
	}

	if metadata1.Balance != "250.0" {
		t.Errorf("Expected balance 250.0, got %s", metadata1.Balance)
	}

	// Second fetch should return cached
	metadata2, err := cache.GetOrFetch(ctx, client, "testnet", "GA7V...")
	if err != nil {
		t.Fatalf("Second GetOrFetch failed: %v", err)
	}

	// Both should have same data
	if metadata1.ID != metadata2.ID {
		t.Error("Cached metadata does not match")
	}
}

func TestFetchAccountMetadataInvalidNetwork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	_, err := client.FetchAccountMetadata(ctx, "invalid_network", "GA7V...")
	if err == nil {
		t.Error("Expected error for invalid network")
	}
}

func TestFetchAccountMetadataContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.FetchAccountMetadata(ctx, "testnet", "GA7V...")
	if err == nil {
		t.Error("Expected error for cancelled context")
	}
}

func TestFetchAccountMetadataNoSigners(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "GA7V...",
			"signers": []
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	metadata, err := client.FetchAccountMetadata(ctx, "testnet", "GA7V...")
	if err != nil {
		t.Fatalf("FetchAccountMetadata failed: %v", err)
	}

	if metadata.SignerCount != 0 {
		t.Errorf("Expected 0 signers, got %d", metadata.SignerCount)
	}

	if metadata.IsMultisig {
		t.Error("Expected IsMultisig to be false for 0 signers")
	}
}

func TestFetchAccountMetadataNoInflationOrDomain(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"id": "GA7V...",
			"account_id": "GA7V..."
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, server.URL, "1.0")
	ctx := context.Background()

	metadata, err := client.FetchAccountMetadata(ctx, "testnet", "GA7V...")
	if err != nil {
		t.Fatalf("FetchAccountMetadata failed: %v", err)
	}

	if metadata.HasInflationSet {
		t.Error("Expected HasInflationSet to be false")
	}

	if metadata.HasValidHomeDomain {
		t.Error("Expected HasValidHomeDomain to be false")
	}
}

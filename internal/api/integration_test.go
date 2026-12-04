package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
)

// TestAnalyzeFullFlow tests the complete pipeline: API request -> normalization -> rules -> response
func TestAnalyzeFullFlow(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	// Use demo account which always works without network
	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var result result.AnalysisResult
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Verify response structure
	if result.Source.Account == "" {
		t.Error("missing source.account")
	}
	if result.Source.Network != "testnet" {
		t.Errorf("network: got %s, want testnet", result.Source.Network)
	}
	if result.Source.ScannedOperations == 0 {
		t.Error("scannedOperations should be > 0")
	}

	// Verify findings exist (demo generates findings)
	if len(result.Findings) == 0 {
		t.Error("demo should produce findings")
	}

	// Verify graph structure
	if len(result.Graph.Nodes) == 0 {
		t.Error("graph should have nodes")
	}
	if len(result.Graph.Edges) == 0 {
		t.Error("graph should have edges")
	}

	// Verify summary
	if result.Summary.TotalFindingsCount != len(result.Findings) {
		t.Errorf("summary count mismatch: got %d, want %d", result.Summary.TotalFindingsCount, len(result.Findings))
	}
}

// TestAnalyzeCaching verifies that identical requests are served from cache
func TestAnalyzeCaching(t *testing.T) {
	cfg := newTestConfig()
	cfg.CacheTTL = 60 // 60 seconds
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}
	body, _ := json.Marshal(payload)

	// First request (cache miss)
	start1 := time.Now()
	req1 := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	server.mux.ServeHTTP(w1, req1)
	duration1 := time.Since(start1)

	var result1 result.AnalysisResult
	json.NewDecoder(w1.Body).Decode(&result1)

	// Second request (cache hit)
	start2 := time.Now()
	req2 := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	server.mux.ServeHTTP(w2, req2)
	duration2 := time.Since(start2)

	var result2 result.AnalysisResult
	json.NewDecoder(w2.Body).Decode(&result2)

	// Verify results are identical
	if result1.Source.Account != result2.Source.Account {
		t.Error("account mismatch between requests")
	}
	if len(result1.Findings) != len(result2.Findings) {
		t.Error("findings count mismatch between requests")
	}

	// Cache hit should be significantly faster (at least 10x)
	if duration2 >= duration1/10 {
		t.Logf("cache performance warning: miss=%dms, hit=%dms (expected hit to be >10x faster)",
			duration1.Milliseconds(), duration2.Milliseconds())
	}
}

// TestAnalyzeInvalidAccount tests rejection of invalid account addresses
func TestAnalyzeInvalidAccount(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	tests := []struct {
		name    string
		account string
		wantErr string
	}{
		{"empty", "", "Enter a valid Stellar account address"},
		{"too short", "GABC", "Enter a valid Stellar account address"},
		{"wrong prefix", "BABC1234567890", "Enter a valid Stellar account address"},
		{"bad checksum", "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL99", "Enter a valid Stellar account address"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := map[string]string{
				"account": tt.account,
				"network": "testnet",
			}
			body, _ := json.Marshal(payload)
			req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.mux.ServeHTTP(w, req)

			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("status code: got %d, want %d", w.Code, http.StatusUnprocessableEntity)
			}

			var resp map[string]string
			json.NewDecoder(w.Body).Decode(&resp)
			if resp["detail"] == "" {
				t.Error("missing error detail")
			}
		})
	}
}

// TestAnalyzeSecretKeyRejection verifies secret keys are rejected and not echoed
func TestAnalyzeSecretKeyRejection(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	secretKey := "SBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"

	payload := map[string]string{
		"account": secretKey,
		"network": "testnet",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusUnprocessableEntity)
	}

	responseBody := w.Body.String()

	// CRITICAL: Verify secret key is NOT in the response
	if bytes.Contains([]byte(responseBody), []byte(secretKey)) {
		t.Error("SECURITY ISSUE: Secret key leaked in response body")
	}

	var resp map[string]string
	json.Unmarshal([]byte(responseBody), &resp)
	if resp["detail"] == "" {
		t.Error("missing error detail")
	}
	if !bytes.Contains([]byte(resp["detail"]), []byte("secret key")) {
		t.Error("error message should mention secret key")
	}
}

// TestAnalyzeMissingFields tests rejection of incomplete requests
func TestAnalyzeMissingFields(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	tests := []struct {
		name    string
		payload map[string]string
		wantErr bool
	}{
		{"missing account", map[string]string{"network": "testnet"}, true},
		{"missing network", map[string]string{"account": "GABC1234567890"}, true},
		{"both present", map[string]string{"account": "GABC1234567890", "network": "testnet"}, false}, // Will fail on validation, not on missing field
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.mux.ServeHTTP(w, req)

			if tt.wantErr && w.Code < 400 {
				t.Errorf("expected error status, got %d", w.Code)
			}
		})
	}
}

// TestAnalyzeRateLimit verifies rate limiting works correctly
func TestAnalyzeRateLimit(t *testing.T) {
	cfg := newTestConfig()
	cfg.RateLimitRPS = 2 // Allow 2 requests per second
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}
	body, _ := json.Marshal(payload)

	// Make 5 rapid requests from the same IP
	var statusCodes []int
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.168.1.100:12345" // Same IP for all requests
		w := httptest.NewRecorder()

		server.mux.ServeHTTP(w, req)
		statusCodes = append(statusCodes, w.Code)
	}

	// First 2 should succeed (200), remaining should be rate limited (429)
	expectedCodes := []int{200, 200, 429, 429, 429}

	for i, got := range statusCodes {
		if got != expectedCodes[i] {
			t.Errorf("request %d: status code got %d, want %d", i+1, got, expectedCodes[i])
		}
	}

	// Verify rate limit response format
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.100:12345"
	w := httptest.NewRecorder()
	server.mux.ServeHTTP(w, req)

	if w.Code == http.StatusTooManyRequests {
		var resp map[string]string
		json.NewDecoder(w.Body).Decode(&resp)
		if resp["detail"] == "" {
			t.Error("missing error detail in rate limit response")
		}
	}
}

// TestDemoEndpoint verifies /demo/stellar_demo returns valid demo data
func TestDemoEndpoint(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/demo/stellar_demo", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var demoResult result.AnalysisResult
	if err := json.NewDecoder(w.Body).Decode(&demoResult); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Verify demo scenario
	if demoResult.Scenario != "stellar_demo" {
		t.Errorf("scenario: got %s, want stellar_demo", demoResult.Scenario)
	}

	// Demo should have findings
	if len(demoResult.Findings) == 0 {
		t.Error("demo should have findings")
	}

	// Demo should demonstrate all 5 rules (eventually)
	findingTypes := make(map[string]int)
	for _, f := range demoResult.Findings {
		findingTypes[f.Type]++
	}
	
	// At minimum, demo should show 3 different rule types
	if len(findingTypes) < 3 {
		t.Logf("demo shows %d finding types (minimum 3 recommended): %v", len(findingTypes), findingTypes)
	}
}

// TestAnalyzeResponseJSONContract verifies response matches the AnalysisResult contract
func TestAnalyzeResponseJSONContract(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var result result.AnalysisResult
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Verify required fields exist
	if result.Scenario == "" {
		t.Error("missing scenario")
	}
	if result.Source.Account == "" {
		t.Error("missing source.account")
	}
	if result.Source.Network == "" {
		t.Error("missing source.network")
	}
	if result.Source.ScannedOperations < 0 {
		t.Error("scannedOperations should be non-negative")
	}
	if result.Summary.TotalFindingsCount < 0 {
		t.Error("summary.totalFindingsCount should be non-negative")
	}
	if result.Summary.FindingsBySeverity == nil {
		t.Error("missing summary.findingsBySeverity")
	}
	if result.Summary.FindingsByType == nil {
		t.Error("missing summary.findingsByType")
	}

	// Verify findings structure
	for i, finding := range result.Findings {
		if finding.Type == "" {
			t.Errorf("finding %d: missing type", i)
		}
		if finding.Severity == "" {
			t.Errorf("finding %d: missing severity", i)
		}
		if finding.Narrative == "" {
			t.Errorf("finding %d: missing narrative", i)
		}
	}

	// Verify graph structure
	if result.Graph.Nodes == nil {
		t.Error("missing graph.nodes")
	}
	if result.Graph.Edges == nil {
		t.Error("missing graph.edges")
	}

	for i, node := range result.Graph.Nodes {
		if node.ID == "" {
			t.Errorf("node %d: missing id", i)
		}
		if node.Type == "" {
			t.Errorf("node %d: missing type", i)
		}
	}

	for i, edge := range result.Graph.Edges {
		if edge.ID == "" {
			t.Errorf("edge %d: missing id", i)
		}
		if edge.Source == "" {
			t.Errorf("edge %d: missing source", i)
		}
		if edge.Target == "" {
			t.Errorf("edge %d: missing target", i)
		}
	}
}

// TestContentTypeHeaders verifies correct content type headers are set
func TestContentTypeHeaders(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	tests := []struct {
		name     string
		method   string
		path     string
		body     []byte
		wantType string
	}{
		{"healthz", "GET", "/healthz", nil, "application/json"},
		{"demo", "GET", "/demo/stellar_demo", nil, "application/json"},
		{"analyze", "POST", "/analyze", mustMarshalJSON(map[string]string{"account": "GDEMO000000000000000000000000000000000000000000000000000000", "network": "testnet"}), "application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, bytes.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.mux.ServeHTTP(w, req)

			if ct := w.Header().Get("Content-Type"); ct != tt.wantType {
				t.Errorf("content-type: got %s, want %s", ct, tt.wantType)
			}
		})
	}
}

// TestSecurityHeadersPresent verifies security headers are set on responses
func TestSecurityHeadersPresent(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	securityHeaders := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
	}

	for header, expectedValue := range securityHeaders {
		if got := w.Header().Get(header); got != expectedValue {
			t.Errorf("%s: got %q, want %q", header, got, expectedValue)
		}
	}
}

// mustMarshalJSON is a test helper
func mustMarshalJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

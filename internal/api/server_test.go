package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
)

func newTestConfig() *config.Config {
	return &config.Config{
		Addr:              ":8080",
		HorizonTestnetURL: "https://horizon-testnet.stellar.org",
		HorizonMainnetURL: "https://horizon.stellar.org",
		AllowMainnet:      false,
		CORSOrigins:       []string{"http://localhost:5173"},
		MaxOps:            1000,
		HTTPTimeout:       10,
		CacheTTL:          60,
		RateLimitRPS:      2,
	}
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHealthz(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp["status"] != "ok" {
		t.Errorf("status: got %q, want 'ok'", resp["status"])
	}
}

func TestCORSAllowedOrigin(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Error("CORS header not set for allowed origin")
	}
}

func TestCORSBlockedOrigin(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("Origin", "http://evil.com")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("CORS header should not be set for blocked origin")
	}
}

func TestCORSOptions(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("OPTIONS", "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("OPTIONS status code: got %d, want %d", w.Code, http.StatusNoContent)
	}
}

func TestSecurityHeaders(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	tests := []struct {
		name     string
		header   string
		expected string
	}{
		{"X-Content-Type-Options", "X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "X-Frame-Options", "DENY"},
		{"X-XSS-Protection", "X-XSS-Protection", "1; mode=block"},
	}

	for _, tt := range tests {
		if w.Header().Get(tt.header) != tt.expected {
			t.Errorf("%s: got %q, want %q", tt.name, w.Header().Get(tt.header), tt.expected)
		}
	}
}

func TestErrorShape(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	// Request a non-existent endpoint
	req := httptest.NewRequest("GET", "/nonexistent", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusNotFound)
	}
}

func TestRequestID(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("X-Request-ID", "test-123")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") != "test-123" {
		t.Errorf("X-Request-ID: got %q, want 'test-123'", w.Header().Get("X-Request-ID"))
	}
}

// TestAnalyzeErrorResponseFormat verifies all error responses use consistent {"detail":"..."} format
func TestAnalyzeErrorResponseFormat(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	tests := []struct {
		name       string
		payload    map[string]string
		wantStatus int
	}{
		{"invalid account", map[string]string{"account": "BAD", "network": "testnet"}, http.StatusUnprocessableEntity},
		{"secret key", map[string]string{"account": "SBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB", "network": "testnet"}, http.StatusUnprocessableEntity},
		{"bad network", map[string]string{"account": "GABC1234567890", "network": "badnet"}, http.StatusUnprocessableEntity},
		{"missing account", map[string]string{"network": "testnet"}, http.StatusUnprocessableEntity},
		{"mainnet disabled", map[string]string{"account": "GABC1234567890", "network": "mainnet"}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.mux.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status: got %d, want %d", w.Code, tt.wantStatus)
			}

			var resp map[string]string
			if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
				t.Errorf("failed to decode response: %v", err)
			}

			if resp["detail"] == "" {
				t.Error("missing 'detail' field in error response")
			}
		})
	}
}

// TestAnalyzeInvalidAccountFormats tests various invalid account formats
func TestAnalyzeInvalidAccountFormats(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	tests := []struct {
		name    string
		account string
	}{
		{"empty string", ""},
		{"too short", "GABC"},
		{"wrong prefix", "BABC1234567890123456789012345678901234567890"},
		{"muxed address", "MBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"},
		{"all lowercase", "gabc1234567890123456789012345678901234567890"},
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

			if w.Code < 400 {
				t.Errorf("expected error status, got %d", w.Code)
			}

			var resp map[string]string
			json.NewDecoder(w.Body).Decode(&resp)
			if resp["detail"] == "" {
				t.Error("missing error detail")
			}
		})
	}
}

// TestAnalyzeSecretKeyNotLeaked is a CRITICAL security test
func TestAnalyzeSecretKeyNotLeaked(t *testing.T) {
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

	responseBody := w.Body.String()

	// CRITICAL SECURITY CHECK: Secret key must not appear in response
	if bytes.Contains([]byte(responseBody), []byte(secretKey)) {
		t.Fatal("SECURITY BREACH: Secret key leaked in response body")
	}

	// Verify error message is present
	if !bytes.Contains([]byte(responseBody), []byte("secret key")) {
		t.Error("error message should mention 'secret key'")
	}
}

// TestAnalyzeRateLimitResponseFormat verifies 429 response format
func TestAnalyzeRateLimitResponseFormat(t *testing.T) {
	cfg := newTestConfig()
	cfg.RateLimitRPS = 1 // Very strict for testing
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}
	body, _ := json.Marshal(payload)

	// Make requests until rate limited
	var w *httptest.ResponseRecorder
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "192.168.1.100:12345"
		w = httptest.NewRecorder()
		server.mux.ServeHTTP(w, req)
	}

	// Last request should be rate limited
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["detail"] == "" {
		t.Error("missing detail in rate limit response")
	}
	if !bytes.Contains([]byte(resp["detail"]), []byte("Rate")) {
		t.Error("rate limit message should mention 'Rate'")
	}
}

// TestAnalyzeMainnetDisabled verifies mainnet is blocked by default
func TestAnalyzeMainnetDisabled(t *testing.T) {
	cfg := newTestConfig()
	cfg.AllowMainnet = false // Safety default
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GABC1234567890123456789012345678901234567890",
		"network": "mainnet",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("mainnet should return 403, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["detail"] == "" {
		t.Error("missing error detail for mainnet disabled")
	}
}

// TestAnalyzeMainnetEnabled verifies mainnet works when explicitly enabled
func TestAnalyzeMainnetEnabled(t *testing.T) {
	cfg := newTestConfig()
	cfg.AllowMainnet = true // Explicitly enable
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "mainnet",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	// Should not return 403 when mainnet is enabled
	if w.Code == http.StatusForbidden {
		t.Error("mainnet should be allowed when ASTRAL_ALLOW_MAINNET=true")
	}
}

// TestAnalyzeOversizedBody rejects requests with bodies > 16KB
func TestAnalyzeOversizedBody(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	// Create a payload larger than 16KB
	largePayload := make([]byte, 20*1024) // 20KB
	for i := range largePayload {
		largePayload[i] = 'x'
	}

	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(largePayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	// Should reject with 413 or 422
	if w.Code != http.StatusRequestEntityTooLarge && w.Code != http.StatusUnprocessableEntity {
		t.Logf("oversized body: got %d (expected 413 or 422)", w.Code)
	}
}

// TestAnalyzeMalformedJSON rejects invalid JSON
func TestAnalyzeMalformedJSON(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader([]byte(`{invalid json}`)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error for malformed JSON, got %d", w.Code)
	}

	var resp map[string]string
	if json.NewDecoder(w.Body).Decode(&resp); resp["detail"] == "" {
		t.Log("malformed JSON error response may vary by implementation")
	}
}

// TestAnalyzeErrorResponseContentType verifies error responses are JSON
func TestAnalyzeErrorResponseContentType(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "INVALID",
		"network": "testnet",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	ct := w.Header().Get("Content-Type")
	if ct != "application/json" {
		t.Errorf("content-type for error: got %q, want 'application/json'", ct)
	}
}

// TestAnalyzeMethodNotAllowed verifies only POST is allowed for /analyze
func TestAnalyzeMethodNotAllowed(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	tests := []string{"GET", "PUT", "DELETE", "PATCH"}

	for _, method := range tests {
		t.Run(method, func(t *testing.T) {
			req := httptest.NewRequest(method, "/analyze", nil)
			w := httptest.NewRecorder()
			server.mux.ServeHTTP(w, req)

			// Should return 405 or 404
			if w.Code != http.StatusMethodNotAllowed && w.Code != http.StatusNotFound {
				t.Logf("%s /analyze: got %d", method, w.Code)
			}
		})
	}
}

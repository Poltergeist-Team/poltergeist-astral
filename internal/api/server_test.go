package api

import (
	"bytes"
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
		RateLimitRPS:      1000, // High limit for tests
	}
}

func newTestLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// newTestServerWithMockHorizon creates a test server with a mock Horizon endpoint
func newTestServerWithMockHorizon(horizonMockURL string) *Server {
	cfg := newTestConfig()
	cfg.HorizonTestnetURL = horizonMockURL
	logger := newTestLogger()
	return New(cfg, logger)
}

func TestHealthz(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()

	server.handler.ServeHTTP(w, req)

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

	server.handler.ServeHTTP(w, req)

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

	server.handler.ServeHTTP(w, req)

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

	server.handler.ServeHTTP(w, req)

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

	server.handler.ServeHTTP(w, req)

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

	server.handler.ServeHTTP(w, req)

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

	server.handler.ServeHTTP(w, req)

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
		{"bad network", map[string]string{"account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL2LI", "network": "badnet"}, http.StatusUnprocessableEntity},
		{"missing account", map[string]string{"network": "testnet"}, http.StatusUnprocessableEntity},
		{"mainnet disabled", map[string]string{"account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL2LI", "network": "mainnet"}, http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.handler.ServeHTTP(w, req)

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

			server.handler.ServeHTTP(w, req)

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

// TestAnalyzeMainnetDisabled verifies mainnet is blocked by default
func TestAnalyzeMainnetDisabled(t *testing.T) {
	cfg := newTestConfig()
	cfg.AllowMainnet = false // Safety default
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL2LI",
		"network": "mainnet",
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("mainnet should return 403, got %d", w.Code)
	}

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["detail"] == "" {
		t.Error("missing error detail for mainnet disabled")
	}
}

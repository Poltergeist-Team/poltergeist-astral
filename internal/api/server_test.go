package api

import (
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

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestStatsEndpoint tests the GET /stats/{account} endpoint
func TestStatsEndpoint(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var stats AccountStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if stats.Account != "GDEMO000000000000000000000000000000000000000000000000000000" {
		t.Errorf("account mismatch: got %s", stats.Account)
	}

	if stats.Network != "testnet" {
		t.Errorf("expected network=testnet, got %s", stats.Network)
	}

	if stats.OverallRisk == "" {
		t.Errorf("overall risk should be populated")
	}
}

// TestStatsEndpointWithNetwork tests the network query parameter
func TestStatsEndpointWithNetwork(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000?network=testnet", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var stats AccountStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if stats.Network != "testnet" {
		t.Errorf("expected network=testnet, got %s", stats.Network)
	}
}

// TestStatsEndpointInvalidNetwork tests invalid network parameter
func TestStatsEndpointInvalidNetwork(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000?network=invalid", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	detail, ok := errorResp["detail"]
	if !ok {
		t.Fatalf("response missing 'detail' field")
	}

	if detail != "Network must be 'testnet' or 'mainnet'" {
		t.Errorf("unexpected error: %s", detail)
	}
}

// TestStatsEndpointMethodNotAllowed tests POST to stats endpoint
func TestStatsEndpointMethodNotAllowed(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("POST", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

// TestStatsEndpointWithContentType verifies JSON response
func TestStatsEndpointWithContentType(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected content-type application/json, got %s", contentType)
	}
}

// TestStatsEndpointFlagsCount verifies flags count is populated
func TestStatsEndpointFlagsCount(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var stats AccountStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Demo account may have flags, verify count is non-negative
	if stats.FlagsCount < 0 {
		t.Errorf("flags count should be non-negative, got %d", stats.FlagsCount)
	}

	// If flags exist, verify severity distribution
	if stats.FlagsCount > 0 {
		if len(stats.FlagsBySeverity) == 0 {
			t.Errorf("flags by severity should be populated when flags exist")
		}
		if len(stats.FlagsByRule) == 0 {
			t.Errorf("flags by rule should be populated when flags exist")
		}
	}
}

// TestStatsEndpointActivityMetrics verifies activity metrics are present
func TestStatsEndpointActivityMetrics(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var stats AccountStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Activity metrics should always be present
	if stats.ActivityMetrics.TotalFlags < 0 {
		t.Errorf("total flags should be non-negative")
	}

	if stats.ActivityMetrics.ActiveDays < 0 || stats.ActivityMetrics.ActiveHours < 0 {
		t.Errorf("active days/hours should be non-negative")
	}

	if stats.ActivityMetrics.AvgFlagsPerDay < 0 || stats.ActivityMetrics.AvgFlagsPerHour < 0 {
		t.Errorf("averages should be non-negative")
	}
}

// TestStatsEndpointTimeRange verifies time range info
func TestStatsEndpointTimeRange(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var stats AccountStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if stats.FlagsCount > 0 {
		if stats.TimeRange.DaysSpan < 0 {
			t.Errorf("days span should be non-negative when flags exist")
		}
	}
}

// TestStatsEndpointMainnetDisabled verifies mainnet is disabled by default
func TestStatsEndpointMainnetDisabled(t *testing.T) {
	cfg := newTestConfig()
	cfg.AllowMainnet = false
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000?network=mainnet", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, w.Code)
	}

	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	if errorResp["detail"] != "Mainnet is not enabled on this server" {
		t.Errorf("unexpected error: %s", errorResp["detail"])
	}
}

// TestStatsEndpointRiskScoresPresent verifies risk scores are calculated
func TestStatsEndpointRiskScoresPresent(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/stats/GDEMO000000000000000000000000000000000000000000000000000000", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var stats AccountStats
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Risk scores should always be present (may be 0)
	if stats.HighestRiskScore < 0 || stats.HighestRiskScore > 100 {
		t.Errorf("highest risk score out of range: %d", stats.HighestRiskScore)
	}

	if stats.AverageRiskScore < 0 || stats.AverageRiskScore > 100 {
		t.Errorf("average risk score out of range: %f", stats.AverageRiskScore)
	}
}

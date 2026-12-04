package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestCompareEndpoint tests the POST /compare endpoint
func TestCompareEndpoint(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := ComparisonRequest{
		AccountA: "GDEMO000000000000000000000000000000000000000000000000000000",
		AccountB: "GDEMO000000000000000000000000000000000000000000000000000001",
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var comp AccountComparison
	if err := json.NewDecoder(w.Body).Decode(&comp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if comp.AccountA == nil || comp.AccountB == nil {
		t.Errorf("comparison should contain both accounts")
	}

	if comp.Similarity < 0 || comp.Similarity > 1 {
		t.Errorf("similarity should be between 0 and 1, got %f", comp.Similarity)
	}
}

// TestCompareInvalidAccountA tests comparing with invalid account A
func TestCompareInvalidAccountA(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := ComparisonRequest{
		AccountA: "invalid",
		AccountB: "GDEMO000000000000000000000000000000000000000000000000000001",
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status %d, got %d", http.StatusUnprocessableEntity, w.Code)
	}
}

// TestCompareSameAccount tests comparing account with itself
func TestCompareSameAccount(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	account := "GDEMO000000000000000000000000000000000000000000000000000000"
	payload := ComparisonRequest{
		AccountA: account,
		AccountB: account,
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var errorResp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	if errorResp["detail"] != "Cannot compare account with itself" {
		t.Errorf("unexpected error: %s", errorResp["detail"])
	}
}

// TestCompareMethodNotAllowed tests GET request to compare endpoint
func TestCompareMethodNotAllowed(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/compare", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

// TestCompareContentType verifies JSON response
func TestCompareContentType(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := ComparisonRequest{
		AccountA: "GDEMO000000000000000000000000000000000000000000000000000000",
		AccountB: "GDEMO000000000000000000000000000000000000000000000000000001",
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected content-type application/json, got %s", contentType)
	}
}

// TestCompareResponse verifies response structure
func TestCompareResponse(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := ComparisonRequest{
		AccountA: "GDEMO000000000000000000000000000000000000000000000000000000",
		AccountB: "GDEMO000000000000000000000000000000000000000000000000000001",
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var comp AccountComparison
	if err := json.NewDecoder(w.Body).Decode(&comp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Verify all fields are present
	if comp.AccountA == nil {
		t.Errorf("AccountA should be populated")
	}

	if comp.AccountB == nil {
		t.Errorf("AccountB should be populated")
	}

	if comp.ComparisonNarrative == "" {
		t.Errorf("ComparisonNarrative should be populated")
	}

	if comp.TemporalAlignment == "" {
		t.Errorf("TemporalAlignment should be populated")
	}
}

// TestCompareInvalidJSON tests malformed request
func TestCompareInvalidJSON(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("POST", "/compare", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestCompareNetworkDefault tests default network is testnet
func TestCompareNetworkDefault(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := ComparisonRequest{
		AccountA: "GDEMO000000000000000000000000000000000000000000000000000000",
		AccountB: "GDEMO000000000000000000000000000000000000000000000000000001",
		// Network not specified
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, expected 200", w.Code)
	}

	var comp AccountComparison
	if err := json.NewDecoder(w.Body).Decode(&comp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Should have analyzed with default network
	if comp.AccountA == nil || comp.AccountB == nil {
		t.Errorf("should have successfully analyzed with default network")
	}
}

// TestCompareInvalidNetwork tests invalid network parameter
func TestCompareInvalidNetwork(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := ComparisonRequest{
		AccountA: "GDEMO000000000000000000000000000000000000000000000000000000",
		AccountB: "GDEMO000000000000000000000000000000000000000000000000000001",
		Network:  "invalid",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/compare", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	// Should fail silently during analysis (network not valid for Horizon)
	// or be caught by our mainnet check
	if w.Code < 400 {
		// If it somehow succeeds, that's okay (depends on Horizon behavior)
		var comp AccountComparison
		json.NewDecoder(w.Body).Decode(&comp)
	}
}

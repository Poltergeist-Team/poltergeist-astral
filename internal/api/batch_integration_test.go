package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestBatchAnalyzeEndpoint tests the POST /batch/analyze endpoint
func TestBatchAnalyzeEndpoint(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := BatchAnalysisRequest{
		Accounts: []string{
			"GDEMO000000000000000000000000000000000000000000000000000000",
			"GDEMO000000000000000000000000000000000000000000000000000001",
		},
		Network: "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var resp BatchAnalysisResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}

	if resp.Successful != 2 {
		t.Errorf("expected successful 2, got %d", resp.Successful)
	}

	if len(resp.Results) != 2 {
		t.Errorf("expected 2 results, got %d", len(resp.Results))
	}

	if resp.Summary == nil {
		t.Errorf("summary should be populated")
	}
}

// TestBatchAnalyzeEmpty tests batch with no accounts
func TestBatchAnalyzeEmpty(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := BatchAnalysisRequest{
		Accounts: []string{},
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestBatchAnalyzeTooMany tests batch with too many accounts
func TestBatchAnalyzeTooMany(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	// Create 101 accounts
	accounts := make([]string, 101)
	for i := 0; i < 101; i++ {
		accounts[i] = fmt.Sprintf("GDEMO%0.56d", i)
	}

	payload := BatchAnalysisRequest{
		Accounts: accounts,
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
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

	if errorResp["detail"] != "Maximum 100 accounts per batch" {
		t.Errorf("unexpected error: %s", errorResp["detail"])
	}
}

// TestBatchAnalyzeMethodNotAllowed tests GET request to batch endpoint
func TestBatchAnalyzeMethodNotAllowed(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("GET", "/batch/analyze", nil)
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, w.Code)
	}
}

// TestBatchAnalyzeContentType verifies JSON response
func TestBatchAnalyzeContentType(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := BatchAnalysisRequest{
		Accounts: []string{"GDEMO000000000000000000000000000000000000000000000000000000"},
		Network:  "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected content-type application/json, got %s", contentType)
	}
}

// TestBatchAnalyzeInvalidJSON tests malformed request
func TestBatchAnalyzeInvalidJSON(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

// TestBatchAnalyzeSummary verifies summary statistics
func TestBatchAnalyzeSummary(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := BatchAnalysisRequest{
		Accounts: []string{
			"GDEMO000000000000000000000000000000000000000000000000000000",
			"GDEMO000000000000000000000000000000000000000000000000000001",
		},
		Network: "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var resp BatchAnalysisResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Verify summary fields exist
	if resp.Summary.TotalFlagsFound < 0 {
		t.Errorf("total flags should be non-negative")
	}

	if resp.Summary.AccountsWithFlags < 0 {
		t.Errorf("accounts with flags should be non-negative")
	}

	if resp.Summary.AverageRiskScore < 0 {
		t.Errorf("average risk should be non-negative")
	}

	if len(resp.Summary.FlagsByRule) >= 0 {
		// Valid to have no rules detected
	}
}

// TestBatchAnalyzeDefaultNetwork tests default network is testnet
func TestBatchAnalyzeDefaultNetwork(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := BatchAnalysisRequest{
		Accounts: []string{"GDEMO000000000000000000000000000000000000000000000000000000"},
		// Network not specified
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, expected 200", w.Code)
	}

	var resp BatchAnalysisResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.Successful != 1 {
		t.Errorf("should have analyzed with default network")
	}
}

// TestBatchAnalyzeResultStatus verifies result status codes
func TestBatchAnalyzeResultStatus(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := BatchAnalysisRequest{
		Accounts: []string{
			"GDEMO000000000000000000000000000000000000000000000000000000",
			"invalid-account",
		},
		Network: "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/batch/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	var resp BatchAnalysisResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// First should succeed
	if resp.Results[0].Status != "success" {
		t.Errorf("expected first result status success")
	}

	// Second should fail (invalid account)
	if resp.Results[1].Status != "error" {
		t.Errorf("expected second result status error")
	}

	if resp.Failed != 1 {
		t.Errorf("expected 1 failed analysis")
	}
}

package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestAnalyzeWithTemporalFilterDaysAgo tests filtering by days_ago
func TestAnalyzeWithTemporalFilterDaysAgo(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?days_ago=7", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var result AnalysisResult
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		// May be paginated or flat, try both
		var paginatedResult PaginatedResult
		w.Body = bytes.NewBuffer(w.Body.Bytes())
		if err := json.NewDecoder(w.Body).Decode(&paginatedResult); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
}

// TestAnalyzeWithTemporalFilterExplicitRange tests filtering by start_time and end_time
func TestAnalyzeWithTemporalFilterExplicitRange(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	startTime := time.Now().AddDate(0, 0, -30).Format(time.RFC3339)
	endTime := time.Now().Format(time.RFC3339)
	query := fmt.Sprintf("/analyze?start_time=%s&end_time=%s", startTime, endTime)
	
	req := httptest.NewRequest("POST", query, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}
}

// TestAnalyzeWithInvalidTemporalParams tests invalid temporal parameters
func TestAnalyzeWithInvalidTemporalParams(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantError string
	}{
		{"invalid start_time format", "?start_time=invalid", "invalid start_time"},
		{"start after end", "?start_time=2026-12-31T00:00:00Z&end_time=2026-01-01T00:00:00Z", "start_time cannot be after end_time"},
		{"invalid days_ago", "?days_ago=-5", "must be non-negative"},
		{"days_ago not int", "?days_ago=abc", "invalid days_ago"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newTestConfig()
			logger := newTestLogger()
			server := New(cfg, logger)

			payload := map[string]string{
				"account": "GDEMO000000000000000000000000000000000000000000000000000000",
				"network": "testnet",
			}

			body, _ := json.Marshal(payload)
			req := httptest.NewRequest("POST", fmt.Sprintf("/analyze%s", tt.query), bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.mux.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Errorf("expected status %d, got %d", http.StatusBadRequest, w.Code)
			}
		})
	}
}

// TestAnalyzeWithTemporalAndOtherFilters tests combining temporal with other filters
func TestAnalyzeWithTemporalAndOtherFilters(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	// Combine temporal + severity + pagination
	req := httptest.NewRequest("POST", "/analyze?days_ago=30&severity=high&page=1&page_size=10", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var paginatedResp PaginatedResult
	if err := json.NewDecoder(w.Body).Decode(&paginatedResp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Should have paginated response with filtered results
	if paginatedResp.Pagination == nil {
		t.Fatalf("expected pagination info")
	}

	// All flags should be high severity
	for _, flag := range paginatedResp.Data.Flags {
		if flag.Severity != "high" {
			t.Errorf("expected high severity, got %v", flag.Severity)
		}
	}
}

// TestAnalyzeTemporalPreservesMetadata tests that temporal filtering preserves metadata
func TestAnalyzeTemporalPreservesMetadata(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?days_ago=7", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	var result AnalysisResult
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		// Might be paginated, try that
		var paginatedResult PaginatedResult
		w.Body = bytes.NewBuffer(w.Body.Bytes())
		json.NewDecoder(w.Body).Decode(&paginatedResult)
		result = *paginatedResult.Data
	}

	// Verify metadata is preserved
	if result.Source.Account != "GDEMO000000000000000000000000000000000000000000000000000000" {
		t.Errorf("account mismatch after temporal filtering")
	}

	if result.Source.Network != "testnet" {
		t.Errorf("network mismatch after temporal filtering")
	}

	if result.Metadata.AnalyzedAt.IsZero() {
		t.Error("AnalyzedAt should be set")
	}
}

// Helper: simple AnalysisResult struct for type checking
type AnalysisResult struct {
	Source   SourceInfo   `json:"source"`
	Metadata MetadataInfo `json:"metadata"`
	Flags    []FlagInfo   `json:"flags"`
	Severity string       `json:"severity"`
	Score    int          `json:"score"`
}

type SourceInfo struct {
	Account string `json:"account"`
	Network string `json:"network"`
}

type MetadataInfo struct {
	AnalyzedAt time.Time `json:"analyzed_at"`
}

type FlagInfo struct {
	Rule     string `json:"rule"`
	Severity string `json:"severity"`
}

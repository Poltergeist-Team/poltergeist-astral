package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
)

// TestAnalyzeWithFilterByRuleID tests filtering results by rule_id query parameter
func TestAnalyzeWithFilterByRuleID(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?rule_id=payment_burst", bytes.NewReader(body))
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

	// If there are flags, they should all be payment_burst
	for _, flag := range result.Flags {
		if flag.Rule != "payment_burst" {
			t.Errorf("filtered flag should be payment_burst, got %s", flag.Rule)
		}
	}
}

// TestAnalyzeWithFilterBySeverity tests filtering results by severity query parameter
func TestAnalyzeWithFilterBySeverity(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?severity=high", bytes.NewReader(body))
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

	// If there are flags, they should all be high severity
	for _, flag := range result.Flags {
		if flag.Severity != "high" {
			t.Errorf("filtered flag should be high severity, got %v", flag.Severity)
		}
	}
}

// TestAnalyzeWithFilterCombined tests combining multiple filter parameters
func TestAnalyzeWithFilterCombined(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?rule_id=dusting&severity=high&min_score=50", bytes.NewReader(body))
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

	// If there are flags, they should all be dusting/high
	for _, flag := range result.Flags {
		if flag.Rule != "dusting" {
			t.Errorf("filtered flag should be dusting, got %s", flag.Rule)
		}
		if flag.Severity != "high" {
			t.Errorf("filtered flag should be high severity, got %v", flag.Severity)
		}
	}

	// Score should be >= 50
	if result.Score < 50 {
		t.Errorf("filtered result score should be >= 50, got %d", result.Score)
	}
}

// TestAnalyzeWithInvalidFilter tests that invalid filter parameters return error
func TestAnalyzeWithInvalidFilter(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantError string
	}{
		{"invalid rule_id", "?rule_id=invalid", "invalid rule_id"},
		{"invalid severity", "?severity=critical", "invalid severity"},
		{"invalid min_score", "?min_score=abc", "min_score must be 0-100"},
		{"min > max score", "?min_score=80&max_score=20", "min_score 80 cannot be greater than max_score 20"},
		{"invalid min_ops", "?min_ops=-5", "min_ops must be non-negative"},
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

			var errorResp map[string]string
			if err := json.NewDecoder(w.Body).Decode(&errorResp); err != nil {
				t.Fatalf("decode error response: %v", err)
			}

			detail, ok := errorResp["detail"]
			if !ok {
				t.Fatalf("response missing 'detail' field")
			}

			if !bytes.Contains([]byte(detail), []byte(tt.wantError)) {
				t.Errorf("expected error containing %q, got %q", tt.wantError, detail)
			}
		})
	}
}

// TestAnalyzeFilterPreservesMetadata tests that filtering preserves account metadata
func TestAnalyzeFilterPreservesMetadata(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?severity=high", bytes.NewReader(body))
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

	// Verify metadata is preserved
	if result.Source.Account != "GDEMO000000000000000000000000000000000000000000000000000000" {
		t.Errorf("account mismatch: got %s", result.Source.Account)
	}

	if result.Source.Network != "testnet" {
		t.Errorf("network mismatch: got %s", result.Source.Network)
	}

	if result.Metadata.AnalyzedAt.IsZero() {
		t.Error("AnalyzedAt should be set")
	}
}

// TestAnalyzeFilterNoMatches tests filtering with no matching results
func TestAnalyzeFilterNoMatches(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	// Use a very restrictive filter that likely has no matches
	req := httptest.NewRequest("POST", "/analyze?rule_id=large_transfer&min_score=100", bytes.NewReader(body))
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

	// When no flags match, should return empty flags array and low severity
	if len(result.Flags) != 0 {
		t.Errorf("expected no flags with restrictive filter, got %d", len(result.Flags))
	}

	// Score should be recalculated to 0 when no flags match
	if result.Score != 0 {
		t.Errorf("expected score=0 with no matches, got %d", result.Score)
	}
}

// TestAnalyzeScoreRangeFilter tests filtering by min_score and max_score
func TestAnalyzeScoreRangeFilter(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?min_score=20&max_score=80", bytes.NewReader(body))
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

	// Result score should be within range (or empty if no matches)
	if result.Score > 0 && (result.Score < 20 || result.Score > 80) {
		t.Errorf("filtered result score %d outside range [20, 80]", result.Score)
	}
}

// Helper: Add timestamp to test to ensure it's recent
func isRecentTimestamp(ts time.Time) bool {
	return time.Since(ts) < 5*time.Second
}

package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/poltergeist-astral/poltergeist-astral/internal/config"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
)

// TestAnalyzeWithPaginationFirstPage tests pagination on first page
func TestAnalyzeWithPaginationFirstPage(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?page=1&page_size=10", bytes.NewReader(body))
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

	// Verify pagination info is present
	if paginatedResp.Pagination == nil {
		t.Fatalf("Pagination info missing")
	}

	if paginatedResp.Pagination.Page != 1 {
		t.Errorf("expected Page=1, got %d", paginatedResp.Pagination.Page)
	}

	if paginatedResp.Pagination.PageSize != 10 {
		t.Errorf("expected PageSize=10, got %d", paginatedResp.Pagination.PageSize)
	}

	if paginatedResp.Data == nil {
		t.Fatalf("Data missing in response")
	}

	// Flags should be <= page_size
	if len(paginatedResp.Data.Flags) > 10 {
		t.Errorf("expected <= 10 flags, got %d", len(paginatedResp.Data.Flags))
	}
}

// TestAnalyzeWithPaginationDefaultPageSize tests default page size is used
func TestAnalyzeWithPaginationDefaultPageSize(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	// Only specify page, not page_size
	req := httptest.NewRequest("POST", "/analyze?page=1", bytes.NewReader(body))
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

	// Should use default page size
	if paginatedResp.Pagination.PageSize != DefaultPageSize {
		t.Errorf("expected default PageSize=%d, got %d", DefaultPageSize, paginatedResp.Pagination.PageSize)
	}
}

// TestAnalyzeWithoutPaginationReturnsDirectResult tests that result without pagination params returns flat response
func TestAnalyzeWithoutPaginationReturnsDirectResult(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	// No pagination parameters
	req := httptest.NewRequest("POST", "/analyze", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status code: got %d, want %d", w.Code, http.StatusOK)
	}

	// Should be a flat result, not a PaginatedResult
	var analysisResp result.AnalysisResult
	if err := json.NewDecoder(w.Body).Decode(&analysisResp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	// Source should be populated
	if analysisResp.Source.Account == "" {
		t.Error("Account missing in flat response")
	}
}

// TestAnalyzeWithPaginationAndFilter tests pagination combined with filters
func TestAnalyzeWithPaginationAndFilter(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	// Combine pagination with filters
	req := httptest.NewRequest("POST", "/analyze?severity=high&page=1&page_size=10", bytes.NewReader(body))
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

	// Verify both filter and pagination applied
	if paginatedResp.Pagination == nil {
		t.Fatalf("Pagination info missing")
	}

	// All flags should be high severity
	for _, flag := range paginatedResp.Data.Flags {
		if flag.Severity != "high" {
			t.Errorf("expected high severity, got %v", flag.Severity)
		}
	}

	// Should respect page_size
	if len(paginatedResp.Data.Flags) > 10 {
		t.Errorf("expected <= 10 flags with page_size=10, got %d", len(paginatedResp.Data.Flags))
	}
}

// TestAnalyzeWithInvalidPaginationParams tests invalid pagination parameters
func TestAnalyzeWithInvalidPaginationParams(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		wantError string
	}{
		{"invalid page", "?page=0", "page must be >= 1"},
		{"page not int", "?page=abc", "page must be >= 1"},
		{"page_size too small", "?page_size=0", "page_size must be between 1 and 100"},
		{"page_size too large", "?page_size=101", "page_size must be between 1 and 100"},
		{"page_size not int", "?page_size=xyz", "page_size must be between 1 and 100"},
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

// TestAnalyzeWithPaginationMetadataPreserved tests that pagination preserves result metadata
func TestAnalyzeWithPaginationMetadataPreserved(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?page=1&page_size=5", bytes.NewReader(body))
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

	// Verify metadata is preserved
	if paginatedResp.Data.Source.Account != "GDEMO000000000000000000000000000000000000000000000000000000" {
		t.Errorf("account mismatch after pagination")
	}

	if paginatedResp.Data.Source.Network != "testnet" {
		t.Errorf("network mismatch after pagination")
	}

	if paginatedResp.Data.Metadata.AnalyzedAt.IsZero() {
		t.Error("AnalyzedAt should be set")
	}
}

// TestAnalyzeWithPaginationTotalPages tests total_pages calculation
func TestAnalyzeWithPaginationTotalPages(t *testing.T) {
	cfg := newTestConfig()
	logger := newTestLogger()
	server := New(cfg, logger)

	payload := map[string]string{
		"account": "GDEMO000000000000000000000000000000000000000000000000000000",
		"network": "testnet",
	}

	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/analyze?page=1&page_size=1", bytes.NewReader(body))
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

	// TotalPages should be calculated correctly
	if paginatedResp.Pagination.TotalPages > 0 {
		expectedPages := (paginatedResp.Pagination.Total + paginatedResp.Pagination.PageSize - 1) / paginatedResp.Pagination.PageSize
		if paginatedResp.Pagination.TotalPages != expectedPages {
			t.Errorf("TotalPages=%d, expected %d", paginatedResp.Pagination.TotalPages, expectedPages)
		}
	}
}

// Add bytes import for Contains
import "bytes"

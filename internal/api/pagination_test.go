package api

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestParsePaginationParamsDefaults(t *testing.T) {
	q := url.Values{}
	params, err := ParsePaginationParams(q)
	if err != nil {
		t.Fatalf("ParsePaginationParams failed: %v", err)
	}

	if params.Page != 1 {
		t.Errorf("expected Page=1, got %d", params.Page)
	}
	if params.PageSize != DefaultPageSize {
		t.Errorf("expected PageSize=%d, got %d", DefaultPageSize, params.PageSize)
	}
}

func TestParsePaginationParamsCustom(t *testing.T) {
	q := url.Values{}
	q.Set("page", "3")
	q.Set("page_size", "50")

	params, err := ParsePaginationParams(q)
	if err != nil {
		t.Fatalf("ParsePaginationParams failed: %v", err)
	}

	if params.Page != 3 {
		t.Errorf("expected Page=3, got %d", params.Page)
	}
	if params.PageSize != 50 {
		t.Errorf("expected PageSize=50, got %d", params.PageSize)
	}
}

func TestParsePaginationParamsValidation(t *testing.T) {
	tests := []struct {
		name    string
		page    string
		ps      string
		wantErr string
	}{
		{"page < 1", "0", "", "page must be >= 1"},
		{"page negative", "-5", "", "page must be >= 1"},
		{"page not int", "abc", "", "page must be >= 1"},
		{"page_size < min", "", "0", "page_size must be between 1 and 100"},
		{"page_size > max", "", "101", "page_size must be between 1 and 100"},
		{"page_size not int", "", "xyz", "page_size must be between 1 and 100"},
		{"both invalid", "0", "101", "page must be >= 1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}
			if tt.page != "" {
				q.Set("page", tt.page)
			}
			if tt.ps != "" {
				q.Set("page_size", tt.ps)
			}

			_, err := ParsePaginationParams(q)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestPaginateResultFirstPage(t *testing.T) {
	res := createTestResultWithFlags(50)
	params := &PaginationParams{Page: 1, PageSize: 20}

	paginated := PaginateResult(res, params)

	if paginated == nil {
		t.Fatalf("PaginateResult returned nil")
	}

	if len(paginated.Data.Flags) != 20 {
		t.Errorf("expected 20 flags on page 1, got %d", len(paginated.Data.Flags))
	}

	if paginated.Pagination.Page != 1 {
		t.Errorf("expected Page=1, got %d", paginated.Pagination.Page)
	}
	if paginated.Pagination.Total != 50 {
		t.Errorf("expected Total=50, got %d", paginated.Pagination.Total)
	}
	if paginated.Pagination.TotalPages != 3 {
		t.Errorf("expected TotalPages=3, got %d", paginated.Pagination.TotalPages)
	}
}

func TestPaginateResultMiddlePage(t *testing.T) {
	res := createTestResultWithFlags(50)
	params := &PaginationParams{Page: 2, PageSize: 20}

	paginated := PaginateResult(res, params)

	if len(paginated.Data.Flags) != 20 {
		t.Errorf("expected 20 flags on page 2, got %d", len(paginated.Data.Flags))
	}

	if paginated.Pagination.Page != 2 {
		t.Errorf("expected Page=2, got %d", paginated.Pagination.Page)
	}
}

func TestPaginateResultLastPage(t *testing.T) {
	res := createTestResultWithFlags(50)
	params := &PaginationParams{Page: 3, PageSize: 20}

	paginated := PaginateResult(res, params)

	// Last page should have 10 items (50 total, 20 per page)
	if len(paginated.Data.Flags) != 10 {
		t.Errorf("expected 10 flags on page 3, got %d", len(paginated.Data.Flags))
	}

	if paginated.Pagination.Page != 3 {
		t.Errorf("expected Page=3, got %d", paginated.Pagination.Page)
	}
	if paginated.Pagination.TotalPages != 3 {
		t.Errorf("expected TotalPages=3, got %d", paginated.Pagination.TotalPages)
	}
}

func TestPaginateResultEmptyResult(t *testing.T) {
	res := createTestResultWithFlags(0)
	params := &PaginationParams{Page: 1, PageSize: 20}

	paginated := PaginateResult(res, params)

	if len(paginated.Data.Flags) != 0 {
		t.Errorf("expected 0 flags, got %d", len(paginated.Data.Flags))
	}

	if paginated.Pagination.Total != 0 {
		t.Errorf("expected Total=0, got %d", paginated.Pagination.Total)
	}
	if paginated.Pagination.TotalPages != 0 {
		t.Errorf("expected TotalPages=0, got %d", paginated.Pagination.TotalPages)
	}
}

func TestPaginateResultPageOutOfRange(t *testing.T) {
	res := createTestResultWithFlags(30)
	params := &PaginationParams{Page: 10, PageSize: 20} // Page 10 doesn't exist

	paginated := PaginateResult(res, params)

	// Should clamp to last valid page
	if paginated.Pagination.Page != 2 {
		t.Errorf("expected clamped Page=2, got %d", paginated.Pagination.Page)
	}
	if len(paginated.Data.Flags) != 10 {
		t.Errorf("expected 10 flags (remaining), got %d", len(paginated.Data.Flags))
	}
}

func TestPaginateResultSmallPageSize(t *testing.T) {
	res := createTestResultWithFlags(5)
	params := &PaginationParams{Page: 1, PageSize: 1}

	paginated := PaginateResult(res, params)

	if len(paginated.Data.Flags) != 1 {
		t.Errorf("expected 1 flag with PageSize=1, got %d", len(paginated.Data.Flags))
	}
	if paginated.Pagination.TotalPages != 5 {
		t.Errorf("expected TotalPages=5, got %d", paginated.Pagination.TotalPages)
	}
}

func TestPaginateResultLargePageSize(t *testing.T) {
	res := createTestResultWithFlags(30)
	params := &PaginationParams{Page: 1, PageSize: 100}

	paginated := PaginateResult(res, params)

	// All results should fit on page 1
	if len(paginated.Data.Flags) != 30 {
		t.Errorf("expected 30 flags, got %d", len(paginated.Data.Flags))
	}
	if paginated.Pagination.TotalPages != 1 {
		t.Errorf("expected TotalPages=1, got %d", paginated.Pagination.TotalPages)
	}
}

func TestPaginateResultMetadataPreserved(t *testing.T) {
	res := createTestResultWithFlags(50)
	params := &PaginationParams{Page: 2, PageSize: 20}

	paginated := PaginateResult(res, params)

	// Verify metadata is preserved
	if paginated.Data.Source.Account != res.Source.Account {
		t.Errorf("account mismatch after pagination")
	}
	if paginated.Data.Source.Network != res.Source.Network {
		t.Errorf("network mismatch after pagination")
	}
	if paginated.Data.Severity != res.Severity {
		t.Errorf("severity mismatch after pagination")
	}
}

func TestPaginateResultNilResult(t *testing.T) {
	params := &PaginationParams{Page: 1, PageSize: 20}
	paginated := PaginateResult(nil, params)

	if paginated != nil {
		t.Errorf("expected nil for nil result, got %v", paginated)
	}
}

func TestPaginationBoundaryConditions(t *testing.T) {
	tests := []struct {
		name     string
		total    int
		page     int
		ps       int
		expCount int
		expTotal int
		expPages int
	}{
		{"single page exactly", 20, 1, 20, 20, 20, 1},
		{"single page partial", 15, 1, 20, 15, 15, 1},
		{"exact multiple", 100, 2, 25, 25, 100, 4},
		{"single item", 1, 1, 1, 1, 1, 1},
		{"many pages", 1000, 5, 50, 50, 1000, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := createTestResultWithFlags(tt.total)
			params := &PaginationParams{Page: tt.page, PageSize: tt.ps}

			paginated := PaginateResult(res, params)

			if len(paginated.Data.Flags) != tt.expCount {
				t.Errorf("expected %d flags, got %d", tt.expCount, len(paginated.Data.Flags))
			}
			if paginated.Pagination.Total != tt.expTotal {
				t.Errorf("expected Total=%d, got %d", tt.expTotal, paginated.Pagination.Total)
			}
			if paginated.Pagination.TotalPages != tt.expPages {
				t.Errorf("expected TotalPages=%d, got %d", tt.expPages, paginated.Pagination.TotalPages)
			}
		})
	}
}

// Helper function to create test result with specified number of flags
func createTestResultWithFlags(count int) *result.AnalysisResult {
	flags := make([]result.Flag, count)
	for i := 0; i < count; i++ {
		flags[i] = result.Flag{
			Rule:      "test_rule",
			Severity:  rules.SeverityLow,
			Timestamp: time.Now(),
			Details:   map[string]interface{}{},
		}
	}

	return &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{
			ScannedOperations: 100,
			TruncatedAt:       false,
			AnalyzedAt:        time.Now(),
		},
		Flags:    flags,
		Severity: "low",
		Score:    0,
	}
}

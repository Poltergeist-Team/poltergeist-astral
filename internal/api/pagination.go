package api

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
)

// PaginationParams holds pagination parameters.
type PaginationParams struct {
	Page     int // Page number (1-indexed), default 1
	PageSize int // Results per page, default 20
}

// DefaultPageSize is the default number of results per page.
const DefaultPageSize = 20

// MaxPageSize is the maximum allowed page size to prevent abuse.
const MaxPageSize = 100

// MinPageSize is the minimum allowed page size.
const MinPageSize = 1

// ParsePaginationParams extracts pagination parameters from query string.
func ParsePaginationParams(q url.Values) (*PaginationParams, error) {
	params := &PaginationParams{
		Page:     1,
		PageSize: DefaultPageSize,
	}

	// Parse page number
	if page := q.Get("page"); page != "" {
		p, err := strconv.Atoi(page)
		if err != nil || p < 1 {
			return nil, fmt.Errorf("page must be >= 1, got %s", page)
		}
		params.Page = p
	}

	// Parse page size
	if pageSize := q.Get("page_size"); pageSize != "" {
		ps, err := strconv.Atoi(pageSize)
		if err != nil || ps < MinPageSize || ps > MaxPageSize {
			return nil, fmt.Errorf("page_size must be between %d and %d, got %s", MinPageSize, MaxPageSize, pageSize)
		}
		params.PageSize = ps
	}

	return params, nil
}

// PaginatedResult wraps an analysis result with pagination metadata.
type PaginatedResult struct {
	Data       *result.AnalysisResult `json:"data"`
	Pagination *PaginationInfo        `json:"pagination"`
}

// PaginationInfo holds pagination metadata.
type PaginationInfo struct {
	Page      int `json:"page"`
	PageSize  int `json:"page_size"`
	Total     int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// PaginateResult applies pagination to an analysis result.
// Returns a PaginatedResult with paginated flags and pagination metadata.
func PaginateResult(res *result.AnalysisResult, params *PaginationParams) *PaginatedResult {
	if res == nil {
		return nil
	}

	total := len(res.Flags)
	totalPages := (total + params.PageSize - 1) / params.PageSize

	// Clamp page to valid range
	page := params.Page
	if page < 1 {
		page = 1
	}
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}

	// Calculate slice boundaries
	start := (page - 1) * params.PageSize
	end := start + params.PageSize
	if end > total {
		end = total
	}

	// Create paginated result
	paginatedRes := *res
	if start < total {
		paginatedRes.Flags = res.Flags[start:end]
	} else {
		paginatedRes.Flags = []result.Flag{}
	}

	return &PaginatedResult{
		Data: &paginatedRes,
		Pagination: &PaginationInfo{
			Page:       page,
			PageSize:   params.PageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}
}

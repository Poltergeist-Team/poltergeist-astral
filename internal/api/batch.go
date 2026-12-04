package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/stellar"
)

// BatchAnalysisRequest represents a request to analyze multiple accounts.
type BatchAnalysisRequest struct {
	Accounts []string `json:"accounts"`
	Network  string   `json:"network"`
	MaxOps   int      `json:"maxOps"`
}

// BatchAnalysisResponse contains results for multiple accounts.
type BatchAnalysisResponse struct {
	Total      int                       `json:"total"`
	Successful int                       `json:"successful"`
	Failed     int                       `json:"failed"`
	Results    []BatchAnalysisResult     `json:"results"`
	Summary    BatchAnalysisSummary      `json:"summary"`
}

// BatchAnalysisResult contains the analysis result for a single account in batch.
type BatchAnalysisResult struct {
	Account  string                  `json:"account"`
	Status   string                  `json:"status"`
	Error    string                  `json:"error,omitempty"`
	Analysis *result.AnalysisResult  `json:"analysis,omitempty"`
}

// BatchAnalysisSummary provides aggregate statistics across all batch accounts.
type BatchAnalysisSummary struct {
	TotalFlagsFound        int               `json:"total_flags_found"`
	AccountsWithFlags      int               `json:"accounts_with_flags"`
	HighestRiskScore       int               `json:"highest_risk_score"`
	AverageRiskScore       float64           `json:"average_risk_score"`
	FlagsByRule            map[string]int    `json:"flags_by_rule"`
	FlagsBySeverity        map[string]int    `json:"flags_by_severity"`
	MostCommonRule         string            `json:"most_common_rule"`
	HighestRiskAccount     string            `json:"highest_risk_account"`
}

// handleBatch handles POST /batch/analyze requests.
func (s *Server) handleBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req BatchAnalysisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	defer r.Body.Close()

	// Validate request
	if len(req.Accounts) == 0 {
		s.writeError(w, http.StatusBadRequest, "At least one account is required")
		return
	}

	if len(req.Accounts) > 100 {
		s.writeError(w, http.StatusBadRequest, "Maximum 100 accounts per batch")
		return
	}

	// Set defaults
	if req.Network == "" {
		req.Network = "testnet"
	}
	if req.MaxOps == 0 {
		req.MaxOps = s.cfg.MaxOperationsLimit
	}

	// Check mainnet
	if req.Network == "mainnet" && !s.cfg.AllowMainnet {
		s.writeError(w, http.StatusUnprocessableEntity, "Mainnet is not enabled on this server")
		return
	}

	// Check rate limit
	ip := getClientIP(r)
	if !s.checkRateLimit(ip) {
		s.writeError(w, http.StatusTooManyRequests, "Rate limit exceeded")
		return
	}

	// Analyze all accounts concurrently
	response := analyzeBatch(r.Context(), s, req)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		s.logger.Error("error encoding batch response", "error", err)
	}
}

// analyzeBatch analyzes multiple accounts concurrently and returns results.
func analyzeBatch(ctx context.Context, s *Server, req BatchAnalysisRequest) *BatchAnalysisResponse {
	response := &BatchAnalysisResponse{
		Total:   len(req.Accounts),
		Results: make([]BatchAnalysisResult, 0, len(req.Accounts)),
		Summary: &BatchAnalysisSummary{
			FlagsByRule:     make(map[string]int),
			FlagsBySeverity: make(map[string]int),
		},
	}

	// Use a WaitGroup to limit concurrency
	sem := make(chan struct{}, 5) // Max 5 concurrent analyses
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, account := range req.Accounts {
		wg.Add(1)

		go func(acc string) {
			defer wg.Done()

			// Acquire semaphore slot
			sem <- struct{}{}
			defer func() { <-sem }()

			// Validate account
			if err := stellar.ValidateAccount(acc); err != nil {
				mu.Lock()
				response.Results = append(response.Results, BatchAnalysisResult{
					Account: acc,
					Status:  "error",
					Error:   fmt.Sprintf("Invalid account: %v", err),
				})
				response.Failed++
				mu.Unlock()
				return
			}

			// Create a timeout context for this account analysis
			analysisCtx, cancel := context.WithTimeout(ctx, s.cfg.HTTPTimeout)
			defer cancel()

			// Analyze account
			analysis, err := s.analyzer.Analyze(analysisCtx, req.Network, acc, req.MaxOps)
			if err != nil {
				mu.Lock()
				response.Results = append(response.Results, BatchAnalysisResult{
					Account: acc,
					Status:  "error",
					Error:   fmt.Sprintf("Analysis failed: %v", err),
				})
				response.Failed++
				mu.Unlock()
				return
			}

			mu.Lock()
			response.Results = append(response.Results, BatchAnalysisResult{
				Account:  acc,
				Status:   "success",
				Analysis: analysis,
			})
			response.Successful++

			// Update summary
			updateBatchSummary(response.Summary, analysis)

			mu.Unlock()
		}(account)
	}

	// Wait for all goroutines to complete
	wg.Wait()

	// Calculate average risk score
	if response.Successful > 0 {
		totalScore := 0
		for _, result := range response.Results {
			if result.Status == "success" && result.Analysis != nil {
				totalScore += result.Analysis.Score
			}
		}
		response.Summary.AverageRiskScore = float64(totalScore) / float64(response.Successful)
	}

	// Find most common rule
	maxCount := 0
	for rule, count := range response.Summary.FlagsByRule {
		if count > maxCount {
			maxCount = count
			response.Summary.MostCommonRule = rule
		}
	}

	return response
}

// updateBatchSummary aggregates statistics from one analysis result into the summary.
func updateBatchSummary(summary *BatchAnalysisSummary, analysis *result.AnalysisResult) {
	if analysis == nil {
		return
	}

	if len(analysis.Flags) > 0 {
		summary.AccountsWithFlags++
		summary.TotalFlagsFound += len(analysis.Flags)

		// Count by rule and severity
		for _, flag := range analysis.Flags {
			summary.FlagsByRule[flag.Rule]++
			summary.FlagsBySeverity[string(flag.Severity)]++
		}

		// Track highest risk
		if analysis.Score > summary.HighestRiskScore {
			summary.HighestRiskScore = analysis.Score
			summary.HighestRiskAccount = analysis.Source.Account
		}
	}
}

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/stellar"
)

// ComparisonRequest represents a request to compare two accounts.
type ComparisonRequest struct {
	AccountA string `json:"account_a"`
	AccountB string `json:"account_b"`
	Network  string `json:"network"`
	MaxOps   int    `json:"maxOps"`
}

// AccountComparison holds a side-by-side comparison of two accounts.
type AccountComparison struct {
	AccountA              *ComparisonStats `json:"account_a"`
	AccountB              *ComparisonStats `json:"account_b"`
	Similarity            float64          `json:"similarity"`
	RiskDifference        int              `json:"risk_difference"`
	CommonRules           []string         `json:"common_rules"`
	UniqueToA             []string         `json:"unique_to_a"`
	UniqueToB             []string         `json:"unique_to_b"`
	ActivityCorrelation   float64          `json:"activity_correlation"`
	TemporalAlignment     string           `json:"temporal_alignment"`
	ComparisonNarrative   string           `json:"comparison_narrative"`
}

// ComparisonStats holds minimal stats for comparison purposes.
type ComparisonStats struct {
	Account           string            `json:"account"`
	FlagsCount        int               `json:"flags_count"`
	HighestRiskScore  int               `json:"highest_risk_score"`
	Severity          string            `json:"severity"`
	FlagsByRule       map[string]int    `json:"flags_by_rule"`
	FlagsBySeverity   map[string]int    `json:"flags_by_severity"`
	ActiveDays        int               `json:"active_days"`
	TimeRangeSpan     int               `json:"time_range_span_days"`
}

// CompareAccounts compares two analyzed accounts and returns metrics.
func CompareAccounts(resA, resB *result.AnalysisResult) *AccountComparison {
	if resA == nil || resB == nil {
		return nil
	}

	statsA := computeComparisonStats(resA)
	statsB := computeComparisonStats(resB)

	comparison := &AccountComparison{
		AccountA: statsA,
		AccountB: statsB,
	}

	// Calculate similarity based on flags and rules
	comparison.Similarity = calculateSimilarity(resA, resB)

	// Calculate risk difference
	comparison.RiskDifference = statsA.HighestRiskScore - statsB.HighestRiskScore

	// Find common, unique rules
	comparison.CommonRules, comparison.UniqueToA, comparison.UniqueToB = findRuleDifferences(resA, resB)

	// Calculate activity correlation
	comparison.ActivityCorrelation = calculateActivityCorrelation(resA, resB)

	// Determine temporal alignment
	comparison.TemporalAlignment = determineTemporalAlignment(resA, resB)

	// Generate narrative
	comparison.ComparisonNarrative = generateComparisonNarrative(comparison, statsA, statsB)

	return comparison
}

// computeComparisonStats creates a lightweight stats object for comparison.
func computeComparisonStats(res *result.AnalysisResult) *ComparisonStats {
	stats := &ComparisonStats{
		Account:          res.Source.Account,
		FlagsCount:       len(res.Flags),
		HighestRiskScore: res.Score,
		Severity:         res.Severity,
		FlagsByRule:      make(map[string]int),
		FlagsBySeverity:  make(map[string]int),
	}

	activeD := make(map[string]bool)
	for _, flag := range res.Flags {
		stats.FlagsByRule[flag.Rule]++
		stats.FlagsBySeverity[string(flag.Severity)]++
		activeD[flag.Timestamp.Format("2006-01-02")] = true
	}

	stats.ActiveDays = len(activeD)

	// Calculate time range span
	if len(res.Flags) > 0 {
		earliest := res.Flags[0].Timestamp
		latest := res.Flags[0].Timestamp
		for _, f := range res.Flags {
			if f.Timestamp.Before(earliest) {
				earliest = f.Timestamp
			}
			if f.Timestamp.After(latest) {
				latest = f.Timestamp
			}
		}
		stats.TimeRangeSpan = int(latest.Sub(earliest).Hours() / 24)
	}

	return stats
}

// calculateSimilarity returns a 0-1 similarity score between two accounts.
// Based on shared rules, severity distribution, and flags count.
func calculateSimilarity(resA, resB *result.AnalysisResult) float64 {
	if len(resA.Flags) == 0 && len(resB.Flags) == 0 {
		return 1.0 // Both clean
	}

	if len(resA.Flags) == 0 || len(resB.Flags) == 0 {
		return 0.0 // One clean, one suspicious
	}

	// Count shared rules
	rulesA := make(map[string]bool)
	for _, f := range resA.Flags {
		rulesA[f.Rule] = true
	}

	shared := 0
	for _, f := range resB.Flags {
		if rulesA[f.Rule] {
			shared++
		}
	}

	// Similarity: shared flags / total unique flags
	total := len(resA.Flags) + len(resB.Flags) - shared
	if total == 0 {
		return 0.0
	}

	return float64(shared*2) / float64(total)
}

// findRuleDifferences returns common rules and unique-to-each rules.
func findRuleDifferences(resA, resB *result.AnalysisResult) (common, uniqueA, uniqueB []string) {
	rulesA := make(map[string]bool)
	rulesB := make(map[string]bool)

	for _, f := range resA.Flags {
		rulesA[f.Rule] = true
	}
	for _, f := range resB.Flags {
		rulesB[f.Rule] = true
	}

	// Find common
	for rule := range rulesA {
		if rulesB[rule] {
			common = append(common, rule)
		}
	}

	// Find unique to A
	for rule := range rulesA {
		if !rulesB[rule] {
			uniqueA = append(uniqueA, rule)
		}
	}

	// Find unique to B
	for rule := range rulesB {
		if !rulesA[rule] {
			uniqueB = append(uniqueB, rule)
		}
	}

	return
}

// calculateActivityCorrelation estimates if accounts are active at same times.
// Returns 0-1 score.
func calculateActivityCorrelation(resA, resB *result.AnalysisResult) float64 {
	if len(resA.Flags) == 0 || len(resB.Flags) == 0 {
		return 0.0
	}

	// Find time overlap
	earliestA := resA.Flags[0].Timestamp
	latestA := resA.Flags[0].Timestamp
	for _, f := range resA.Flags {
		if f.Timestamp.Before(earliestA) {
			earliestA = f.Timestamp
		}
		if f.Timestamp.After(latestA) {
			latestA = f.Timestamp
		}
	}

	earliestB := resB.Flags[0].Timestamp
	latestB := resB.Flags[0].Timestamp
	for _, f := range resB.Flags {
		if f.Timestamp.Before(earliestB) {
			earliestB = f.Timestamp
		}
		if f.Timestamp.After(latestB) {
			latestB = f.Timestamp
		}
	}

	// Calculate overlap period
	overlapStart := earliestA
	if earliestB.After(overlapStart) {
		overlapStart = earliestB
	}

	overlapEnd := latestA
	if latestB.Before(overlapEnd) {
		overlapEnd = latestB
	}

	if overlapStart.After(overlapEnd) {
		return 0.0 // No time overlap
	}

	// Correlation: ratio of overlapping flags to total
	overlapDuration := overlapEnd.Sub(overlapStart)
	totalDuration := latestA.Sub(earliestA)
	if latestB.Sub(earliestB) > totalDuration {
		totalDuration = latestB.Sub(earliestB)
	}

	return float64(overlapDuration.Hours()) / float64(totalDuration.Hours())
}

// determineTemporalAlignment describes the temporal relationship between accounts.
func determineTemporalAlignment(resA, resB *result.AnalysisResult) string {
	if len(resA.Flags) == 0 && len(resB.Flags) == 0 {
		return "both_inactive"
	}

	if len(resA.Flags) == 0 {
		return "a_inactive"
	}
	if len(resB.Flags) == 0 {
		return "b_inactive"
	}

	earliestA := resA.Flags[0].Timestamp
	latestA := resA.Flags[0].Timestamp
	for _, f := range resA.Flags {
		if f.Timestamp.Before(earliestA) {
			earliestA = f.Timestamp
		}
		if f.Timestamp.After(latestA) {
			latestA = f.Timestamp
		}
	}

	earliestB := resB.Flags[0].Timestamp
	latestB := resB.Flags[0].Timestamp
	for _, f := range resB.Flags {
		if f.Timestamp.Before(earliestB) {
			earliestB = f.Timestamp
		}
		if f.Timestamp.After(latestB) {
			latestB = f.Timestamp
		}
	}

	// Check if B started after A
	if earliestB.After(latestA) {
		return "sequential_ab"
	}
	// Check if A started after B
	if earliestA.After(latestB) {
		return "sequential_ba"
	}

	// Check for concurrent activity
	if earliestA.Before(earliestB) && latestA.After(latestB) {
		return "b_contained_in_a"
	}
	if earliestB.Before(earliestA) && latestB.After(latestA) {
		return "a_contained_in_b"
	}

	return "concurrent"
}

// generateComparisonNarrative creates a human-readable comparison summary.
func generateComparisonNarrative(comp *AccountComparison, statsA, statsB *ComparisonStats) string {
	parts := []string{}

	// Risk comparison
	if statsA.HighestRiskScore > statsB.HighestRiskScore {
		parts = append(parts, fmt.Sprintf("Account A poses higher risk (score %d vs %d)", statsA.HighestRiskScore, statsB.HighestRiskScore))
	} else if statsB.HighestRiskScore > statsA.HighestRiskScore {
		parts = append(parts, fmt.Sprintf("Account B poses higher risk (score %d vs %d)", statsB.HighestRiskScore, statsA.HighestRiskScore))
	} else {
		parts = append(parts, fmt.Sprintf("Both accounts have equal risk (score %d)", statsA.HighestRiskScore))
	}

	// Rule comparison
	if len(comp.CommonRules) > 0 {
		parts = append(parts, fmt.Sprintf("Both accounts exhibit %s patterns", strings.Join(comp.CommonRules, ", ")))
	}

	// Activity comparison
	if comp.ActivityCorrelation > 0.7 {
		parts = append(parts, "Accounts show highly correlated activity patterns")
	} else if comp.ActivityCorrelation > 0.3 {
		parts = append(parts, "Accounts show moderate activity overlap")
	} else if comp.ActivityCorrelation > 0 {
		parts = append(parts, "Accounts show minimal activity overlap")
	}

	// Temporal relationship
	switch comp.TemporalAlignment {
	case "concurrent":
		parts = append(parts, "Accounts were active during overlapping time periods")
	case "sequential_ab":
		parts = append(parts, "Account B became active after Account A ceased")
	case "sequential_ba":
		parts = append(parts, "Account A became active after Account B ceased")
	}

	// Similarity
	if comp.Similarity > 0.7 {
		parts = append(parts, "Accounts show very similar behavior patterns")
	} else if comp.Similarity > 0.3 {
		parts = append(parts, "Accounts show some behavioral similarity")
	}

	return strings.Join(parts, ". ")
}

// handleCompare handles POST /compare requests.
func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req ComparisonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid request: %v", err))
		return
	}
	defer r.Body.Close()

	// Set defaults
	if req.Network == "" {
		req.Network = "testnet"
	}
	if req.MaxOps == 0 {
		req.MaxOps = s.cfg.MaxOperationsLimit
	}

	// Validate accounts
	if err := stellar.ValidateAccount(req.AccountA); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Invalid account_a: %v", err))
		return
	}
	if err := stellar.ValidateAccount(req.AccountB); err != nil {
		s.writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("Invalid account_b: %v", err))
		return
	}

	if req.AccountA == req.AccountB {
		s.writeError(w, http.StatusBadRequest, "Cannot compare account with itself")
		return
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

	// Analyze both accounts
	ctx, cancel := context.WithTimeout(r.Context(), s.cfg.HTTPTimeout*2) // Double timeout for two analyses
	defer cancel()

	resA, err := s.analyzer.Analyze(ctx, req.Network, req.AccountA, req.MaxOps)
	if err != nil {
		if herr, ok := err.(*horizon.HorizonError); ok && herr.Type == horizon.ErrTypeNotFound {
			s.writeError(w, http.StatusNotFound, "Account A not found")
		} else {
			s.writeError(w, http.StatusInternalServerError, "Failed to analyze account A")
		}
		return
	}

	resB, err := s.analyzer.Analyze(ctx, req.Network, req.AccountB, req.MaxOps)
	if err != nil {
		if herr, ok := err.(*horizon.HorizonError); ok && herr.Type == horizon.ErrTypeNotFound {
			s.writeError(w, http.StatusNotFound, "Account B not found")
		} else {
			s.writeError(w, http.StatusInternalServerError, "Failed to analyze account B")
		}
		return
	}

	// Compare
	comparison := CompareAccounts(resA, resB)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(comparison); err != nil {
		s.logger.Error("error encoding comparison response", "error", err)
	}
}

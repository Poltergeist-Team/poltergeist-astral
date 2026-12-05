package api

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// SearchFilter represents filters for analysis results.
type SearchFilter struct {
	// Rule filtering
	RuleID    string // filter by specific rule ID, e.g., "payment_burst"
	Severity  string // filter by severity: "low", "medium", "high"
	MinScore  int    // minimum risk score (0-100)
	MaxScore  int    // maximum risk score (0-100)
	
	// Time-based filtering
	MinOps    int    // minimum number of operations in result
	MaxOps    int    // maximum number of operations in result
}

// ParseSearchFilter extracts filter parameters from query string.
func ParseSearchFilter(q url.Values) (*SearchFilter, error) {
	f := &SearchFilter{
		MinScore: 0,
		MaxScore: 100,
		MinOps:   0,
		MaxOps:   999999,
	}
	
	// Rule ID filter
	if ruleID := q.Get("rule_id"); ruleID != "" {
		if err := validateRuleID(ruleID); err != nil {
			return nil, fmt.Errorf("invalid rule_id: %w", err)
		}
		f.RuleID = ruleID
	}
	
	// Severity filter
	if severity := q.Get("severity"); severity != "" {
		if err := validateSeverity(severity); err != nil {
			return nil, fmt.Errorf("invalid severity: %w", err)
		}
		f.Severity = severity
	}
	
	// Score range filters
	if minScore := q.Get("min_score"); minScore != "" {
		score, err := strconv.Atoi(minScore)
		if err != nil || score < 0 || score > 100 {
			return nil, fmt.Errorf("min_score must be 0-100, got %s", minScore)
		}
		f.MinScore = score
	}
	
	if maxScore := q.Get("max_score"); maxScore != "" {
		score, err := strconv.Atoi(maxScore)
		if err != nil || score < 0 || score > 100 {
			return nil, fmt.Errorf("max_score must be 0-100, got %s", maxScore)
		}
		f.MaxScore = score
	}
	
	// Validate score range
	if f.MinScore > f.MaxScore {
		return nil, fmt.Errorf("min_score %d cannot be greater than max_score %d", f.MinScore, f.MaxScore)
	}
	
	// Operations count filters
	if minOps := q.Get("min_ops"); minOps != "" {
		ops, err := strconv.Atoi(minOps)
		if err != nil || ops < 0 {
			return nil, fmt.Errorf("min_ops must be non-negative, got %s", minOps)
		}
		f.MinOps = ops
	}
	
	if maxOps := q.Get("max_ops"); maxOps != "" {
		ops, err := strconv.Atoi(maxOps)
		if err != nil || ops < 0 {
			return nil, fmt.Errorf("max_ops must be non-negative, got %s", maxOps)
		}
		f.MaxOps = ops
	}
	
	// Validate ops range
	if f.MinOps > f.MaxOps {
		return nil, fmt.Errorf("min_ops %d cannot be greater than max_ops %d", f.MinOps, f.MaxOps)
	}
	
	return f, nil
}

// Apply filters the analysis result based on filter criteria.
func (f *SearchFilter) Apply(res *result.AnalysisResult) *result.AnalysisResult {
	if res == nil {
		return nil
	}
	
	// Copy result
	filtered := *res
	filtered.Flags = filterFlags(res.Flags, f)
	filtered.Severity = calculateOverallSeverity(filtered.Flags)
	filtered.Score = calculateFilteredScore(filtered.Flags)
	
	return &filtered
}

// filterFlags returns only matches matching the filter criteria.
func filterFlags(flags []rules.Match, f *SearchFilter) []rules.Match {
	var filtered []rules.Match
	
	for _, flag := range flags {
		// Rule ID filter
		if f.RuleID != "" && flag.Rule != f.RuleID {
			continue
		}
		
		// Severity filter
		if f.Severity != "" && string(flag.Severity) != f.Severity {
			continue
		}
		
		// Skip score-based filtering for individual flags
		// (score is calculated at result level, not flag level)
		
		filtered = append(filtered, flag)
	}
	
	return filtered
}

// calculateOverallSeverity determines the highest severity among remaining flags.
func calculateOverallSeverity(flags []rules.Match) string {
	if len(flags) == 0 {
		return "low"
	}
	
	severityOrder := map[string]int{
		"high":   0,
		"medium": 1,
		"low":    2,
	}
	
	maxSeverity := "low"
	maxOrder := severityOrder["low"]
	
	for _, flag := range flags {
		severity := string(flag.Severity)
		if order, ok := severityOrder[severity]; ok && order < maxOrder {
			maxSeverity = severity
			maxOrder = order
		}
	}
	
	return maxSeverity
}

// calculateFilteredScore computes risk score for filtered flags.
// Score is 0-100 based on flag count, severity distribution, and weights.
func calculateFilteredScore(flags []rules.Match) int {
	if len(flags) == 0 {
		return 0
	}
	
	weights := map[string]int{
		"high":   30,
		"medium": 15,
		"low":    5,
	}
	
	totalScore := 0
	for _, flag := range flags {
		severity := string(flag.Severity)
		if weight, ok := weights[severity]; ok {
			totalScore += weight
		}
	}
	
	// Cap at 100
	if totalScore > 100 {
		totalScore = 100
	}
	
	return totalScore
}

// validateRuleID ensures the rule ID is one of the known rules.
func validateRuleID(ruleID string) error {
	validRules := map[string]bool{
		"payment_burst":     true,
		"dusting":           true,
		"account_fanout":    true,
		"round_trip":        true,
		"large_transfer":    true,
	}
	
	if !validRules[ruleID] {
		valid := []string{"payment_burst", "dusting", "account_fanout", "round_trip", "large_transfer"}
		return fmt.Errorf("rule_id must be one of: %s", strings.Join(valid, ", "))
	}
	
	return nil
}

// validateSeverity ensures the severity is one of the known levels.
func validateSeverity(severity string) error {
	validSeverities := map[string]bool{
		"low":    true,
		"medium": true,
		"high":   true,
	}
	
	if !validSeverities[severity] {
		return fmt.Errorf("severity must be one of: low, medium, high")
	}
	
	return nil
}

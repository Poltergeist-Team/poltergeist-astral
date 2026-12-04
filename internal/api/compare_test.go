package api

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestCompareAccountsIdentical(t *testing.T) {
	now := time.Now()

	res := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
		},
		Severity: "high",
		Score:    30,
	}

	comp := CompareAccounts(res, res)

	if comp.Similarity != 1.0 {
		t.Errorf("expected similarity=1.0 for identical accounts, got %f", comp.Similarity)
	}

	if comp.RiskDifference != 0 {
		t.Errorf("expected risk difference=0, got %d", comp.RiskDifference)
	}
}

func TestCompareAccountsBothClean(t *testing.T) {
	resA := &result.AnalysisResult{
		Source:   result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000001", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags:    []result.Flag{},
		Severity: "low",
		Score:    0,
	}

	resB := &result.AnalysisResult{
		Source:   result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000002", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags:    []result.Flag{},
		Severity: "low",
		Score:    0,
	}

	comp := CompareAccounts(resA, resB)

	if comp.Similarity != 1.0 {
		t.Errorf("expected similarity=1.0 for both clean, got %f", comp.Similarity)
	}

	if comp.TemporalAlignment != "both_inactive" {
		t.Errorf("expected temporal alignment 'both_inactive', got %s", comp.TemporalAlignment)
	}
}

func TestCompareAccountsOneClean(t *testing.T) {
	now := time.Now()

	resA := &result.AnalysisResult{
		Source:   result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000001", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags:    []result.Flag{},
		Severity: "low",
		Score:    0,
	}

	resB := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000002", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
		},
		Severity: "medium",
		Score:    15,
	}

	comp := CompareAccounts(resA, resB)

	if comp.Similarity != 0.0 {
		t.Errorf("expected similarity=0.0 when one clean, got %f", comp.Similarity)
	}

	if comp.TemporalAlignment != "b_inactive" {
		t.Errorf("expected 'b_inactive', got %s", comp.TemporalAlignment)
	}
}

func TestCompareAccountsCommonRules(t *testing.T) {
	now := time.Now()

	resA := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000001", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
		},
		Severity: "high",
		Score:    45,
	}

	resB := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000002", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "large_transfer", Severity: rules.SeverityLow, Timestamp: now},
		},
		Severity: "medium",
		Score:    20,
	}

	comp := CompareAccounts(resA, resB)

	if len(comp.CommonRules) != 1 || comp.CommonRules[0] != "dusting" {
		t.Errorf("expected common rule 'dusting', got %v", comp.CommonRules)
	}

	if len(comp.UniqueToA) == 0 || comp.UniqueToA[0] != "payment_burst" {
		t.Errorf("expected 'payment_burst' unique to A")
	}

	if len(comp.UniqueToB) == 0 || comp.UniqueToB[0] != "large_transfer" {
		t.Errorf("expected 'large_transfer' unique to B")
	}
}

func TestCompareAccountsRiskDifference(t *testing.T) {
	now := time.Now()

	resA := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000001", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
		},
		Severity: "high",
		Score:    60,
	}

	resB := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000002", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "round_trip", Severity: rules.SeverityLow, Timestamp: now},
		},
		Severity: "low",
		Score:    5,
	}

	comp := CompareAccounts(resA, resB)

	if comp.RiskDifference != 55 {
		t.Errorf("expected risk difference 55, got %d", comp.RiskDifference)
	}
}

func TestComputeComparisonStats(t *testing.T) {
	now := time.Now()

	res := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now.Add(1 * time.Hour)},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now.Add(24 * time.Hour)},
		},
		Severity: "high",
		Score:    75,
	}

	stats := computeComparisonStats(res)

	if stats.FlagsCount != 3 {
		t.Errorf("expected 3 flags, got %d", stats.FlagsCount)
	}

	if stats.FlagsByRule["dusting"] != 2 {
		t.Errorf("expected 2 dusting flags, got %d", stats.FlagsByRule["dusting"])
	}

	if stats.FlagsBySeverity["high"] != 2 {
		t.Errorf("expected 2 high severity, got %d", stats.FlagsBySeverity["high"])
	}

	if stats.ActiveDays != 2 {
		t.Errorf("expected 2 active days, got %d", stats.ActiveDays)
	}
}

func TestCalculateSimilarity(t *testing.T) {
	tests := []struct {
		name       string
		flagsA     []string
		flagsB     []string
		expectedSim float64
	}{
		{"identical", []string{"a", "b"}, []string{"a", "b"}, 1.0},
		{"no overlap", []string{"a", "b"}, []string{"c", "d"}, 0.0},
		{"partial overlap", []string{"a", "b", "c"}, []string{"b", "c", "d"}, 0.5},
	}

	now := time.Now()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flagsA := make([]result.Flag, len(tt.flagsA))
			for i, rule := range tt.flagsA {
				flagsA[i] = result.Flag{Rule: rule, Severity: rules.SeverityLow, Timestamp: now}
			}

			flagsB := make([]result.Flag, len(tt.flagsB))
			for i, rule := range tt.flagsB {
				flagsB[i] = result.Flag{Rule: rule, Severity: rules.SeverityLow, Timestamp: now}
			}

			resA := &result.AnalysisResult{
				Source: result.Source{Account: "A", Network: "testnet"},
				Flags: flagsA,
				Severity: "low",
				Score: 0,
			}

			resB := &result.AnalysisResult{
				Source: result.Source{Account: "B", Network: "testnet"},
				Flags: flagsB,
				Severity: "low",
				Score: 0,
			}

			sim := calculateSimilarity(resA, resB)
			if sim != tt.expectedSim {
				t.Errorf("expected similarity %f, got %f", tt.expectedSim, sim)
			}
		})
	}
}

func TestFindRuleDifferences(t *testing.T) {
	now := time.Now()

	resA := &result.AnalysisResult{
		Source: result.Source{Account: "A", Network: "testnet"},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "large_transfer", Severity: rules.SeverityLow, Timestamp: now},
		},
		Severity: "high",
		Score: 50,
	}

	resB := &result.AnalysisResult{
		Source: result.Source{Account: "B", Network: "testnet"},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "account_fanout", Severity: rules.SeverityHigh, Timestamp: now},
		},
		Severity: "high",
		Score: 40,
	}

	common, uniqueA, uniqueB := findRuleDifferences(resA, resB)

	if len(common) != 1 || common[0] != "dusting" {
		t.Errorf("expected common rule 'dusting', got %v", common)
	}

	if len(uniqueA) != 2 {
		t.Errorf("expected 2 rules unique to A, got %d", len(uniqueA))
	}

	if len(uniqueB) != 1 || uniqueB[0] != "account_fanout" {
		t.Errorf("expected 'account_fanout' unique to B, got %v", uniqueB)
	}
}

func TestTemporalAlignment(t *testing.T) {
	tests := []struct {
		name     string
		startA   time.Duration
		endA     time.Duration
		startB   time.Duration
		endB     time.Duration
		expected string
	}{
		{"concurrent", 0, 10, 2, 8, "concurrent"},
		{"sequential_ab", 0, 10, 15, 20, "sequential_ab"},
		{"sequential_ba", 15, 20, 0, 10, "sequential_ba"},
		{"b_contained_in_a", 0, 20, 5, 10, "b_contained_in_a"},
		{"a_contained_in_b", 5, 10, 0, 20, "a_contained_in_b"},
	}

	now := time.Now()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			flagsA := []result.Flag{
				{Rule: "r1", Severity: rules.SeverityLow, Timestamp: now.Add(tt.startA * time.Hour)},
				{Rule: "r1", Severity: rules.SeverityLow, Timestamp: now.Add(tt.endA * time.Hour)},
			}

			flagsB := []result.Flag{
				{Rule: "r2", Severity: rules.SeverityLow, Timestamp: now.Add(tt.startB * time.Hour)},
				{Rule: "r2", Severity: rules.SeverityLow, Timestamp: now.Add(tt.endB * time.Hour)},
			}

			resA := &result.AnalysisResult{Source: result.Source{Account: "A"}, Flags: flagsA, Severity: "low", Score: 0}
			resB := &result.AnalysisResult{Source: result.Source{Account: "B"}, Flags: flagsB, Severity: "low", Score: 0}

			alignment := determineTemporalAlignment(resA, resB)
			if alignment != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, alignment)
			}
		})
	}
}

func TestActivityCorrelation(t *testing.T) {
	now := time.Now()

	// Create accounts with no overlap
	resA := &result.AnalysisResult{
		Source: result.Source{Account: "A"},
		Flags: []result.Flag{
			{Rule: "r1", Severity: rules.SeverityLow, Timestamp: now},
			{Rule: "r1", Severity: rules.SeverityLow, Timestamp: now.Add(5 * time.Hour)},
		},
		Severity: "low",
		Score: 0,
	}

	resB := &result.AnalysisResult{
		Source: result.Source{Account: "B"},
		Flags: []result.Flag{
			{Rule: "r2", Severity: rules.SeverityLow, Timestamp: now.Add(10 * time.Hour)},
			{Rule: "r2", Severity: rules.SeverityLow, Timestamp: now.Add(15 * time.Hour)},
		},
		Severity: "low",
		Score: 0,
	}

	corr := calculateActivityCorrelation(resA, resB)
	if corr > 0 {
		t.Errorf("expected 0 correlation for non-overlapping, got %f", corr)
	}
}

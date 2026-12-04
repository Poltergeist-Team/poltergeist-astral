package api

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestComputeAccountStatsEmpty(t *testing.T) {
	res := &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{
			ScannedOperations: 0,
			TruncatedAt:       false,
			AnalyzedAt:        time.Now(),
		},
		Flags:    []result.Flag{},
		Severity: "low",
		Score:    0,
	}

	stats := ComputeAccountStats(res)

	if stats.Account != "GDEMO000000000000000000000000000000000000000000000000000000" {
		t.Errorf("account mismatch")
	}

	if stats.FlagsCount != 0 {
		t.Errorf("expected 0 flags, got %d", stats.FlagsCount)
	}

	if stats.OverallRisk != "low" {
		t.Errorf("expected risk=low, got %s", stats.OverallRisk)
	}
}

func TestComputeAccountStatsWithFlags(t *testing.T) {
	now := time.Now()

	res := &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{
			ScannedOperations: 100,
			TruncatedAt:       false,
			AnalyzedAt:        now,
		},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now.Add(-2 * time.Hour)},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now.Add(-1 * time.Hour)},
			{Rule: "dusting", Severity: rules.SeverityMedium, Timestamp: now},
		},
		Severity: "high",
		Score:    60,
	}

	stats := ComputeAccountStats(res)

	if stats.FlagsCount != 3 {
		t.Errorf("expected 3 flags, got %d", stats.FlagsCount)
	}

	if stats.FlagsBySeverity["high"] != 1 {
		t.Errorf("expected 1 high severity, got %d", stats.FlagsBySeverity["high"])
	}

	if stats.FlagsBySeverity["medium"] != 2 {
		t.Errorf("expected 2 medium severity, got %d", stats.FlagsBySeverity["medium"])
	}

	if stats.FlagsByRule["dusting"] != 2 {
		t.Errorf("expected 2 dusting flags, got %d", stats.FlagsByRule["dusting"])
	}

	if stats.FlagsByRule["payment_burst"] != 1 {
		t.Errorf("expected 1 payment_burst flag, got %d", stats.FlagsByRule["payment_burst"])
	}

	if stats.HighestRiskScore != 60 {
		t.Errorf("expected score 60, got %d", stats.HighestRiskScore)
	}
}

func TestComputeAccountStatsTimeRange(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)

	res := &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{
			ScannedOperations: 50,
			TruncatedAt:       false,
			AnalyzedAt:        end,
		},
		Flags: []result.Flag{
			{Rule: "r1", Severity: rules.SeverityLow, Timestamp: start},
			{Rule: "r2", Severity: rules.SeverityLow, Timestamp: end},
		},
		Severity: "low",
		Score:    10,
	}

	stats := ComputeAccountStats(res)

	if stats.TimeRange.DaysSpan != 14 {
		t.Errorf("expected 14 days span, got %d", stats.TimeRange.DaysSpan)
	}

	if stats.TimeRange.From != start {
		t.Errorf("earliest flag time mismatch")
	}

	if stats.TimeRange.To != end {
		t.Errorf("latest flag time mismatch")
	}
}

func TestComputeActivityMetrics(t *testing.T) {
	now := time.Now().Truncate(time.Hour).UTC()

	flags := []result.Flag{
		{Rule: "r1", Severity: rules.SeverityLow, Timestamp: now},
		{Rule: "r2", Severity: rules.SeverityLow, Timestamp: now.Add(30 * time.Minute)},
		{Rule: "r3", Severity: rules.SeverityLow, Timestamp: now.Add(1 * time.Hour)},
		{Rule: "r4", Severity: rules.SeverityLow, Timestamp: now.Add(24 * time.Hour)},
	}

	metrics := computeActivityMetrics(flags)

	if metrics.TotalFlags != 4 {
		t.Errorf("expected 4 total flags, got %d", metrics.TotalFlags)
	}

	if metrics.ActiveHours != 3 {
		t.Errorf("expected 3 active hours, got %d", metrics.ActiveHours)
	}

	if metrics.ActiveDays != 2 {
		t.Errorf("expected 2 active days, got %d", metrics.ActiveDays)
	}

	if metrics.AvgFlagsPerDay < 1.5 || metrics.AvgFlagsPerDay > 2.5 {
		t.Errorf("expected avg ~2 per day, got %f", metrics.AvgFlagsPerDay)
	}

	if metrics.PeakActivityHour == "" {
		t.Errorf("peak activity hour should be computed")
	}
}

func TestComputeActivityMetricsEmpty(t *testing.T) {
	metrics := computeActivityMetrics([]result.Flag{})

	if metrics.TotalFlags != 0 {
		t.Errorf("expected 0 flags")
	}

	if metrics.ActiveHours != 0 || metrics.ActiveDays != 0 {
		t.Errorf("expected 0 active hours and days")
	}
}

func TestAccountStatsAverageScore(t *testing.T) {
	res := &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{
			ScannedOperations: 50,
			TruncatedAt:       false,
			AnalyzedAt:        time.Now(),
		},
		Flags: []result.Flag{
			{Rule: "r1", Severity: rules.SeverityHigh, Timestamp: time.Now()},
			{Rule: "r2", Severity: rules.SeverityHigh, Timestamp: time.Now()},
			{Rule: "r3", Severity: rules.SeverityMedium, Timestamp: time.Now()},
		},
		Severity: "high",
		Score:    60,
	}

	stats := ComputeAccountStats(res)

	expectedAvg := float64(60) / 3.0
	if stats.AverageRiskScore != expectedAvg {
		t.Errorf("expected average score %f, got %f", expectedAvg, stats.AverageRiskScore)
	}
}

func TestAccountStatsSeverityDistribution(t *testing.T) {
	now := time.Now()

	res := &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{
			ScannedOperations: 100,
			TruncatedAt:       false,
			AnalyzedAt:        now,
		},
		Flags: []result.Flag{
			{Rule: "r1", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "r2", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "r3", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "r4", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "r5", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "r6", Severity: rules.SeverityLow, Timestamp: now},
		},
		Severity: "high",
		Score:    75,
	}

	stats := ComputeAccountStats(res)

	if stats.FlagsBySeverity["high"] != 3 {
		t.Errorf("expected 3 high, got %d", stats.FlagsBySeverity["high"])
	}

	if stats.FlagsBySeverity["medium"] != 2 {
		t.Errorf("expected 2 medium, got %d", stats.FlagsBySeverity["medium"])
	}

	if stats.FlagsBySeverity["low"] != 1 {
		t.Errorf("expected 1 low, got %d", stats.FlagsBySeverity["low"])
	}
}

func TestAccountStatsRuleDistribution(t *testing.T) {
	now := time.Now()

	res := &result.AnalysisResult{
		Source: result.Source{
			Account: "GDEMO000000000000000000000000000000000000000000000000000000",
			Network: "testnet",
		},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "dusting", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "large_transfer", Severity: rules.SeverityLow, Timestamp: now},
		},
		Severity: "high",
		Score:    50,
	}

	stats := ComputeAccountStats(res)

	if stats.FlagsByRule["dusting"] != 3 {
		t.Errorf("expected 3 dusting, got %d", stats.FlagsByRule["dusting"])
	}

	if stats.FlagsByRule["payment_burst"] != 1 {
		t.Errorf("expected 1 payment_burst, got %d", stats.FlagsByRule["payment_burst"])
	}

	if stats.FlagsByRule["large_transfer"] != 1 {
		t.Errorf("expected 1 large_transfer, got %d", stats.FlagsByRule["large_transfer"])
	}
}

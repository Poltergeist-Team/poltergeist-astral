package api

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestUpdateBatchSummary(t *testing.T) {
	now := time.Now()

	analysis := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Metadata: result.Metadata{},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
		},
		Severity: "high",
		Score:    75,
	}

	summary := &BatchAnalysisSummary{
		FlagsByRule:     make(map[string]int),
		FlagsBySeverity: make(map[string]int),
	}

	updateBatchSummary(summary, analysis)

	if summary.TotalFlagsFound != 3 {
		t.Errorf("expected 3 total flags, got %d", summary.TotalFlagsFound)
	}

	if summary.AccountsWithFlags != 1 {
		t.Errorf("expected 1 account with flags, got %d", summary.AccountsWithFlags)
	}

	if summary.FlagsByRule["dusting"] != 2 {
		t.Errorf("expected 2 dusting flags, got %d", summary.FlagsByRule["dusting"])
	}

	if summary.HighestRiskScore != 75 {
		t.Errorf("expected highest risk 75, got %d", summary.HighestRiskScore)
	}

	if summary.HighestRiskAccount != "GDEMO000000000000000000000000000000000000000000000000000000" {
		t.Errorf("expected account recorded as highest risk")
	}
}

func TestBatchSummaryMultipleAnalyses(t *testing.T) {
	now := time.Now()

	analysis1 := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000001", Network: "testnet"},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
		},
		Severity: "high",
		Score:    30,
	}

	analysis2 := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000002", Network: "testnet"},
		Flags: []result.Flag{
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
		},
		Severity: "medium",
		Score:    50,
	}

	summary := &BatchAnalysisSummary{
		FlagsByRule:     make(map[string]int),
		FlagsBySeverity: make(map[string]int),
	}

	updateBatchSummary(summary, analysis1)
	updateBatchSummary(summary, analysis2)

	if summary.TotalFlagsFound != 3 {
		t.Errorf("expected 3 total flags, got %d", summary.TotalFlagsFound)
	}

	if summary.AccountsWithFlags != 2 {
		t.Errorf("expected 2 accounts with flags, got %d", summary.AccountsWithFlags)
	}

	if summary.HighestRiskScore != 50 {
		t.Errorf("expected highest risk 50, got %d", summary.HighestRiskScore)
	}

	if summary.HighestRiskAccount != "GDEMO000000000000000000000000000000000000000000000000000002" {
		t.Errorf("expected second account as highest risk")
	}
}

func TestBatchSummaryMostCommonRule(t *testing.T) {
	now := time.Now()

	analysis := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Flags: []result.Flag{
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "dusting", Severity: rules.SeverityHigh, Timestamp: now},
			{Rule: "payment_burst", Severity: rules.SeverityMedium, Timestamp: now},
		},
		Severity: "high",
		Score:    60,
	}

	summary := &BatchAnalysisSummary{
		FlagsByRule:     make(map[string]int),
		FlagsBySeverity: make(map[string]int),
	}

	updateBatchSummary(summary, analysis)

	// Find most common rule (dusting appears 3 times)
	maxCount := 0
	mostCommon := ""
	for rule, count := range summary.FlagsByRule {
		if count > maxCount {
			maxCount = count
			mostCommon = rule
		}
	}

	if mostCommon != "dusting" {
		t.Errorf("expected dusting as most common, got %s", mostCommon)
	}
}

func TestBatchAnalysisResponseStructure(t *testing.T) {
	resp := &BatchAnalysisResponse{
		Total:      10,
		Successful: 8,
		Failed:     2,
		Results:    make([]BatchAnalysisResult, 0),
		Summary: &BatchAnalysisSummary{
			FlagsByRule:     make(map[string]int),
			FlagsBySeverity: make(map[string]int),
		},
	}

	if resp.Total != 10 {
		t.Errorf("expected total 10, got %d", resp.Total)
	}

	if resp.Successful != 8 {
		t.Errorf("expected successful 8, got %d", resp.Successful)
	}

	if resp.Failed != 2 {
		t.Errorf("expected failed 2, got %d", resp.Failed)
	}
}

func TestBatchAnalysisResultSuccess(t *testing.T) {
	analysis := &result.AnalysisResult{
		Source: result.Source{Account: "GDEMO000000000000000000000000000000000000000000000000000000", Network: "testnet"},
		Flags:  []result.Flag{},
		Severity: "low",
		Score:  0,
	}

	result := BatchAnalysisResult{
		Account:  "GDEMO000000000000000000000000000000000000000000000000000000",
		Status:   "success",
		Analysis: analysis,
	}

	if result.Status != "success" {
		t.Errorf("expected status success")
	}

	if result.Analysis == nil {
		t.Errorf("expected analysis to be populated")
	}

	if result.Error != "" {
		t.Errorf("expected no error for success status")
	}
}

func TestBatchAnalysisResultError(t *testing.T) {
	result := BatchAnalysisResult{
		Account: "invalid",
		Status:  "error",
		Error:   "Invalid account format",
	}

	if result.Status != "error" {
		t.Errorf("expected status error")
	}

	if result.Error != "Invalid account format" {
		t.Errorf("expected error message")
	}

	if result.Analysis != nil {
		t.Errorf("expected no analysis for error status")
	}
}

func TestBatchSummaryEmpty(t *testing.T) {
	summary := &BatchAnalysisSummary{
		FlagsByRule:     make(map[string]int),
		FlagsBySeverity: make(map[string]int),
	}

	if summary.TotalFlagsFound != 0 {
		t.Errorf("expected 0 flags for empty summary")
	}

	if summary.AccountsWithFlags != 0 {
		t.Errorf("expected 0 accounts for empty summary")
	}

	if summary.HighestRiskScore != 0 {
		t.Errorf("expected 0 risk for empty summary")
	}
}

func TestBatchSummaryAverageScore(t *testing.T) {
	resp := &BatchAnalysisResponse{
		Total:      3,
		Successful: 3,
		Results: []BatchAnalysisResult{
			{Status: "success", Analysis: &result.AnalysisResult{Score: 30}},
			{Status: "success", Analysis: &result.AnalysisResult{Score: 60}},
			{Status: "success", Analysis: &result.AnalysisResult{Score: 90}},
		},
	}

	totalScore := 0
	for _, result := range resp.Results {
		if result.Status == "success" && result.Analysis != nil {
			totalScore += result.Analysis.Score
		}
	}

	resp.Summary = &BatchAnalysisSummary{
		FlagsByRule:     make(map[string]int),
		FlagsBySeverity: make(map[string]int),
	}

	resp.Summary.AverageRiskScore = float64(totalScore) / float64(resp.Successful)

	expectedAvg := 60.0
	if resp.Summary.AverageRiskScore != expectedAvg {
		t.Errorf("expected average score %f, got %f", expectedAvg, resp.Summary.AverageRiskScore)
	}
}

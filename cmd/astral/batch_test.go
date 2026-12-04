package main

import (
	"encoding/json"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/analyzer"
	"github.com/poltergeist-astral/poltergeist-astral/internal/horizon"
	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func newTestAnalyzer() *analyzer.Analyzer {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	horizonClient := horizon.NewClient(
		"https://horizon-testnet.stellar.org",
		"https://horizon.stellar.org",
		"1.0",
	)
	rulesConfig := rules.DefaultConfig()
	return analyzer.NewAnalyzer(horizonClient, rulesConfig, 10*time.Minute)
}

func TestBatchResultStructure(t *testing.T) {
	br := BatchResult{
		Account:   "GAAAA",
		Network:   "testnet",
		Status:    "success",
		Risk:      45,
		Findings:  2,
		Duration:  123.45,
		Timestamp: time.Now(),
	}

	if br.Account != "GAAAA" {
		t.Errorf("Expected account GAAAA, got %s", br.Account)
	}

	if br.Status != "success" {
		t.Errorf("Expected status success, got %s", br.Status)
	}

	if br.Risk != 45 {
		t.Errorf("Expected risk 45, got %d", br.Risk)
	}
}

func TestBatchAnalysisResultsStructure(t *testing.T) {
	bar := &BatchAnalysisResults{
		Total:   10,
		Success: 8,
		Failed:  2,
		Results: []BatchResult{
			{Account: "GA1", Status: "success"},
			{Account: "GA2", Status: "error"},
		},
		StartTime: time.Now(),
		EndTime:   time.Now().Add(time.Second),
		Duration:  1.5,
	}

	if bar.Total != 10 {
		t.Errorf("Expected total 10, got %d", bar.Total)
	}

	if bar.Success != 8 {
		t.Errorf("Expected success 8, got %d", bar.Success)
	}

	if bar.Failed != 2 {
		t.Errorf("Expected failed 2, got %d", bar.Failed)
	}

	if len(bar.Results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(bar.Results))
	}
}

func TestAnalyzeSingleBatchValidAccount(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	// Using a known testnet account (might fail if network is down)
	result := analyzeSingleBatch(logger, a, "testnet", "GAAAA", 10)

	if result.Account != "GAAAA" {
		t.Errorf("Expected account GAAAA, got %s", result.Account)
	}

	if result.Network != "testnet" {
		t.Errorf("Expected network testnet, got %s", result.Network)
	}

	// Status can be success or error (depends on network)
	if result.Status != "success" && result.Status != "error" {
		t.Errorf("Expected status success or error, got %s", result.Status)
	}
}

func TestAnalyzeSingleBatchInvalidAccount(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	result := analyzeSingleBatch(logger, a, "testnet", "INVALID_ACCOUNT", 10)

	if result.Status != "error" {
		t.Errorf("Expected error status for invalid account, got %s", result.Status)
	}

	if result.Error == "" {
		t.Error("Expected error message for invalid account")
	}
}

func TestAnalyzeSingleBatchSecretKey(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	// Secret keys start with 'S'
	result := analyzeSingleBatch(logger, a, "testnet", "SBBB", 10)

	if result.Status != "error" {
		t.Errorf("Expected error status for secret key, got %s", result.Status)
	}

	if result.Error == "" {
		t.Error("Expected error message for secret key")
	}
}

func TestAnalyzeBatchEmpty(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	results := analyzeBatch(logger, a, "testnet", []string{}, 10)

	if results.Total != 0 {
		t.Errorf("Expected total 0, got %d", results.Total)
	}

	if len(results.Results) != 0 {
		t.Errorf("Expected 0 results, got %d", len(results.Results))
	}
}

func TestAnalyzeBatchMultiple(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	accounts := []string{"GA1", "GA2", "GA3"}
	results := analyzeBatch(logger, a, "testnet", accounts, 10)

	if results.Total != 3 {
		t.Errorf("Expected total 3, got %d", results.Total)
	}

	if len(results.Results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results.Results))
	}

	// All should have error status (invalid accounts)
	for _, r := range results.Results {
		if r.Status != "error" {
			t.Errorf("Expected error status for %s", r.Account)
		}
	}

	if results.Failed != 3 {
		t.Errorf("Expected 3 failures, got %d", results.Failed)
	}
}

func TestBatchResultTimestamp(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	before := time.Now().UTC()
	result := analyzeSingleBatch(logger, a, "testnet", "INVALID", 10)
	after := time.Now().UTC()

	if result.Timestamp.Before(before) || result.Timestamp.After(after.Add(time.Second)) {
		t.Error("Timestamp not in expected range")
	}
}

func TestBatchResultDuration(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	result := analyzeSingleBatch(logger, a, "testnet", "INVALID", 10)

	if result.Duration < 0 {
		t.Errorf("Expected non-negative duration, got %f", result.Duration)
	}
}

func TestBatchAnalysisResultsDuration(t *testing.T) {
	now := time.Now()
	bar := &BatchAnalysisResults{
		StartTime: now,
		EndTime:   now.Add(5 * time.Second),
	}

	expectedDuration := 5.0
	bar.Duration = bar.EndTime.Sub(bar.StartTime).Seconds()

	if bar.Duration != expectedDuration {
		t.Errorf("Expected duration %f, got %f", expectedDuration, bar.Duration)
	}
}

func TestBatchResultErrorMessage(t *testing.T) {
	br := BatchResult{
		Status: "error",
		Error:  "account not found",
	}

	if br.Error == "" {
		t.Error("Expected error message")
	}

	if br.Error != "account not found" {
		t.Errorf("Expected error message 'account not found', got '%s'", br.Error)
	}
}

func TestBatchResultSuccessNoError(t *testing.T) {
	br := BatchResult{
		Status:   "success",
		Risk:     42,
		Findings: 1,
	}

	if br.Error != "" {
		t.Errorf("Expected no error for success status, got '%s'", br.Error)
	}

	if br.Risk != 42 {
		t.Errorf("Expected risk 42, got %d", br.Risk)
	}
}

func TestBatchResultRiskRange(t *testing.T) {
	for risk := 0; risk <= 100; risk += 10 {
		br := BatchResult{Risk: risk, Status: "success"}
		if br.Risk < 0 || br.Risk > 100 {
			t.Errorf("Risk %d out of valid range", br.Risk)
		}
	}
}

func TestBatchResultFindingsCount(t *testing.T) {
	for findings := 0; findings <= 10; findings++ {
		br := BatchResult{Findings: findings}
		if br.Findings != findings {
			t.Errorf("Expected findings %d, got %d", findings, br.Findings)
		}
	}
}

func TestAnalyzeBatchSuccessCount(t *testing.T) {
	bar := &BatchAnalysisResults{
		Total: 5,
		Results: []BatchResult{
			{Status: "success"},
			{Status: "success"},
			{Status: "error"},
			{Status: "success"},
			{Status: "error"},
		},
	}

	successCount := 0
	failedCount := 0
	for _, r := range bar.Results {
		if r.Status == "success" {
			successCount++
		} else {
			failedCount++
		}
	}

	if successCount != 3 {
		t.Errorf("Expected 3 success, got %d", successCount)
	}

	if failedCount != 2 {
		t.Errorf("Expected 2 failed, got %d", failedCount)
	}
}

func TestAnalyzeSingleBatchContext(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	a := newTestAnalyzer()

	// Invalid account should return error quickly
	result := analyzeSingleBatch(logger, a, "testnet", "INVALID", 10)

	if result.Status != "error" {
		t.Errorf("Expected error, got %s", result.Status)
	}

	// Duration should be small for invalid account
	if result.Duration > 1000 {
		t.Errorf("Expected quick failure, got %f ms", result.Duration)
	}
}

func TestBatchAnalysisResultsJSON(t *testing.T) {
	bar := &BatchAnalysisResults{
		Total:   2,
		Success: 1,
		Failed:  1,
		Results: []BatchResult{
			{Account: "GA1", Status: "success", Risk: 25},
			{Account: "GA2", Status: "error", Error: "not found"},
		},
	}

	// Should be serializable to JSON
	_, err := marshalBatch(bar)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}
}

// Helper to marshal BatchAnalysisResults
func marshalBatch(bar *BatchAnalysisResults) ([]byte, error) {
	return json.Marshal(bar)
}

package result

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// TestCalculateScoreEmpty tests scoring with no findings
func TestCalculateScoreEmpty(t *testing.T) {
	scorer := NewRiskScorer()
	var findings []rules.Match

	score := scorer.CalculateScore(findings)

	if score != 0 {
		t.Errorf("empty findings should score 0, got %d", score)
	}
}

// TestCalculateScoreSingleFinding tests scoring with one finding
func TestCalculateScoreSingleFinding(t *testing.T) {
	scorer := NewRiskScorer()
	findings := []rules.Match{
		{
			Rule:     "dusting",
			Severity: "high",
		},
	}

	score := scorer.CalculateScore(findings)

	if score != 30 {
		t.Errorf("1 high finding should score 30, got %d", score)
	}
}

// TestCalculateScoreMultipleFindings tests scoring with multiple findings
func TestCalculateScoreMultipleFindings(t *testing.T) {
	scorer := NewRiskScorer()
	findings := []rules.Match{
		{Rule: "dusting", Severity: "high"},         // 30
		{Rule: "payment_burst", Severity: "medium"}, // 15
		{Rule: "round_trip", Severity: "low"},       // 5
	}

	score := scorer.CalculateScore(findings)

	expected := 50 // 30 + 15 + 5
	if score != expected {
		t.Errorf("expected %d, got %d", expected, score)
	}
}

// TestCalculateScoreCap tests that score is capped at 100
func TestCalculateScoreCap(t *testing.T) {
	scorer := NewRiskScorer()
	findings := make([]rules.Match, 10)
	for i := 0; i < 10; i++ {
		findings[i] = rules.Match{Rule: "test", Severity: "high"} // 30 each = 300 total
	}

	score := scorer.CalculateScore(findings)

	if score > 100 {
		t.Errorf("score should be capped at 100, got %d", score)
	}
}

// TestGetAssessment tests assessment label generation
func TestGetAssessment(t *testing.T) {
	tests := []struct {
		score    int
		expected string
	}{
		{0, "MINIMAL"},
		{5, "LOW"},
		{20, "LOW"},
		{40, "MEDIUM"},
		{60, "MEDIUM"},
		{70, "HIGH"},
		{100, "HIGH"},
	}

	for _, tt := range tests {
		got := GetAssessment(tt.score)
		if got != tt.expected {
			t.Errorf("score %d: expected %s, got %s", tt.score, tt.expected, got)
		}
	}
}

// TestGetAssessmentNarrative tests narrative generation
func TestGetAssessmentNarrative(t *testing.T) {
	narrative := GetAssessmentNarrative(75, 5)
	if narrative == "" {
		t.Error("narrative should not be empty")
	}

	if !contains(narrative, "HIGH") {
		t.Error("high risk narrative should mention HIGH")
	}
}

// TestGetAssessmentNarrativeZeroFindings tests narrative for no findings
func TestGetAssessmentNarrativeZeroFindings(t *testing.T) {
	narrative := GetAssessmentNarrative(0, 0)
	if !contains(narrative, "normal") {
		t.Error("no findings narrative should mention 'normal'")
	}
}

// TestSetRuleWeight tests custom rule weights
func TestSetRuleWeight(t *testing.T) {
	scorer := NewRiskScorer()
	scorer.SetRuleWeight("custom_rule", 50)

	findings := []rules.Match{
		{Rule: "custom_rule", Severity: "low"}, // Should use custom weight (50), not low weight (5)
	}

	score := scorer.CalculateScore(findings)

	if score != 50 {
		t.Errorf("custom rule weight should be 50, got %d", score)
	}
}

// TestBreakdownByRule tests rule-based breakdown
func TestBreakdownByRule(t *testing.T) {
	findings := []rules.Match{
		{Rule: "dusting", Severity: "high"},         // 30
		{Rule: "dusting", Severity: "high"},         // 30
		{Rule: "payment_burst", Severity: "medium"}, // 15
	}

	breakdown := BreakdownByRule(findings)

	if breakdown["dusting"] != 60 {
		t.Errorf("dusting: expected 60, got %d", breakdown["dusting"])
	}

	if breakdown["payment_burst"] != 15 {
		t.Errorf("payment_burst: expected 15, got %d", breakdown["payment_burst"])
	}
}

// TestBreakdownBySeverity tests severity-based breakdown
func TestBreakdownBySeverity(t *testing.T) {
	findings := []rules.Match{
		{Rule: "dusting", Severity: "high"},        // 30
		{Rule: "account_fanout", Severity: "high"}, // 30
		{Rule: "round_trip", Severity: "low"},      // 5
	}

	breakdown := BreakdownBySeverity(findings)

	if breakdown["high"] != 60 {
		t.Errorf("high: expected 60, got %d", breakdown["high"])
	}

	if breakdown["low"] != 5 {
		t.Errorf("low: expected 5, got %d", breakdown["low"])
	}
}

// TestDefaultWeights tests default weight values
func TestDefaultWeights(t *testing.T) {
	scorer := NewRiskScorer()

	if scorer.HighWeight != 30 {
		t.Errorf("HighWeight default should be 30, got %d", scorer.HighWeight)
	}

	if scorer.MediumWeight != 15 {
		t.Errorf("MediumWeight default should be 15, got %d", scorer.MediumWeight)
	}

	if scorer.LowWeight != 5 {
		t.Errorf("LowWeight default should be 5, got %d", scorer.LowWeight)
	}
}

// TestUnknownSeverity tests handling of unknown severity
func TestUnknownSeverity(t *testing.T) {
	scorer := NewRiskScorer()
	findings := []rules.Match{
		{Rule: "test", Severity: "unknown"},
	}

	score := scorer.CalculateScore(findings)

	if score != 0 {
		t.Errorf("unknown severity should score 0, got %d", score)
	}
}

// BenchmarkCalculateScore benchmarks scoring
func BenchmarkCalculateScore(b *testing.B) {
	scorer := NewRiskScorer()
	findings := []rules.Match{
		{Rule: "dusting", Severity: "high"},
		{Rule: "payment_burst", Severity: "medium"},
		{Rule: "round_trip", Severity: "low"},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		scorer.CalculateScore(findings)
	}
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Helper to create test findings
func createTestFinding(rule, severity string) rules.Match {
	now := time.Now().UTC()
	return rules.Match{
		Rule:      rule,
		Severity:  rules.Severity(severity),
		Accounts:  []string{"GABC1234567890"},
		Start:     now,
		End:       now,
		Events:    []normalize.Event{},
		Reason:    "test",
		Observed:  1,
		Threshold: 10,
	}
}

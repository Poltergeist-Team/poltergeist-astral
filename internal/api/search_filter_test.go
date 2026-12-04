package api

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/result"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestParseSearchFilterEmpty(t *testing.T) {
	q := url.Values{}
	f, err := ParseSearchFilter(q)
	if err != nil {
		t.Fatalf("ParseSearchFilter failed: %v", err)
	}
	
	if f.RuleID != "" {
		t.Errorf("expected empty RuleID, got %q", f.RuleID)
	}
	if f.Severity != "" {
		t.Errorf("expected empty Severity, got %q", f.Severity)
	}
	if f.MinScore != 0 {
		t.Errorf("expected MinScore=0, got %d", f.MinScore)
	}
	if f.MaxScore != 100 {
		t.Errorf("expected MaxScore=100, got %d", f.MaxScore)
	}
}

func TestParseSearchFilterRuleID(t *testing.T) {
	tests := []struct {
		name    string
		ruleID  string
		wantErr bool
	}{
		{"valid: payment_burst", "payment_burst", false},
		{"valid: dusting", "dusting", false},
		{"valid: account_fanout", "account_fanout", false},
		{"valid: round_trip", "round_trip", false},
		{"valid: large_transfer", "large_transfer", false},
		{"invalid: unknown", "unknown", true},
		{"invalid: empty", "", false}, // Empty is allowed, just means no filter
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}
			if tt.ruleID != "" {
				q.Set("rule_id", tt.ruleID)
			}
			
			f, err := ParseSearchFilter(q)
			
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if f.RuleID != tt.ruleID {
					t.Errorf("expected RuleID=%q, got %q", tt.ruleID, f.RuleID)
				}
			}
		})
	}
}

func TestParseSearchFilterSeverity(t *testing.T) {
	tests := []struct {
		name     string
		severity string
		wantErr  bool
	}{
		{"valid: low", "low", false},
		{"valid: medium", "medium", false},
		{"valid: high", "high", false},
		{"invalid: critical", "critical", true},
		{"invalid: empty", "", false}, // Empty allowed
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}
			if tt.severity != "" {
				q.Set("severity", tt.severity)
			}
			
			f, err := ParseSearchFilter(q)
			
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if f.Severity != tt.severity {
					t.Errorf("expected Severity=%q, got %q", tt.severity, f.Severity)
				}
			}
		})
	}
}

func TestParseSearchFilterScoreRange(t *testing.T) {
	tests := []struct {
		name    string
		minSc   string
		maxSc   string
		wantErr string
	}{
		{"valid: 0-100", "0", "100", ""},
		{"valid: 50-75", "50", "75", ""},
		{"invalid: min > max", "80", "20", "min_score 80 cannot be greater than max_score 20"},
		{"invalid: min out of range", "-1", "100", "min_score must be 0-100, got -1"},
		{"invalid: max out of range", "0", "101", "max_score must be 0-100, got 101"},
		{"invalid: min not int", "abc", "100", "min_score must be 0-100, got abc"},
		{"invalid: max not int", "0", "xyz", "max_score must be 0-100, got xyz"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}
			if tt.minSc != "" {
				q.Set("min_score", tt.minSc)
			}
			if tt.maxSc != "" {
				q.Set("max_score", tt.maxSc)
			}
			
			f, err := ParseSearchFilter(q)
			
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if tt.minSc != "" {
					minSc := 0
					for i, c := range tt.minSc {
						if c >= '0' && c <= '9' {
							minSc = minSc*10 + int(c-'0')
						}
					}
					if f.MinScore != minSc {
						t.Errorf("expected MinScore=%d", minSc)
					}
				}
			}
		})
	}
}

func TestParseSearchFilterOpsRange(t *testing.T) {
	tests := []struct {
		name    string
		minOps  string
		maxOps  string
		wantErr string
	}{
		{"valid: 0-999999", "0", "999999", ""},
		{"valid: 10-100", "10", "100", ""},
		{"invalid: min > max", "200", "50", "min_ops 200 cannot be greater than max_ops 50"},
		{"invalid: min negative", "-5", "100", "min_ops must be non-negative, got -5"},
		{"invalid: max negative", "0", "-10", "max_ops must be non-negative, got -10"},
		{"invalid: min not int", "ten", "100", "min_ops must be non-negative, got ten"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := url.Values{}
			if tt.minOps != "" {
				q.Set("min_ops", tt.minOps)
			}
			if tt.maxOps != "" {
				q.Set("max_ops", tt.maxOps)
			}
			
			f, err := ParseSearchFilter(q)
			
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestApplyFilterByRuleID(t *testing.T) {
	res := createTestResult([]result.Flag{
		{Rule: "payment_burst", Severity: rules.SeverityHigh},
		{Rule: "dusting", Severity: rules.SeverityMedium},
		{Rule: "payment_burst", Severity: rules.SeverityLow},
	})
	
	f := &SearchFilter{
		RuleID:   "payment_burst",
		MinScore: 0,
		MaxScore: 100,
		MinOps:   0,
		MaxOps:   999999,
	}
	
	filtered := f.Apply(res)
	
	if len(filtered.Flags) != 2 {
		t.Errorf("expected 2 flags, got %d", len(filtered.Flags))
	}
	
	for _, flag := range filtered.Flags {
		if flag.Rule != "payment_burst" {
			t.Errorf("expected rule=payment_burst, got %s", flag.Rule)
		}
	}
}

func TestApplyFilterBySeverity(t *testing.T) {
	res := createTestResult([]result.Flag{
		{Rule: "payment_burst", Severity: rules.SeverityHigh},
		{Rule: "dusting", Severity: rules.SeverityMedium},
		{Rule: "account_fanout", Severity: rules.SeverityHigh},
		{Rule: "round_trip", Severity: rules.SeverityLow},
	})
	
	f := &SearchFilter{
		Severity: "high",
		MinScore: 0,
		MaxScore: 100,
		MinOps:   0,
		MaxOps:   999999,
	}
	
	filtered := f.Apply(res)
	
	if len(filtered.Flags) != 2 {
		t.Errorf("expected 2 flags, got %d", len(filtered.Flags))
	}
	
	for _, flag := range filtered.Flags {
		if flag.Severity != rules.SeverityHigh {
			t.Errorf("expected severity=high, got %v", flag.Severity)
		}
	}
}

func TestApplyFilterCombined(t *testing.T) {
	res := createTestResult([]result.Flag{
		{Rule: "payment_burst", Severity: rules.SeverityHigh},
		{Rule: "dusting", Severity: rules.SeverityMedium},
		{Rule: "payment_burst", Severity: rules.SeverityMedium},
		{Rule: "account_fanout", Severity: rules.SeverityHigh},
	})
	
	f := &SearchFilter{
		RuleID:   "payment_burst",
		Severity: "high",
		MinScore: 0,
		MaxScore: 100,
		MinOps:   0,
		MaxOps:   999999,
	}
	
	filtered := f.Apply(res)
	
	if len(filtered.Flags) != 1 {
		t.Errorf("expected 1 flag, got %d", len(filtered.Flags))
	}
	
	if filtered.Flags[0].Rule != "payment_burst" || filtered.Flags[0].Severity != rules.SeverityHigh {
		t.Errorf("expected payment_burst with severity=high, got %s/%v", filtered.Flags[0].Rule, filtered.Flags[0].Severity)
	}
}

func TestApplyFilterNoMatches(t *testing.T) {
	res := createTestResult([]result.Flag{
		{Rule: "dusting", Severity: rules.SeverityMedium},
	})
	
	f := &SearchFilter{
		RuleID:   "payment_burst",
		MinScore: 0,
		MaxScore: 100,
		MinOps:   0,
		MaxOps:   999999,
	}
	
	filtered := f.Apply(res)
	
	if len(filtered.Flags) != 0 {
		t.Errorf("expected 0 flags, got %d", len(filtered.Flags))
	}
}

func TestCalculateOverallSeverity(t *testing.T) {
	tests := []struct {
		name     string
		flags    []result.Flag
		expected string
	}{
		{
			"empty flags",
			[]result.Flag{},
			"low",
		},
		{
			"single high",
			[]result.Flag{{Severity: rules.SeverityHigh}},
			"high",
		},
		{
			"mixed: high, medium, low",
			[]result.Flag{
				{Severity: rules.SeverityLow},
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityMedium},
			},
			"high",
		},
		{
			"only low",
			[]result.Flag{
				{Severity: rules.SeverityLow},
				{Severity: rules.SeverityLow},
			},
			"low",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := calculateOverallSeverity(tt.flags)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestCalculateFilteredScore(t *testing.T) {
	tests := []struct {
		name     string
		flags    []result.Flag
		expected int
	}{
		{"no flags", []result.Flag{}, 0},
		{"one high", []result.Flag{{Severity: rules.SeverityHigh}}, 30},
		{"one medium", []result.Flag{{Severity: rules.SeverityMedium}}, 15},
		{"one low", []result.Flag{{Severity: rules.SeverityLow}}, 5},
		{
			"high + medium",
			[]result.Flag{
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityMedium},
			},
			45,
		},
		{
			"high + high + medium + low",
			[]result.Flag{
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityMedium},
				{Severity: rules.SeverityLow},
			},
			80,
		},
		{
			"many high (capped at 100)",
			[]result.Flag{
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityHigh},
				{Severity: rules.SeverityHigh},
			},
			100, // 30*4=120, capped at 100
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := calculateFilteredScore(tt.flags)
			if score != tt.expected {
				t.Errorf("expected score=%d, got %d", tt.expected, score)
			}
		})
	}
}

func TestValidateRuleID(t *testing.T) {
	tests := []struct {
		name    string
		ruleID  string
		wantErr bool
	}{
		{"payment_burst", "payment_burst", false},
		{"dusting", "dusting", false},
		{"account_fanout", "account_fanout", false},
		{"round_trip", "round_trip", false},
		{"large_transfer", "large_transfer", false},
		{"invalid", "invalid", true},
		{"empty", "", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRuleID(tt.ruleID)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

func TestValidateSeverity(t *testing.T) {
	tests := []struct {
		name     string
		severity string
		wantErr  bool
	}{
		{"low", "low", false},
		{"medium", "medium", false},
		{"high", "high", false},
		{"critical", "critical", true},
		{"empty", "", true},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSeverity(tt.severity)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

// Helper function to create a test result with flags
func createTestResult(flags []result.Flag) *result.AnalysisResult {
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

package rules

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
)

func TestSetPriorityValid(t *testing.T) {
	pc := NewPriorityConfig()

	for _, priority := range []int{1, 5, 10} {
		err := pc.SetPriority("test_rule", priority, true)
		if err != nil {
			t.Errorf("SetPriority(%d) failed: %v", priority, err)
		}
		prio := pc.GetPriority("test_rule")
		if prio.Priority != priority {
			t.Errorf("Expected priority %d, got %d", priority, prio.Priority)
		}
	}
}

func TestSetPriorityInvalid(t *testing.T) {
	pc := NewPriorityConfig()

	for _, priority := range []int{0, 11, -1, 100} {
		err := pc.SetPriority("test_rule", priority, true)
		if err == nil {
			t.Errorf("SetPriority(%d) should have failed", priority)
		}
	}
}

func TestGetPriorityDefault(t *testing.T) {
	pc := NewPriorityConfig()

	// Should return default for dusting
	prio := pc.GetPriority("dusting")
	if prio.Priority != 10 {
		t.Errorf("Expected default priority 10 for dusting, got %d", prio.Priority)
	}

	// Should return medium (5) for unknown rule
	prio = pc.GetPriority("unknown_rule")
	if prio.Priority != 5 {
		t.Errorf("Expected default priority 5 for unknown rule, got %d", prio.Priority)
	}
}

func TestIsEnabled(t *testing.T) {
	pc := NewPriorityConfig()

	// All rules enabled by default
	if !pc.IsEnabled("dusting") {
		t.Error("dusting should be enabled by default")
	}

	// Set a rule as disabled
	if err := pc.SetPriority("dusting", 10, false); err != nil {
		t.Fatalf("SetPriority failed: %v", err)
	}
	if pc.IsEnabled("dusting") {
		t.Error("dusting should be disabled after SetPriority")
	}
}

func TestGetAll(t *testing.T) {
	pc := NewPriorityConfig()

	// Set custom priority
	if err := pc.SetPriority("custom_rule", 5, true); err != nil {
		t.Fatalf("SetPriority failed: %v", err)
	}

	all := pc.GetAll()

	// Should include custom rule and defaults
	if len(all) < 5 {
		t.Errorf("Expected at least 5 priorities, got %d", len(all))
	}

	// Find custom rule
	found := false
	for _, p := range all {
		if p.RuleID == "custom_rule" {
			found = true
			if p.Priority != 5 {
				t.Errorf("Expected priority 5 for custom_rule, got %d", p.Priority)
			}
		}
	}
	if !found {
		t.Error("custom_rule not found in GetAll()")
	}
}

func TestSortByPriority(t *testing.T) {
	pc := NewPriorityConfig()

	// Create matches with different rules and severities
	now := time.Now()
	matches := []Match{
		{
			Rule:     "round_trip", // priority 4
			Severity: SeverityLow,
			Start:    now,
		},
		{
			Rule:     "dusting", // priority 10
			Severity: SeverityHigh,
			Start:    now.Add(time.Minute),
		},
		{
			Rule:     "payment_burst", // priority 7
			Severity: SeverityMedium,
			Start:    now.Add(2 * time.Minute),
		},
	}

	pc.SortByPriority(matches)

	// Should be sorted: dusting (10), payment_burst (7), round_trip (4)
	expectedOrder := []string{"dusting", "payment_burst", "round_trip"}
	for i, expected := range expectedOrder {
		if matches[i].Rule != expected {
			t.Errorf("Position %d: expected %s, got %s", i, expected, matches[i].Rule)
		}
	}
}

func TestSortByPrioritySamePriorityDifferentSeverity(t *testing.T) {
	pc := NewPriorityConfig()

	// Set same priority for two rules
	if err := pc.SetPriority("rule_a", 5, true); err != nil {
		t.Fatalf("SetPriority rule_a failed: %v", err)
	}
	if err := pc.SetPriority("rule_b", 5, true); err != nil {
		t.Fatalf("SetPriority rule_b failed: %v", err)
	}

	now := time.Now()
	matches := []Match{
		{Rule: "rule_a", Severity: SeverityLow, Start: now},
		{Rule: "rule_b", Severity: SeverityHigh, Start: now},
	}

	pc.SortByPriority(matches)

	// rule_b (high severity) should come first
	if matches[0].Severity != SeverityHigh {
		t.Errorf("Expected SeverityHigh first, got %v", matches[0].Severity)
	}
	if matches[1].Severity != SeverityLow {
		t.Errorf("Expected SeverityLow second, got %v", matches[1].Severity)
	}
}

func TestSortByPrioritySamePrioritySameSeverityDifferentTime(t *testing.T) {
	pc := NewPriorityConfig()

	if err := pc.SetPriority("rule_a", 5, true); err != nil {
		t.Fatalf("SetPriority rule_a failed: %v", err)
	}
	if err := pc.SetPriority("rule_b", 5, true); err != nil {
		t.Fatalf("SetPriority rule_b failed: %v", err)
	}

	now := time.Now()
	later := now.Add(time.Hour)

	matches := []Match{
		{Rule: "rule_a", Severity: SeverityMedium, Start: later},
		{Rule: "rule_b", Severity: SeverityMedium, Start: now},
	}

	pc.SortByPriority(matches)

	// Earlier time should come first
	if matches[0].Start != now {
		t.Errorf("Expected earlier match first")
	}
	if matches[1].Start != later {
		t.Errorf("Expected later match second")
	}
}

func TestFilterByPriority(t *testing.T) {
	pc := NewPriorityConfig()

	// Disable dusting and round_trip
	if err := pc.SetPriority("dusting", 10, false); err != nil {
		t.Fatalf("SetPriority dusting failed: %v", err)
	}
	if err := pc.SetPriority("round_trip", 4, false); err != nil {
		t.Fatalf("SetPriority round_trip failed: %v", err)
	}

	now := time.Now()
	matches := []Match{
		{Rule: "dusting", Severity: SeverityHigh, Start: now},
		{Rule: "payment_burst", Severity: SeverityMedium, Start: now},
		{Rule: "round_trip", Severity: SeverityLow, Start: now},
		{Rule: "account_fanout", Severity: SeverityHigh, Start: now},
	}

	filtered := pc.FilterByPriority(matches)

	// Should only have payment_burst and account_fanout
	if len(filtered) != 2 {
		t.Errorf("Expected 2 filtered matches, got %d", len(filtered))
	}

	expectedRules := map[string]bool{
		"payment_burst":  true,
		"account_fanout": true,
	}

	for _, m := range filtered {
		if !expectedRules[m.Rule] {
			t.Errorf("Unexpected rule in filtered results: %s", m.Rule)
		}
	}
}

func TestPriorityConfigEmpty(t *testing.T) {
	pc := NewPriorityConfig()

	// Should have defaults
	all := pc.GetAll()
	if len(all) == 0 {
		t.Error("GetAll() should return default priorities")
	}

	// Should be able to query any rule
	prio := pc.GetPriority("unknown_rule")
	if prio.Priority != 5 {
		t.Errorf("Unknown rule should default to priority 5, got %d", prio.Priority)
	}
}

func TestPriorityConfigPersistence(t *testing.T) {
	pc := NewPriorityConfig()

	if err := pc.SetPriority("test_rule", 8, true); err != nil {
		t.Fatalf("SetPriority failed: %v", err)
	}
	if err := pc.SetPriority("test_rule", 3, false); err != nil {
		t.Fatalf("SetPriority update failed: %v", err)
	}

	prio := pc.GetPriority("test_rule")
	if prio.Priority != 3 {
		t.Errorf("Expected priority 3 after update, got %d", prio.Priority)
	}
	if prio.Enabled {
		t.Error("Expected test_rule to be disabled")
	}
}

func TestSortByPriorityWithRealMatches(t *testing.T) {
	pc := NewPriorityConfig()

	// Create a more realistic set of matches
	now := time.Now()
	events := []normalize.Event{
		{Src: "account_a", Dst: "account_b", Action: "payment", Amount: "100", Time: now},
	}

	matches := []Match{
		{Rule: "large_transfer", Severity: SeverityMedium, Accounts: []string{"account_a"}, Start: now, Events: events},
		{Rule: "dusting", Severity: SeverityHigh, Accounts: []string{"account_c"}, Start: now.Add(-time.Hour), Events: events},
		{Rule: "payment_burst", Severity: SeverityMedium, Accounts: []string{"account_d"}, Start: now.Add(-30 * time.Minute), Events: events},
	}

	pc.SortByPriority(matches)

	// dusting (highest priority) should be first
	if matches[0].Rule != "dusting" {
		t.Errorf("Expected dusting first, got %s", matches[0].Rule)
	}
}

package rules

import (
	"fmt"
	"sort"
)

// Priority defines rule execution and reporting priority
type Priority struct {
	RuleID   string `json:"rule_id"`
	Priority int    `json:"priority"` // Higher = more important; 1-10
	Enabled  bool   `json:"enabled"`
}

// PriorityConfig manages per-rule priorities
type PriorityConfig struct {
	priorities map[string]Priority
	defaults   map[string]int // Default priority per rule
}

// NewPriorityConfig creates a new priority config with sensible defaults
func NewPriorityConfig() *PriorityConfig {
	return &PriorityConfig{
		priorities: make(map[string]Priority),
		defaults: map[string]int{
			"dusting":          10, // Highest - indicates active attacks
			"account_fanout":   9,  // High - mass account creation
			"payment_burst":    7,  // Medium-high
			"large_transfer":   6,  // Medium
			"round_trip":       4,  // Low - bidirectional is suspicious but weak
		},
	}
}

// SetPriority sets priority for a rule
func (p *PriorityConfig) SetPriority(ruleID string, priority int, enabled bool) error {
	if priority < 1 || priority > 10 {
		return fmt.Errorf("priority must be 1-10, got %d", priority)
	}
	p.priorities[ruleID] = Priority{
		RuleID:   ruleID,
		Priority: priority,
		Enabled:  enabled,
	}
	return nil
}

// GetPriority returns priority for a rule, using defaults if not set
func (p *PriorityConfig) GetPriority(ruleID string) Priority {
	if prio, ok := p.priorities[ruleID]; ok {
		return prio
	}

	// Use default or medium priority
	defaultPrio := 5
	if d, ok := p.defaults[ruleID]; ok {
		defaultPrio = d
	}

	return Priority{
		RuleID:   ruleID,
		Priority: defaultPrio,
		Enabled:  true,
	}
}

// IsEnabled returns whether a rule is enabled
func (p *PriorityConfig) IsEnabled(ruleID string) bool {
	return p.GetPriority(ruleID).Enabled
}

// GetAll returns all configured priorities
func (p *PriorityConfig) GetAll() []Priority {
	var result []Priority
	for _, prio := range p.priorities {
		result = append(result, prio)
	}
	// Add defaults for unconfigured rules
	for ruleID, defaultPrio := range p.defaults {
		if _, exists := p.priorities[ruleID]; !exists {
			result = append(result, Priority{
				RuleID:   ruleID,
				Priority: defaultPrio,
				Enabled:  true,
			})
		}
	}
	return result
}

// SortByPriority sorts matches by priority (highest first), then by severity, then by time
func (p *PriorityConfig) SortByPriority(matches []Match) {
	sort.Slice(matches, func(i, j int) bool {
		priI := p.GetPriority(matches[i].Rule)
		priJ := p.GetPriority(matches[j].Rule)

		// Higher priority first
		if priI.Priority != priJ.Priority {
			return priI.Priority > priJ.Priority
		}

		// Then by severity (high > medium > low)
		severityOrder := map[Severity]int{SeverityHigh: 0, SeverityMedium: 1, SeverityLow: 2}
		if severityOrder[matches[i].Severity] != severityOrder[matches[j].Severity] {
			return severityOrder[matches[i].Severity] < severityOrder[matches[j].Severity]
		}

		// Then by start time
		return matches[i].Start.Before(matches[j].Start)
	})
}

// FilterByPriority removes disabled rules from matches
func (p *PriorityConfig) FilterByPriority(matches []Match) []Match {
	var result []Match
	for _, match := range matches {
		if p.IsEnabled(match.Rule) {
			result = append(result, match)
		}
	}
	return result
}

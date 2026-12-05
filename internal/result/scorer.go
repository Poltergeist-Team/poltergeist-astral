package result

import "github.com/poltergeist-astral/poltergeist-astral/internal/rules"

// RiskScore calculates a 0-100 risk score based on findings
type RiskScorer struct {
	// Weights for each severity level
	HighWeight   int // High severity finding weight
	MediumWeight int // Medium severity finding weight
	LowWeight    int // Low severity finding weight

	// Optional: weights per rule type for more sophisticated scoring
	RuleWeights map[string]int
}

// NewRiskScorer creates a risk scorer with default weights
func NewRiskScorer() *RiskScorer {
	return &RiskScorer{
		HighWeight:   30,   // High severity: 30 points each
		MediumWeight: 15,   // Medium severity: 15 points each
		LowWeight:    5,    // Low severity: 5 points each
		RuleWeights:  make(map[string]int),
	}
}

// SetRuleWeight sets a custom weight for a specific rule
func (rs *RiskScorer) SetRuleWeight(ruleName string, weight int) {
	rs.RuleWeights[ruleName] = weight
}

// CalculateScore calculates the risk score (0-100) for a list of findings
func (rs *RiskScorer) CalculateScore(findings []rules.Match) int {
	if len(findings) == 0 {
		return 0
	}

	totalScore := 0

	for _, finding := range findings {
		score := rs.getWeight(finding)
		totalScore += score
	}

	// Cap at 100
	if totalScore > 100 {
		totalScore = 100
	}

	return totalScore
}

// GetAssessment returns a risk assessment label based on score
func GetAssessment(score int) string {
	switch {
	case score >= 70:
		return "HIGH"
	case score >= 40:
		return "MEDIUM"
	case score >= 5:
		return "LOW"
	default:
		return "MINIMAL"
	}
}

// GetAssessmentNarrative returns a human-readable risk description
func GetAssessmentNarrative(score int, findingsCount int) string {
	if findingsCount == 0 {
		return "Account appears normal with minimal unusual activity."
	}

	assessment := GetAssessment(score)

	switch assessment {
	case "HIGH":
		return "HIGH RISK: Multiple suspicious patterns detected. Account exhibits significant anomalies consistent with potentially malicious activity."
	case "MEDIUM":
		return "MEDIUM RISK: Some unusual patterns detected. Account shows some markers consistent with suspicious behavior, but not definitively malicious."
	case "LOW":
		return "LOW RISK: Minor anomalies detected. Account shows some unusual patterns but nothing strongly indicating malicious intent."
	default:
		return "Account appears normal with minimal unusual activity."
	}
}

// getWeight returns the point weight for a finding
func (rs *RiskScorer) getWeight(finding rules.Match) int {
	// Check for custom rule weight first
	if weight, exists := rs.RuleWeights[finding.Rule]; exists {
		return weight
	}

	// Fall back to severity-based weight
	switch string(finding.Severity) {
	case "high":
		return rs.HighWeight
	case "medium":
		return rs.MediumWeight
	case "low":
		return rs.LowWeight
	default:
		return 0
	}
}

// BreakdownByRule returns score contribution by rule
func BreakdownByRule(findings []rules.Match) map[string]int {
	breakdown := make(map[string]int)
	scorer := NewRiskScorer()

	for _, finding := range findings {
		breakdown[finding.Rule] += scorer.getWeight(finding)
	}

	return breakdown
}

// BreakdownBySeverity returns score contribution by severity
func BreakdownBySeverity(findings []rules.Match) map[string]int {
	breakdown := make(map[string]int)
	scorer := NewRiskScorer()

	for _, finding := range findings {
		breakdown[string(finding.Severity)] += scorer.getWeight(finding)
	}

	return breakdown
}

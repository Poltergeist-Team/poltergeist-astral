package result

import (
	"time"
)

// AnalysisResult is the top-level result structure
type AnalysisResult struct {
	Scenario      string        `json:"scenario"`
	GeneratedAt   string        `json:"generatedAt"`
	Source        Source        `json:"source"`
	Summary       Summary       `json:"summary"`
	Findings      []Finding     `json:"findings"`
	Graph         Graph         `json:"graph"`
	Timeline      []TimelineEntry `json:"timeline"`
	Activity      []ActivityBucket `json:"activity"`
}

// Source describes the account analyzed
type Source struct {
	Kind                string `json:"kind"`
	Network             string `json:"network"`
	Account             string `json:"account"`
	ScannedOperations   int    `json:"scannedOperations"`
	Truncated           bool   `json:"truncated"`
}

// Summary of the analysis
type Summary struct {
	TotalEvents   int       `json:"totalEvents"`
	FlaggedEvents int       `json:"flaggedEvents"`
	UniqueIPs     int       `json:"uniqueIps"`
	Severity      SeverityCounts `json:"severity"`
	StartTime     string    `json:"startTime"`
	EndTime       string    `json:"endTime"`
}

// SeverityCounts holds counts per severity level
type SeverityCounts struct {
	High   int `json:"high"`
	Medium int `json:"medium"`
	Low    int `json:"low"`
}

// Finding represents a detected suspicious activity
type Finding struct {
	ID            string        `json:"id"`
	Rule          string        `json:"rule"`
	Severity      string        `json:"severity"`
	IPs           []string      `json:"ips"`
	Observed      float64       `json:"observed"`
	Threshold     float64       `json:"threshold"`
	TimeRange     [2]string     `json:"timeRange"`
	Reason        string        `json:"reason"`
	Narrative     string        `json:"narrative"`
	Evidence      []Evidence    `json:"evidence"`
	EvidenceTotal int           `json:"evidenceTotal"`
}

// Evidence is an event in a finding
type Evidence struct {
	Time      string `json:"time"`
	Src       string `json:"src"`
	Dst       string `json:"dst"`
	Status    string `json:"status"`
	Action    string `json:"action"`
	Asset     string `json:"asset"`
	Amount    string `json:"amount"`
	TxHash    string `json:"txHash"`
}

// Graph represents the network graph
type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// Node represents an account in the graph
type Node struct {
	ID        string `json:"id"`
	Flagged   bool   `json:"flagged"`
	FirstSeen string `json:"firstSeen"`
}

// Edge represents a connection between accounts
type Edge struct {
	ID        string `json:"id"`
	Source    string `json:"source"`
	Target    string `json:"target"`
	Count     int    `json:"count"`
	Flagged   bool   `json:"flagged"`
	FirstSeen string `json:"firstSeen"`
}

// TimelineEntry marks an important event
type TimelineEntry struct {
	T        string `json:"t"`
	IP       string `json:"ip"`
	FindingID string `json:"findingId"`
}

// ActivityBucket represents activity in a time period
type ActivityBucket struct {
	T       string `json:"t"`
	Normal  int    `json:"normal"`
	Flagged int    `json:"flagged"`
}

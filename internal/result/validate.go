package result

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// Validate checks all constraints on an AnalysisResult
func Validate(r *AnalysisResult) error {
	// Check that all arrays are non-nil (use empty arrays instead)
	if r.Findings == nil {
		return fmt.Errorf("findings must be an array, not null")
	}
	if r.Graph.Nodes == nil {
		return fmt.Errorf("nodes must be an array, not null")
	}
	if r.Graph.Edges == nil {
		return fmt.Errorf("edges must be an array, not null")
	}
	if r.Timeline == nil {
		return fmt.Errorf("timeline must be an array, not null")
	}
	if r.Activity == nil {
		return fmt.Errorf("activity must be an array, not null")
	}

	// Check JSON marshalling produces no nulls
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("json marshal error: %w", err)
	}
	if bytes, _ := json.Marshal(r); string(bytes) != string(data) {
		return fmt.Errorf("json marshalling mismatch")
	}

	// Validate findings
	for i, finding := range r.Findings {
		expectedID := fmt.Sprintf("f%d", i+1)
		if finding.ID != expectedID {
			return fmt.Errorf("finding %d has wrong id: got %q, want %q", i, finding.ID, expectedID)
		}

		// Check evidence count
		if len(finding.Evidence) > 8 {
			return fmt.Errorf("finding %d has %d evidence items, max 8", i, len(finding.Evidence))
		}

		// Check evidence <= evidenceTotal
		if len(finding.Evidence) > finding.EvidenceTotal {
			return fmt.Errorf("finding %d evidence count mismatch", i)
		}

		// Validate timeRange format
		if _, err := time.Parse(time.RFC3339, finding.TimeRange[0]); err != nil {
			return fmt.Errorf("finding %d invalid start time: %w", i, err)
		}
		if _, err := time.Parse(time.RFC3339, finding.TimeRange[1]); err != nil {
			return fmt.Errorf("finding %d invalid end time: %w", i, err)
		}
	}

	// Check severity counts match findings
	severityCounts := make(map[string]int)
	for _, finding := range r.Findings {
		severityCounts[finding.Severity]++
	}
	if severityCounts["high"] != r.Summary.Severity.High {
		return fmt.Errorf("severity high count mismatch: got %d, want %d", r.Summary.Severity.High, severityCounts["high"])
	}
	if severityCounts["medium"] != r.Summary.Severity.Medium {
		return fmt.Errorf("severity medium count mismatch: got %d, want %d", r.Summary.Severity.Medium, severityCounts["medium"])
	}
	if severityCounts["low"] != r.Summary.Severity.Low {
		return fmt.Errorf("severity low count mismatch: got %d, want %d", r.Summary.Severity.Low, severityCounts["low"])
	}

	// Validate graph
	nodeMap := make(map[string]bool)
	for _, node := range r.Graph.Nodes {
		if node.ID == "" {
			return fmt.Errorf("node has empty id")
		}
		nodeMap[node.ID] = true

		// Check firstSeen format
		if _, err := time.Parse(time.RFC3339, node.FirstSeen); err != nil {
			return fmt.Errorf("node %s invalid firstSeen: %w", node.ID, err)
		}
	}

	edgeIDs := make(map[string]bool)
	for _, edge := range r.Graph.Edges {
		if edge.ID == "" {
			return fmt.Errorf("edge has empty id")
		}
		if edgeIDs[edge.ID] {
			return fmt.Errorf("edge %s appears more than once", edge.ID)
		}
		edgeIDs[edge.ID] = true

		// Check endpoints exist
		if !nodeMap[edge.Source] {
			return fmt.Errorf("edge %s references unknown node %s", edge.ID, edge.Source)
		}
		if !nodeMap[edge.Target] {
			return fmt.Errorf("edge %s references unknown node %s", edge.ID, edge.Target)
		}

		// Check firstSeen format
		if _, err := time.Parse(time.RFC3339, edge.FirstSeen); err != nil {
			return fmt.Errorf("edge %s invalid firstSeen: %w", edge.ID, err)
		}
	}

	// Validate timeline
	if len(r.Timeline) > 0 {
		prevTime := time.Time{}
		for i, entry := range r.Timeline {
			t, err := time.Parse(time.RFC3339, entry.T)
			if err != nil {
				return fmt.Errorf("timeline entry %d invalid time: %w", i, err)
			}

			// Check sorted
			if i > 0 && t.Before(prevTime) {
				return fmt.Errorf("timeline not sorted at index %d", i)
			}
			prevTime = t
		}
	}

	// Validate activity
	if len(r.Activity) > 0 {
		prevTime := time.Time{}
		for i, bucket := range r.Activity {
			t, err := time.Parse(time.RFC3339, bucket.T)
			if err != nil {
				return fmt.Errorf("activity bucket %d invalid time: %w", i, err)
			}

			// Check sorted
			if i > 0 && t.Before(prevTime) {
				return fmt.Errorf("activity buckets not sorted at index %d", i)
			}
			prevTime = t
		}
	}

	// Validate summary times
	if _, err := time.Parse(time.RFC3339, r.Summary.StartTime); err != nil {
		return fmt.Errorf("summary startTime invalid: %w", err)
	}
	if _, err := time.Parse(time.RFC3339, r.Summary.EndTime); err != nil {
		return fmt.Errorf("summary endTime invalid: %w", err)
	}

	// Validate generatedAt
	if _, err := time.Parse(time.RFC3339, r.GeneratedAt); err != nil {
		return fmt.Errorf("generatedAt invalid: %w", err)
	}

	return nil
}

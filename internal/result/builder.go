package result

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

// Builder builds an AnalysisResult from events and matches
type Builder struct {
	account       string
	network       string
	scannedOps    int
	truncated     bool
	events        []normalize.Event
	matches       []rules.Match
	generatedAt   time.Time
}

// NewBuilder creates a new result builder
func NewBuilder(account, network string, scannedOps int, truncated bool, events []normalize.Event, matches []rules.Match) *Builder {
	return &Builder{
		account:     account,
		network:     network,
		scannedOps:  scannedOps,
		truncated:   truncated,
		events:      events,
		matches:     matches,
		generatedAt: time.Now().UTC(),
	}
}

// Build constructs the AnalysisResult
func (b *Builder) Build(scenario string) *AnalysisResult {
	result := &AnalysisResult{
		Scenario:    scenario,
		GeneratedAt: b.generatedAt.Format(time.RFC3339),
		Source: Source{
			Kind:              "stellar",
			Network:           b.network,
			Account:           b.account,
			ScannedOperations: b.scannedOps,
			Truncated:         b.truncated,
		},
	}

	// Build findings
	findings := b.buildFindings()
	result.Findings = findings

	// Build summary
	result.Summary = b.buildSummary(findings)

	// Build graph
	result.Graph = b.buildGraph(findings)

	// Build timeline
	result.Timeline = b.buildTimeline(findings)

	// Build activity
	result.Activity = b.buildActivity(findings)

	return result
}

// buildFindings creates Finding objects from matches
func (b *Builder) buildFindings() []Finding {
	findings := make([]Finding, 0)  // Initialize as empty array, not nil

	for i, match := range b.matches {
		finding := Finding{
			ID:            fmt.Sprintf("f%d", i+1),
			Rule:          match.Rule,
			Severity:      string(match.Severity),
			IPs:           match.Accounts,
			Observed:      match.Observed,
			Threshold:     match.Threshold,
			TimeRange:     [2]string{match.Start.Format(time.RFC3339), match.End.Format(time.RFC3339)},
			Reason:        match.Reason,
			Narrative:     b.buildNarrative(match),
			EvidenceTotal: len(match.Events),
		}

		// Evidence: first 8 events
		if len(match.Events) > 8 {
			finding.Evidence = make([]Evidence, 8)
		} else {
			finding.Evidence = make([]Evidence, len(match.Events))
		}

		for j, evt := range match.Events {
			if j >= 8 {
				break
			}
			finding.Evidence[j] = Evidence{
				Time:   evt.Time.Format(time.RFC3339),
				Src:    evt.Src,
				Dst:    evt.Dst,
				Status: evt.Status,
				Action: evt.Action,
				Asset:  evt.Asset,
				Amount: evt.Amount,
				TxHash: evt.TxHash,
			}
		}

		findings = append(findings, finding)
	}

	return findings
}

// buildNarrative generates a human-readable narrative (2-4 sentences, hedged language)
func (b *Builder) buildNarrative(match rules.Match) string {
	switch match.Rule {
	case "payment_burst":
		return fmt.Sprintf("Pattern consistent with high-frequency payment activity. Account %s initiated approximately %d payments within a 5-minute window. This may indicate automated or batch payment operations.",
			shortenAccount(match.Accounts[0]), int(match.Observed))

	case "dusting":
		return fmt.Sprintf("Pattern consistent with dust attacks or low-value distribution campaigns. Account %s sent small-value payments (≤0.001 units) to %d distinct recipients within a 1-hour period. This activity is frequently observed in account enumeration or phishing attacks.",
			shortenAccount(match.Accounts[0]), int(match.Observed))

	case "account_fanout":
		return fmt.Sprintf("High volume account creation detected. Account %s funded the creation of %d accounts within a 1-hour window. This pattern may indicate automated account generation or account farming.",
			shortenAccount(match.Accounts[0]), int(match.Observed))

	case "round_trip":
		if len(match.Accounts) >= 2 {
			return fmt.Sprintf("Bidirectional payment pattern observed. Accounts %s and %s exchanged multiple payments (%d each direction) within a 1-hour window. This may indicate collusion or fund cycling between related accounts.",
				shortenAccount(match.Accounts[0]), shortenAccount(match.Accounts[1]), int(match.Observed))
		}
		return "Bidirectional payment pattern observed between accounts."

	case "large_transfer":
		return fmt.Sprintf("Significantly larger transfer detected. Account %s sent %v units to %s, approximately %.1fx the typical amount. This may indicate a large transaction or unusual activity.",
			shortenAccount(match.Accounts[0]), match.Observed, shortenAccount(match.Events[0].Dst), match.Observed/match.Threshold)

	default:
		return "Unusual activity detected."
	}
}

// shortenAccount truncates an account ID as GABC...WXYZ
func shortenAccount(acc string) string {
	if len(acc) <= 8 {
		return acc
	}
	return acc[:4] + "…" + acc[len(acc)-4:]
}

// buildSummary constructs the summary section
func (b *Builder) buildSummary(findings []Finding) Summary {
	summary := Summary{
		TotalEvents:   len(b.events),
		FlaggedEvents: 0,
		UniqueIPs:      0,
		Severity: SeverityCounts{
			High:   0,
			Medium: 0,
			Low:    0,
		},
	}

	// Count flagged events
	flaggedEventSet := make(map[int]bool)
	for _, match := range b.matches {
		for _, evt := range match.Events {
			for i, e := range b.events {
				if e == evt {
					flaggedEventSet[i] = true
				}
			}
		}
	}
	summary.FlaggedEvents = len(flaggedEventSet)

	// Count unique IPs (accounts)
	uniqueIPs := make(map[string]bool)
	for _, evt := range b.events {
		uniqueIPs[evt.Src] = true
		uniqueIPs[evt.Dst] = true
	}
	summary.UniqueIPs = len(uniqueIPs)

	// Count by severity
	for _, finding := range findings {
		switch finding.Severity {
		case "high":
			summary.Severity.High++
		case "medium":
			summary.Severity.Medium++
		case "low":
			summary.Severity.Low++
		}
	}

	// Set time range
	if len(b.events) > 0 {
		summary.StartTime = b.events[0].Time.Format(time.RFC3339)
		summary.EndTime = b.events[len(b.events)-1].Time.Format(time.RFC3339)
	} else {
		now := b.generatedAt.Format(time.RFC3339)
		summary.StartTime = now
		summary.EndTime = now
	}

	return summary
}

// buildGraph constructs the network graph
func (b *Builder) buildGraph(findings []Finding) Graph {
	// Collect all nodes from events
	nodeSet := make(map[string]bool)
	edgeSet := make(map[string]bool)
	edgeCounts := make(map[string]int)
	firstSeenEdge := make(map[string]time.Time)
	firstSeenNode := make(map[string]time.Time)

	for _, evt := range b.events {
		nodeSet[evt.Src] = true
		nodeSet[evt.Dst] = true

		// Record first seen times
		if _, ok := firstSeenNode[evt.Src]; !ok {
			firstSeenNode[evt.Src] = evt.Time
		}
		if _, ok := firstSeenNode[evt.Dst]; !ok {
			firstSeenNode[evt.Dst] = evt.Time
		}

		// Count edges
		edgeKey := evt.Src + "->" + evt.Dst
		edgeCounts[edgeKey]++
		edgeSet[edgeKey] = true

		if ft, ok := firstSeenEdge[edgeKey]; !ok || evt.Time.Before(ft) {
			firstSeenEdge[edgeKey] = evt.Time
		}
	}

	// Mark flagged accounts
	flaggedAccounts := make(map[string]bool)
	for _, finding := range findings {
		for _, acc := range finding.IPs {
			flaggedAccounts[acc] = true
		}
	}

	// Cap nodes at 60: all flagged + their neighbors + busiest
	var nodes []Node
	nodesByDegree := make(map[string]int)
	for src := range edgeCounts {
		parts := strings.Split(src, "->")
		nodesByDegree[parts[0]]++
		nodesByDegree[parts[1]]++
	}

	// Keep flagged nodes first
	keptNodes := make(map[string]bool)
	for node := range nodeSet {
		if flaggedAccounts[node] {
			keptNodes[node] = true
		}
	}

	// Add neighbors of flagged nodes
	for node := range keptNodes {
		for edgeKey := range edgeSet {
			parts := strings.Split(edgeKey, "->")
			if parts[0] == node {
				keptNodes[parts[1]] = true
			}
			if parts[1] == node {
				keptNodes[parts[0]] = true
			}
		}
	}

	// Add busiest nodes until we reach 60
	type nodeScore struct {
		name   string
		degree int
	}
	var unranked []nodeScore
	for node := range nodeSet {
		if !keptNodes[node] {
			unranked = append(unranked, nodeScore{node, nodesByDegree[node]})
		}
	}
	sort.Slice(unranked, func(i, j int) bool {
		return unranked[i].degree > unranked[j].degree
	})

	for _, ns := range unranked {
		if len(keptNodes) >= 60 {
			break
		}
		keptNodes[ns.name] = true
	}

	// Build node list - initialize as empty array
	nodes = make([]Node, 0)
	for node := range keptNodes {
		nodes = append(nodes, Node{
			ID:        node,
			Flagged:   flaggedAccounts[node],
			FirstSeen: firstSeenNode[node].Format(time.RFC3339),
		})
	}

	// Build edges (prune if endpoint was dropped) - initialize as empty array
	edges := make([]Edge, 0)
	edgeID := 1
	for edgeKey := range edgeSet {
		parts := strings.Split(edgeKey, "->")
		src := parts[0]
		dst := parts[1]

		if !keptNodes[src] || !keptNodes[dst] {
			continue
		}

		// Check if edge is flagged
		edgeFlagged := false
		for _, finding := range findings {
			for _, evt := range finding.Evidence {
				if evt.Src == src && evt.Dst == dst {
					edgeFlagged = true
					break
				}
			}
			if edgeFlagged {
				break
			}
		}

		edges = append(edges, Edge{
			ID:        fmt.Sprintf("e%d", edgeID),
			Source:    src,
			Target:    dst,
			Count:     edgeCounts[edgeKey],
			Flagged:   edgeFlagged,
			FirstSeen: firstSeenEdge[edgeKey].Format(time.RFC3339),
		})
		edgeID++
	}

	return Graph{
		Nodes: nodes,
		Edges: edges,
	}
}

// buildTimeline constructs the timeline
func (b *Builder) buildTimeline(findings []Finding) []TimelineEntry {
	timeline := make([]TimelineEntry, 0)  // Initialize as empty array

	// Add flagged node first appearances
	flaggedNodes := make(map[string]time.Time)
	for _, evt := range b.events {
		if _, ok := flaggedNodes[evt.Src]; !ok {
			// Check if Src is in any finding
			for _, finding := range findings {
				for _, acc := range finding.IPs {
					if acc == evt.Src {
						flaggedNodes[evt.Src] = evt.Time
						break
					}
				}
			}
		}
	}

	// Add finding starts
	for _, finding := range findings {
		startTime := finding.TimeRange[0]
		timeline = append(timeline, TimelineEntry{
			T:        startTime,
			IP:       strings.Join(finding.IPs, ","),
			FindingID: finding.ID,
		})
	}

	// Sort by time
	sort.Slice(timeline, func(i, j int) bool {
		ti, _ := time.Parse(time.RFC3339, timeline[i].T)
		tj, _ := time.Parse(time.RFC3339, timeline[j].T)
		return ti.Before(tj)
	})

	return timeline
}

// buildActivity constructs activity buckets
func (b *Builder) buildActivity(findings []Finding) []ActivityBucket {
	if len(b.events) == 0 {
		return make([]ActivityBucket, 0)  // Return empty array instead of nil
	}

	startTime := b.events[0].Time
	endTime := b.events[len(b.events)-1].Time
	span := endTime.Sub(startTime)

	// Choose bucket size
	var bucketSize time.Duration
	for _, size := range []time.Duration{1 * time.Minute, 5 * time.Minute, 15 * time.Minute, 1 * time.Hour, 6 * time.Hour, 24 * time.Hour} {
		count := int(span.Hours()/size.Hours()) + 1
		if count <= 240 {
			bucketSize = size
			break
		}
	}
	if bucketSize == 0 {
		bucketSize = 24 * time.Hour
	}

	// Collect flagged events
	flaggedEventSet := make(map[int]bool)
	for _, match := range b.matches {
		for _, evt := range match.Events {
			for i, e := range b.events {
				if e == evt {
					flaggedEventSet[i] = true
				}
			}
		}
	}

	// Build buckets - initialize as empty array
	buckets := make([]ActivityBucket, 0)
	current := startTime.Truncate(bucketSize)
	for current.Before(endTime) || current.Equal(endTime) {
		bucketStart := current
		bucketEnd := bucketStart.Add(bucketSize)

		normal := 0
		flagged := 0
		for i, evt := range b.events {
			if evt.Time.After(bucketStart.Add(-1*time.Second)) && evt.Time.Before(bucketEnd.Add(time.Second)) {
				if flaggedEventSet[i] {
					flagged++
				} else {
					normal++
				}
			}
		}

		buckets = append(buckets, ActivityBucket{
			T:       bucketStart.Format(time.RFC3339),
			Normal:  normal,
			Flagged: flagged,
		})

		current = bucketEnd
	}

	return buckets
}

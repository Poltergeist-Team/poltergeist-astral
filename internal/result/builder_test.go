package result

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
	"github.com/poltergeist-astral/poltergeist-astral/internal/rules"
)

func TestBuildEmpty(t *testing.T) {
	builder := NewBuilder("GABC1234567890", "testnet", 0, false, []normalize.Event{}, []rules.Match{})
	result := builder.Build("stellar_account")

	if err := Validate(result); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	if result.Summary.TotalEvents != 0 {
		t.Errorf("TotalEvents: got %d, want 0", result.Summary.TotalEvents)
	}
	if len(result.Findings) != 0 {
		t.Errorf("Findings: got %d, want 0", len(result.Findings))
	}
}

func TestBuildWithFindings(t *testing.T) {
	now := time.Now().UTC()
	events := []normalize.Event{
		{
			Time:   now,
			Src:    "GABC1234567890",
			Dst:    "GXYZ1234567890",
			Action: "payment",
			Asset:  "XLM",
			Amount: "100",
			Status: "ok",
			TxHash: "hash1",
		},
		{
			Time:   now.Add(1 * time.Minute),
			Src:    "GABC1234567890",
			Dst:    "GXYZ1234567890",
			Action: "payment",
			Asset:  "XLM",
			Amount: "100",
			Status: "ok",
			TxHash: "hash2",
		},
	}

	matches := []rules.Match{
		{
			Rule:      "payment_burst",
			Severity:  rules.SeverityMedium,
			Accounts:  []string{"GABC1234567890"},
			Observed:  2,
			Threshold: 30,
			Start:     now,
			End:       now.Add(5 * time.Minute),
			Events:    events,
			Reason:    "Test reason",
		},
	}

	builder := NewBuilder("GABC1234567890", "testnet", 100, false, events, matches)
	result := builder.Build("stellar_account")

	if err := Validate(result); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	if len(result.Findings) != 1 {
		t.Fatalf("Findings: got %d, want 1", len(result.Findings))
	}

	finding := result.Findings[0]
	if finding.ID != "f1" {
		t.Errorf("Finding ID: got %q, want 'f1'", finding.ID)
	}
	if finding.Rule != "payment_burst" {
		t.Errorf("Rule: got %q, want 'payment_burst'", finding.Rule)
	}
	if finding.EvidenceTotal != 2 {
		t.Errorf("EvidenceTotal: got %d, want 2", finding.EvidenceTotal)
	}
}

func TestBuildGraph(t *testing.T) {
	now := time.Now().UTC()
	events := []normalize.Event{
		{
			Time:   now,
			Src:    "GA",
			Dst:    "GB",
			Action: "payment",
			Asset:  "XLM",
			Amount: "100",
			Status: "ok",
		},
		{
			Time:   now.Add(1 * time.Minute),
			Src:    "GB",
			Dst:    "GC",
			Action: "payment",
			Asset:  "XLM",
			Amount: "100",
			Status: "ok",
		},
	}

	builder := NewBuilder("GA", "testnet", 2, false, events, []rules.Match{})
	result := builder.Build("stellar_account")

	if err := Validate(result); err != nil {
		t.Fatalf("validation failed: %v", err)
	}

	if len(result.Graph.Nodes) != 3 {
		t.Fatalf("Nodes: got %d, want 3", len(result.Graph.Nodes))
	}
	if len(result.Graph.Edges) != 2 {
		t.Fatalf("Edges: got %d, want 2", len(result.Graph.Edges))
	}
}

func TestJSONMarshalling(t *testing.T) {
	now := time.Now().UTC()
	events := []normalize.Event{
		{
			Time:   now,
			Src:    "GABC1234567890",
			Dst:    "GXYZ1234567890",
			Action: "payment",
			Asset:  "XLM",
			Amount: "100",
			Status: "ok",
			TxHash: "hash1",
		},
	}

	builder := NewBuilder("GABC1234567890", "testnet", 1, false, events, []rules.Match{})
	result := builder.Build("stellar_account")

	// Ensure it can be marshalled
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("json marshal failed: %v", err)
	}

	// Ensure it can be unmarshalled
	var unmarshalled AnalysisResult
	if err := json.Unmarshal(data, &unmarshalled); err != nil {
		t.Fatalf("json unmarshal failed: %v", err)
	}

	// Check camelCase fields
	if !strings.Contains(string(data), "\"scenario\"") {
		t.Error("missing 'scenario' field (should be camelCase)")
	}
	if !strings.Contains(string(data), "\"generatedAt\"") {
		t.Error("missing 'generatedAt' field (should be camelCase)")
	}
	if !strings.Contains(string(data), "\"scannedOperations\"") {
		t.Error("missing 'scannedOperations' field (should be camelCase)")
	}
}

func TestNarrationGeneration(t *testing.T) {
	tests := []struct {
		rule     string
		accounts []string
		observed float64
		want     string
	}{
		{
			rule:     "payment_burst",
			accounts: []string{"GABC1234567890"},
			observed: 30,
			want:     "Pattern consistent with high-frequency payment activity",
		},
		{
			rule:     "dusting",
			accounts: []string{"GABC1234567890"},
			observed: 20,
			want:     "Pattern consistent with dust attacks",
		},
	}

	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			match := rules.Match{
				Rule:      tt.rule,
				Accounts:  tt.accounts,
				Observed:  tt.observed,
				Threshold: 1,
				Events:    []normalize.Event{},
			}

			builder := NewBuilder("GA", "testnet", 0, false, []normalize.Event{}, []rules.Match{})
			narrative := builder.buildNarrative(match)

			if !strings.Contains(narrative, tt.want) {
				t.Errorf("narrative missing expected text: got %q, want to contain %q", narrative, tt.want)
			}
		})
	}
}

// Add import for strings
import "strings"

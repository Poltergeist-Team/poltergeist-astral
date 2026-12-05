package rules

import (
	"testing"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
)

func TestPaymentBurst(t *testing.T) {
	cfg := DefaultConfig()
	rule := NewPaymentBurst(cfg)

	tests := []struct {
		name         string
		events       []normalize.Event
		wantMatches  int
		wantObserved float64
	}{
		{
			name:        "below threshold",
			events:      genPayments(29, "GA", "GB", time.Now(), 5*time.Second),
			wantMatches: 0,
		},
		{
			name:         "exactly at threshold",
			events:       genPayments(30, "GA", "GB", time.Now(), 5*time.Second),
			wantMatches:  1,
			wantObserved: 30,
		},
		{
			name:         "above threshold",
			events:       genPayments(50, "GA", "GB", time.Now(), 5*time.Second),
			wantMatches:  1,
			wantObserved: 50,
		},
		{
			name:        "outside window",
			events:      genPayments(30, "GA", "GB", time.Now(), 10*time.Minute),
			wantMatches: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := rule.Evaluate(tt.events)
			if len(matches) != tt.wantMatches {
				t.Errorf("got %d matches, want %d", len(matches), tt.wantMatches)
			}
			if tt.wantMatches > 0 && matches[0].Observed != tt.wantObserved {
				t.Errorf("observed: got %v, want %v", matches[0].Observed, tt.wantObserved)
			}
		})
	}
}

func TestDusting(t *testing.T) {
	cfg := DefaultConfig()
	rule := NewDusting(cfg)

	tests := []struct {
		name        string
		events      []normalize.Event
		wantMatches int
	}{
		{
			name:        "below threshold",
			events:      genDustEvents(19, "GA", time.Now(), 0.0001),
			wantMatches: 0,
		},
		{
			name:        "exactly at threshold",
			events:      genDustEvents(20, "GA", time.Now(), 0.0001),
			wantMatches: 1,
		},
		{
			name:        "above threshold",
			events:      genDustEvents(30, "GA", time.Now(), 0.0001),
			wantMatches: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := rule.Evaluate(tt.events)
			if len(matches) != tt.wantMatches {
				t.Errorf("got %d matches, want %d", len(matches), tt.wantMatches)
			}
		})
	}
}

func TestAccountFanout(t *testing.T) {
	cfg := DefaultConfig()
	rule := NewAccountFanout(cfg)

	tests := []struct {
		name        string
		events      []normalize.Event
		wantMatches int
	}{
		{
			name:        "below threshold",
			events:      genCreateAccountEvents(9, "GFUNDER", time.Now()),
			wantMatches: 0,
		},
		{
			name:        "exactly at threshold",
			events:      genCreateAccountEvents(10, "GFUNDER", time.Now()),
			wantMatches: 1,
		},
		{
			name:        "above threshold",
			events:      genCreateAccountEvents(15, "GFUNDER", time.Now()),
			wantMatches: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := rule.Evaluate(tt.events)
			if len(matches) != tt.wantMatches {
				t.Errorf("got %d matches, want %d", len(matches), tt.wantMatches)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	cfg := DefaultConfig()
	rule := NewRoundTrip(cfg)

	tests := []struct {
		name        string
		events      []normalize.Event
		wantMatches int
	}{
		{
			name: "below threshold",
			events: append(
				genPaymentsDirected("GA", "GB", 4, time.Now()),
				genPaymentsDirected("GB", "GA", 4, time.Now())...,
			),
			wantMatches: 0,
		},
		{
			name: "exactly at threshold",
			events: append(
				genPaymentsDirected("GA", "GB", 5, time.Now()),
				genPaymentsDirected("GB", "GA", 5, time.Now())...,
			),
			wantMatches: 1,
		},
		{
			name: "unbalanced",
			events: append(
				genPaymentsDirected("GA", "GB", 10, time.Now()),
				genPaymentsDirected("GB", "GA", 2, time.Now())...,
			),
			wantMatches: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := rule.Evaluate(tt.events)
			if len(matches) != tt.wantMatches {
				t.Errorf("got %d matches, want %d", len(matches), tt.wantMatches)
			}
		})
	}
}

func TestLargeTransfer(t *testing.T) {
	cfg := DefaultConfig()
	rule := NewLargeTransfer(cfg)

	now := time.Now()
	tests := []struct {
		name        string
		events      []normalize.Event
		wantMatches int
	}{
		{
			name:        "normal transfers",
			events:      genPaymentsWithAmount("GA", "GB", "100", 15, now),
			wantMatches: 0,
		},
		{
			name: "large transfer > 10x median",
			events: append(
				genPaymentsWithAmount("GA", "GB", "100", 15, now),
				normalize.Event{
					Time:   now.Add(16 * time.Minute),
					Src:    "GA",
					Dst:    "GC",
					Action: "payment",
					Amount: "2000",
					Status: "ok",
				},
			),
			wantMatches: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := rule.Evaluate(tt.events)
			if len(matches) != tt.wantMatches {
				t.Errorf("got %d matches, want %d", len(matches), tt.wantMatches)
			}
		})
	}
}

// Helper functions
func genPayments(count int, src, dst string, start time.Time, interval time.Duration) []normalize.Event {
	var events []normalize.Event
	for i := 0; i < count; i++ {
		events = append(events, normalize.Event{
			Time:   start.Add(time.Duration(i) * interval),
			Src:    src,
			Dst:    dst,
			Action: "payment",
			Amount: "100",
			Status: "ok",
		})
	}
	return events
}

func genDustEvents(count int, src string, start time.Time, amount float64) []normalize.Event {
	var events []normalize.Event
	for i := 0; i < count; i++ {
		dst := "GB" + string(rune(i))
		events = append(events, normalize.Event{
			Time:   start.Add(time.Duration(i) * time.Minute),
			Src:    src,
			Dst:    dst,
			Action: "payment",
			Amount: "0.0001",
			Status: "ok",
		})
	}
	return events
}

func genCreateAccountEvents(count int, funder string, start time.Time) []normalize.Event {
	var events []normalize.Event
	for i := 0; i < count; i++ {
		account := "GA" + string(rune(i))
		events = append(events, normalize.Event{
			Time:   start.Add(time.Duration(i) * time.Minute),
			Src:    funder,
			Dst:    account,
			Action: "create_account",
			Amount: "2",
			Status: "ok",
		})
	}
	return events
}

func genPaymentsDirected(src, dst string, count int, start time.Time) []normalize.Event {
	var events []normalize.Event
	for i := 0; i < count; i++ {
		events = append(events, normalize.Event{
			Time:   start.Add(time.Duration(i) * time.Minute),
			Src:    src,
			Dst:    dst,
			Action: "payment",
			Amount: "100",
			Status: "ok",
		})
	}
	return events
}

func genPaymentsWithAmount(src, dst, amount string, count int, start time.Time) []normalize.Event {
	var events []normalize.Event
	for i := 0; i < count; i++ {
		events = append(events, normalize.Event{
			Time:   start.Add(time.Duration(i) * time.Minute),
			Src:    src,
			Dst:    dst,
			Action: "payment",
			Amount: amount,
			Status: "ok",
		})
	}
	return events
}

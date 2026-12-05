package rules

import (
	"sort"
	"strconv"
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
)

// Engine evaluates all rules
type Engine struct {
	config Config
	rules  []Rule
}

// NewEngine creates a new rules engine
func NewEngine(cfg Config) *Engine {
	return &Engine{
		config: cfg,
		rules: []Rule{
			NewPaymentBurst(cfg),
			NewDusting(cfg),
			NewAccountFanout(cfg),
			NewRoundTrip(cfg),
			NewLargeTransfer(cfg),
		},
	}
}

// Evaluate evaluates all rules and returns matches
func (e *Engine) Evaluate(events []normalize.Event) []Match {
	var matches []Match
	for _, rule := range e.rules {
		matches = append(matches, rule.Evaluate(events)...)
	}
	// Sort by severity (high, medium, low) then start time
	sort.Slice(matches, func(i, j int) bool {
		severityOrder := map[Severity]int{SeverityHigh: 0, SeverityMedium: 1, SeverityLow: 2}
		if severityOrder[matches[i].Severity] != severityOrder[matches[j].Severity] {
			return severityOrder[matches[i].Severity] < severityOrder[matches[j].Severity]
		}
		return matches[i].Start.Before(matches[j].Start)
	})
	return matches
}

// PaymentBurst rule: >= 30 payments from ONE source within 5 minutes
type PaymentBurst struct {
	config Config
}

// NewPaymentBurst creates a new payment burst detection rule.
func NewPaymentBurst(cfg Config) *PaymentBurst {
	return &PaymentBurst{config: cfg}
}

// ID returns the unique identifier for the payment burst rule.
func (r *PaymentBurst) ID() string { return "payment_burst" }

// Evaluate evaluates the payment burst rule for the given events.
func (r *PaymentBurst) Evaluate(events []normalize.Event) []Match {
	var matches []Match

	// Group events by source
	bySrc := make(map[string][]normalize.Event)
	for _, evt := range events {
		if evt.Action == "payment" || evt.Action == "path_payment" {
			bySrc[evt.Src] = append(bySrc[evt.Src], evt)
		}
	}

	// Check each source for sliding windows
	for src, srcEvents := range bySrc {
		maxCount := 0
		var maxStart, maxEnd time.Time

		for i, evt := range srcEvents {
			windowStart := evt.Time
			windowEnd := windowStart.Add(r.config.PaymentBurstWindow)
			count := 1

			for j := i + 1; j < len(srcEvents); j++ {
				if srcEvents[j].Time.Before(windowEnd) {
					count++
				}
			}

			if count > maxCount {
				maxCount = count
				maxStart = windowStart
				maxEnd = windowEnd
			}
		}

		if maxCount >= r.config.PaymentBurstCount {
			// Collect all events in this window
			var windowEvents []normalize.Event
			for _, evt := range srcEvents {
				// Window is [maxStart, maxEnd) - inclusive start, exclusive end
				if !evt.Time.Before(maxStart) && evt.Time.Before(maxEnd) {
					windowEvents = append(windowEvents, evt)
				}
			}

			matches = append(matches, Match{
				Rule:      r.ID(),
				Severity:  SeverityMedium,
				Accounts:  []string{src},
				Observed:  float64(maxCount),
				Threshold: float64(r.config.PaymentBurstCount),
				Start:     maxStart,
				End:       maxEnd,
				Events:    windowEvents,
				Reason:    "High frequency payment activity detected",
			})
		}
	}

	return matches
}

// Dusting rule: one source sends payments <= 0.001 to >= 20 DISTINCT recipients in 1 hour
type Dusting struct {
	config Config
}

// NewDusting creates a new dusting detection rule.
func NewDusting(cfg Config) *Dusting {
	return &Dusting{config: cfg}
}

// ID returns the unique identifier for the dusting rule.
func (r *Dusting) ID() string { return "dusting" }

// Evaluate evaluates the dusting rule for the given events.
func (r *Dusting) Evaluate(events []normalize.Event) []Match {
	var matches []Match

	bySrc := make(map[string][]normalize.Event)
	for _, evt := range events {
		if evt.Action == "payment" || evt.Action == "path_payment" {
			amount := parseAmount(evt.Amount)
			if amount <= r.config.DustingAmount {
				bySrc[evt.Src] = append(bySrc[evt.Src], evt)
			}
		}
	}

	for src, srcEvents := range bySrc {
		if len(srcEvents) < 20 {
			continue
		}

		// Find 1-hour windows with >= 20 distinct recipients
		for _, evt := range srcEvents {
			windowStart := evt.Time
			windowEnd := windowStart.Add(r.config.DustingWindow)

			recipients := make(map[string]bool)
			var windowEvents []normalize.Event

			for _, e := range srcEvents {
				// Window is [windowStart, windowEnd) - inclusive start, exclusive end
				if !e.Time.Before(windowStart) && e.Time.Before(windowEnd) {
					recipients[e.Dst] = true
					windowEvents = append(windowEvents, e)
				}
			}

			if len(recipients) >= r.config.DustingRecipients {
				matches = append(matches, Match{
					Rule:      r.ID(),
					Severity:  SeverityHigh,
					Accounts:  []string{src},
					Observed:  float64(len(recipients)),
					Threshold: float64(r.config.DustingRecipients),
					Start:     windowStart,
					End:       windowEnd,
					Events:    windowEvents,
					Reason:    "Pattern consistent with dust attacks or low-value distribution",
				})
				break // Only report once per source
			}
		}
	}

	return matches
}

// AccountFanout rule: one funder creates >= 10 accounts in 1 hour
type AccountFanout struct {
	config Config
}

// NewAccountFanout creates a new account fanout detection rule.
func NewAccountFanout(cfg Config) *AccountFanout {
	return &AccountFanout{config: cfg}
}

// ID returns the unique identifier for the account fanout rule.
func (r *AccountFanout) ID() string { return "account_fanout" }

// Evaluate evaluates the account fanout rule for the given events.
func (r *AccountFanout) Evaluate(events []normalize.Event) []Match {
	var matches []Match

	byFunder := make(map[string][]normalize.Event)
	for _, evt := range events {
		if evt.Action == "create_account" {
			byFunder[evt.Src] = append(byFunder[evt.Src], evt)
		}
	}

	for funder, funderEvents := range byFunder {
		for _, evt := range funderEvents {
			windowStart := evt.Time
			windowEnd := windowStart.Add(r.config.AccountFanoutWindow)

			count := 0
			var windowEvents []normalize.Event

			for _, e := range funderEvents {
				// Window is [windowStart, windowEnd) - inclusive start, exclusive end
				if !e.Time.Before(windowStart) && e.Time.Before(windowEnd) {
					count++
					windowEvents = append(windowEvents, e)
				}
			}

			if count >= r.config.AccountFanoutCount {
				matches = append(matches, Match{
					Rule:      r.ID(),
					Severity:  SeverityHigh,
					Accounts:  []string{funder},
					Observed:  float64(count),
					Threshold: float64(r.config.AccountFanoutCount),
					Start:     windowStart,
					End:       windowEnd,
					Events:    windowEvents,
					Reason:    "High volume account creation detected",
				})
				break
			}
		}
	}

	return matches
}

// RoundTrip rule: a pair A,B with >= 5 payments A->B and >= 5 payments B->A in 1 hour
type RoundTrip struct {
	config Config
}

// NewRoundTrip creates a new round trip detection rule.
func NewRoundTrip(cfg Config) *RoundTrip {
	return &RoundTrip{config: cfg}
}

// ID returns the unique identifier for the round trip rule.
func (r *RoundTrip) ID() string { return "round_trip" }

// Evaluate evaluates the round trip rule for the given events.
func (r *RoundTrip) Evaluate(events []normalize.Event) []Match {
	var matches []Match

	// Count payments between all pairs
	type pair struct {
		a, b string
	}
	pairCounts := make(map[pair]map[string]int) // pair -> (direction -> count)

	for _, evt := range events {
		if evt.Action == "payment" || evt.Action == "path_payment" {
			var p pair
			if evt.Src < evt.Dst {
				p = pair{evt.Src, evt.Dst}
			} else {
				p = pair{evt.Dst, evt.Src}
			}

			if pairCounts[p] == nil {
				pairCounts[p] = make(map[string]int)
			}

			key := evt.Src + "->" + evt.Dst
			pairCounts[p][key]++
		}
	}

	for p, directions := range pairCounts {
		abCount := directions[p.a+"->"+p.b]
		baCount := directions[p.b+"->"+p.a]

		minCount := abCount
		if baCount < minCount {
			minCount = baCount
		}

		if minCount >= r.config.RoundTripCount {
			// Collect events for this round-trip
			var matchEvents []normalize.Event
			for _, evt := range events {
				if (evt.Src == p.a && evt.Dst == p.b) || (evt.Src == p.b && evt.Dst == p.a) {
					if evt.Action == "payment" || evt.Action == "path_payment" {
						matchEvents = append(matchEvents, evt)
					}
				}
			}

			startTime := matchEvents[0].Time
			endTime := matchEvents[0].Time
			for _, evt := range matchEvents {
				if evt.Time.Before(startTime) {
					startTime = evt.Time
				}
				if evt.Time.After(endTime) {
					endTime = evt.Time
				}
			}

			matches = append(matches, Match{
				Rule:      r.ID(),
				Severity:  SeverityLow,
				Accounts:  []string{p.a, p.b},
				Observed:  float64(minCount),
				Threshold: float64(r.config.RoundTripCount),
				Start:     startTime,
				End:       endTime,
				Events:    matchEvents,
				Reason:    "Bidirectional payment pattern observed between accounts",
			})
		}
	}

	return matches
}

// LargeTransfer rule: payment > 10x median of source's amounts, >= 1000 units, with >= 10 payments from source
type LargeTransfer struct {
	config Config
}

// NewLargeTransfer creates a new large transfer detection rule.
func NewLargeTransfer(cfg Config) *LargeTransfer {
	return &LargeTransfer{config: cfg}
}

// ID returns the unique identifier for the large transfer rule.
func (r *LargeTransfer) ID() string { return "large_transfer" }

// Evaluate evaluates the large transfer rule for the given events.
func (r *LargeTransfer) Evaluate(events []normalize.Event) []Match {
	var matches []Match

	// Group payments by source
	bySrc := make(map[string][]normalize.Event)
	for _, evt := range events {
		if evt.Action == "payment" || evt.Action == "path_payment" {
			bySrc[evt.Src] = append(bySrc[evt.Src], evt)
		}
	}

	for src, srcEvents := range bySrc {
		if len(srcEvents) < r.config.LargeTransferMinOps {
			continue
		}

		// Calculate median
		amounts := make([]float64, len(srcEvents))
		for i, evt := range srcEvents {
			amounts[i] = parseAmount(evt.Amount)
		}
		sort.Float64s(amounts)
		median := amounts[len(amounts)/2]

		threshold := median * r.config.LargeTransferMultiple

		for _, evt := range srcEvents {
			amount := parseAmount(evt.Amount)
			if amount > threshold && amount >= r.config.LargeTransferMinimum {
				matches = append(matches, Match{
					Rule:      r.ID(),
					Severity:  SeverityMedium,
					Accounts:  []string{src},
					Observed:  amount,
					Threshold: threshold,
					Start:     evt.Time,
					End:       evt.Time,
					Events:    []normalize.Event{evt},
					Reason:    "Significantly larger transfer than typical activity",
				})
			}
		}
	}

	return matches
}

// parseAmount safely converts amount string to float64
func parseAmount(amount string) float64 {
	val, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return 0
	}
	return val
}

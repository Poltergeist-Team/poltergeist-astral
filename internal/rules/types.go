package rules

import (
	"time"

	"github.com/poltergeist-astral/poltergeist-astral/internal/normalize"
)

// Severity level
type Severity string

// Severity levels for detected patterns
const (
	SeverityLow    Severity = "low"
	SeverityMedium Severity = "medium"
	SeverityHigh   Severity = "high"
)

// Rule interface
type Rule interface {
	ID() string
	Evaluate(events []normalize.Event) []Match
}

// Match represents a detected suspicious pattern
type Match struct {
	Rule      string
	Severity  Severity
	Accounts  []string // affected accounts
	Observed  float64
	Threshold float64
	Start     time.Time
	End       time.Time
	Events    []normalize.Event // all matching events
	Reason    string
}

// Config holds detection rule thresholds
type Config struct {
	PaymentBurstCount     int           // >= 30
	PaymentBurstWindow    time.Duration // 5 minutes
	DustingAmount         float64       // <= 0.001
	DustingRecipients     int           // >= 20
	DustingWindow         time.Duration // 1 hour
	AccountFanoutCount    int           // >= 10
	AccountFanoutWindow   time.Duration // 1 hour
	RoundTripCount        int           // >= 5 each direction
	RoundTripWindow       time.Duration // 1 hour
	LargeTransferMultiple float64       // > 10x median
	LargeTransferMinimum  float64       // >= 1000 units
	LargeTransferMinOps   int           // at least 10 from source
}

// DefaultConfig returns default rule thresholds
func DefaultConfig() Config {
	return Config{
		PaymentBurstCount:     30,
		PaymentBurstWindow:    5 * time.Minute,
		DustingAmount:         0.001,
		DustingRecipients:     20,
		DustingWindow:         1 * time.Hour,
		AccountFanoutCount:    10,
		AccountFanoutWindow:   1 * time.Hour,
		RoundTripCount:        5,
		RoundTripWindow:       1 * time.Hour,
		LargeTransferMultiple: 10,
		LargeTransferMinimum:  1000,
		LargeTransferMinOps:   10,
	}
}

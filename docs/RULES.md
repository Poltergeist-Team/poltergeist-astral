# Detection Rules

This document outlines the detection rules implemented in POLTERGEIST-ASTRAL.

## Rule Framework

Each rule:

- Has a unique identifier (e.g., `payment_burst`)
- Detects a specific suspicious activity pattern
- Returns findings with confidence score (observed vs threshold) and reasoning
- Uses speculative language: "may indicate", "consistent with", "possibly"

## Implemented Rules

| Rule ID          | Pattern                                                                        | Threshold        | Severity | False-Positive Risks                                                                     |
| ---------------- | ------------------------------------------------------------------------------ | ---------------- | -------- | ---------------------------------------------------------------------------------------- |
| `payment_burst`  | ≥30 payments from ONE source in 5-minute window                                | 30 events        | Medium   | Legitimate batch payments, automated trading bots, exchange sweep operations             |
| `dusting`        | Source sends ≤0.001 XLM/asset to ≥20 distinct recipients in 1 hour             | 20 recipients    | High     | Small-amount legitimate distributions, faucet operations, testing activities             |
| `account_fanout` | One funder creates ≥10 accounts in 1 hour                                      | 10 accounts      | High     | Legitimate services creating user accounts, batch account provisioning, protocol testing |
| `round_trip`     | Pair A↔B with ≥5 payments each direction in 1 hour                             | 5 each direction | Low      | Market makers trading with each other, legitimate fund transfers, testing sequences      |
| `large_transfer` | Payment >10x median of source's amounts, ≥1000 units, ≥10 payments from source | 10x median       | Medium   | Legitimate large transfers, end-of-period settlements, emergency fund movements          |

## Tuning

All thresholds are configurable via `Config` struct in `internal/rules/types.go`:

```go
type Config struct {
    PaymentBurstCount     int           // default: 30
    PaymentBurstWindow    time.Duration // default: 5 minutes
    DustingAmount         float64       // default: 0.001
    DustingRecipients     int           // default: 20
    DustingWindow         time.Duration // default: 1 hour
    AccountFanoutCount    int           // default: 10
    AccountFanoutWindow   time.Duration // default: 1 hour
    RoundTripCount        int           // default: 5
    RoundTripWindow       time.Duration // default: 1 hour
    LargeTransferMultiple float64       // default: 10
    LargeTransferMinimum  float64       // default: 1000
    LargeTransferMinOps   int           // default: 10
}
```

## Adding New Rules

To propose a new rule, open a GitHub issue using the "New Detection Rule Proposal" template:
https://github.com/poltergeist-astral/poltergeist-astral/issues/new?template=new_rule_proposal.md

Include:

- Rule name and identifier
- Pattern description (use hedged language)
- Suggested threshold
- False-positive risks
- Example synthetic data

## Implementation Notes

- Rules are independent and composable
- Multiple rules can match the same events
- Results are sorted by severity (high, medium, low) then start time
- All times are UTC, ISO 8601 format
- Never labels real accounts definitively as malicious

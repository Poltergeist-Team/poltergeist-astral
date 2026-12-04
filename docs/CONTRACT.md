# POLTERGEIST-ASTRAL JSON Contract

## AnalysisResult Structure

The JSON output from POLTERGEIST-ASTRAL follows this structure (all times ISO 8601 UTC, camelCase field names):

```json
{
  "scenario": "stellar_account" | "stellar_demo",
  "generatedAt": "2026-11-26T02:14:07Z",
  "source": {
    "kind": "stellar",
    "network": "testnet" | "mainnet",
    "account": "GABC1234567890...",
    "scannedOperations": 500,
    "truncated": false
  },
  "summary": {
    "totalEvents": 100,
    "flaggedEvents": 25,
    "uniqueIps": 50,
    "severity": {
      "high": 2,
      "medium": 3,
      "low": 1
    },
    "startTime": "2026-11-25T10:00:00Z",
    "endTime": "2026-11-26T02:14:07Z"
  },
  "findings": [
    {
      "id": "f1",
      "rule": "dusting",
      "severity": "high",
      "ips": ["GABC1234567890"],
      "observed": 25,
      "threshold": 20,
      "timeRange": ["2026-11-25T10:00:00Z", "2026-11-25T11:00:00Z"],
      "reason": "Pattern consistent with dust attacks or low-value distribution",
      "narrative": "Pattern consistent with dust attacks or low-value distribution campaigns. Account GA...89 sent small-value payments (≤0.001 units) to 25 distinct recipients within a 1-hour period. This activity is frequently observed in account enumeration or phishing attacks.",
      "evidence": [
        {
          "time": "2026-11-25T10:00:00Z",
          "src": "GABC1234567890",
          "dst": "GXYZ9876543210",
          "status": "ok",
          "action": "payment",
          "asset": "XLM",
          "amount": "0.0001",
          "txHash": "abcd1234..."
        }
      ],
      "evidenceTotal": 25
    }
  ],
  "graph": {
    "nodes": [
      {
        "id": "GABC1234567890",
        "flagged": true,
        "firstSeen": "2026-11-25T10:00:00Z"
      }
    ],
    "edges": [
      {
        "id": "e1",
        "source": "GABC1234567890",
        "target": "GXYZ9876543210",
        "count": 5,
        "flagged": true,
        "firstSeen": "2026-11-25T10:00:00Z"
      }
    ]
  },
  "timeline": [
    {
      "t": "2026-11-25T10:00:00Z",
      "ip": "GABC1234567890",
      "findingId": "f1"
    }
  ],
  "activity": [
    {
      "t": "2026-11-25T10:00:00Z",
      "normal": 10,
      "flagged": 5
    }
  ]
}
```

## Builder Rules

These rules are enforced in code and must be followed for compatibility with the POLTERGEIST frontend:

### Findings

- Sorted by severity: high → medium → low, then by start time
- IDs sequential: "f1", "f2", etc.
- Evidence: first 8 events maximum per finding (more may exist; `evidenceTotal` reflects true count)
- Narratives: 2-4 sentences, hedged language ("pattern consistent with...", "possible...", "may indicate")
- Narratives contain only facts present in that finding's events
- Times in narrative as HH:MM UTC
- Accounts in narrative shortened as `GA...89` (first 4 + ellipsis + last 4 chars)
- Never use: "attacker", "scam", "confirmed", "definitely" — use speculative language only

### Graph

- **Nodes**: one per account seen as src or dst in any event
- **Flagged node**: account appears in any finding
- **Node max**: 60 total (keep all flagged, their direct neighbors, then busiest others)
- **Edges**: one directed edge per (source, target) pair with event count
- **Edge flagged**: edge appears in any match's events
- **Edge IDs**: unique ("e1", "e2", etc.)
- **firstSeen**: earliest event time for that node/edge (always within summary start/end range)
- **Dropped nodes**: edges whose endpoints were dropped are removed

### Timeline

- **Entries**: one per flagged node's first appearance + one per finding start
- **Sorted**: ascending by time (ties: by findingId)
- **Every findingId**: must appear in timeline

### Activity

- **Bucket size**: smallest from [1m, 5m, 15m, 1h, 6h, 24h] such that ≤240 buckets fit across the time range
- **Contiguous**: all buckets present (zeros included), no gaps
- **Times**: ISO 8601 UTC bucket start
- **flagged**: count of events in this bucket that belong to any match

### Summary

- `totalEvents`: count of events produced by normalization
- `flaggedEvents`: count of distinct events appearing in any finding
- `uniqueIps`: TRUE count of distinct accounts in all events (not capped at 60)
- `severity`: count of findings per level
- `startTime`, `endTime`: first/last event time (or generatedAt if no events)
- Empty valid: if no events, all arrays are empty [], counts are 0, start=end=generatedAt

### Validation

A `Validate(result) error` function checks:

- All arrays non-null (use [] not null)
- JSON marshalling produces no nulls
- Finding IDs sequential
- Evidence ≤8 per finding
- Edges reference existing nodes
- firstSeen within summary range
- Timeline sorted and all findingIds present
- Counts consistent (severity sums match findings, etc.)
- Unique edge IDs
- All times ISO 8601 format

## HTTP Error Responses

All errors use `{"detail": "message"}` format:

| Status | Code           | Message                                                                                            |
| ------ | -------------- | -------------------------------------------------------------------------------------------------- |
| 200    | -              | Success; body is AnalysisResult                                                                    |
| 400    | invalid_input  | "Enter a valid Stellar account address (starts with G)."                                           |
| 400    | secret_key     | "That looks like a secret key. Never share it. Enter a public account address that starts with G." |
| 400    | muxed_address  | "Muxed addresses are not supported yet; use the underlying G... account."                          |
| 404    | not_found      | "That account was not found on this network."                                                      |
| 422    | invalid_input  | "Invalid request body" or "Mainnet is not enabled on this server"                                  |
| 429    | rate_limited   | "Rate limit exceeded" or "Horizon is rate limiting. Try again later."                              |
| 502    | upstream_error | "Stellar network data is temporarily unavailable. Try again."                                      |
| 503    | upstream_error | "Stellar network data is temporarily unavailable. Try again."                                      |
| 504    | upstream_error | "Stellar network data is temporarily unavailable. Try again."                                      |

## References

- JSON times: [RFC 3339](https://tools.ietf.org/html/rfc3339) format (e.g., `2026-11-26T02:14:07Z`)
- camelCase: all field names follow camelCase (no snake_case)
- No nulls: arrays are always `[]` or `[items]`, never null
- Decimal strings: amounts are decimal strings, not numbers (e.g., "100.50", not 100.50)

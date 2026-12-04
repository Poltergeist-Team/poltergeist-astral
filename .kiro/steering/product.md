---
inclusion: always
---

# POLTERGEIST-ASTRAL Product Definition

## What It Is

POLTERGEIST-ASTRAL is a read-only Stellar activity engine written in Go. It fetches an account's operations from Stellar's Horizon API, normalizes them, flags suspicious patterns with rule-based detection, and returns the result as JSON in the format used by the POLTERGEIST frontend.

It works as both:
- **CLI tool**: analyze accounts and generate reports locally
- **HTTP API**: serve analysis requests from the POLTERGEIST frontend

## Core Rules

1. **Read-only**: The project never holds, accepts, or logs secret keys and never submits transactions.
2. **Testnet by default**: Mainnet only behind an explicit setting (`ASTRAL_ALLOW_MAINNET`).
3. **Minimal dependencies**: Standard library first (net/http, log/slog, flag, encoding/json). Add a dependency only when it clearly saves effort.
4. **No affiliation claims**: Do not claim affiliation with the Stellar Development Foundation. Do NOT claim participation in any Drips/Stellar Wave program.
5. **Hedged wording**: Never name or label real accounts as malicious in docs, examples, or tests. Use synthetic data and hedged language ("pattern consistent with...", "possible...").

## JSON Contract

The JSON output format is owned by the POLTERGEIST frontend repo (`app/contract.ts`). ASTRAL must conform to that contract exactly. See docs/CONTRACT.md for details (reference only; source of truth is frontend repo).

## Related Projects

- **POLTERGEIST Frontend**: The browser-based visualization and analysis UI that consumes ASTRAL's JSON output.
- **Stellar Horizon**: The public REST API providing account operation history.

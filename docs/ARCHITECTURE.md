# POLTERGEIST-ASTRAL Architecture

## System Overview

```
┌──────────────┐
│  CLI / HTTP  │  User interface
└──────┬───────┘
       │
┌──────▼────────────────────────────┐
│   ASTRAL Analysis Engine           │
├────────────────────────────────────┤
│                                    │
│  ┌─────────────────────────────┐   │
│  │  Horizon HTTP Client        │   │  Fetches account operations
│  │  (internal/horizon)         │   │
│  └────────────┬────────────────┘   │
│               │                    │
│  ┌────────────▼────────────────┐   │
│  │  Operation Normalizer       │   │  Transforms to common format
│  │  (internal/normalize)       │   │
│  └────────────┬────────────────┘   │
│               │                    │
│  ┌────────────▼────────────────┐   │
│  │  Detection Rules Engine     │   │  Applies heuristics
│  │  (internal/rules)           │   │
│  └────────────┬────────────────┘   │
│               │                    │
│  ┌────────────▼────────────────┐   │
│  │  Result Builder             │   │  Formats output
│  │  (internal/result)          │   │
│  └────────────┬────────────────┘   │
│               │                    │
└───────────────┼────────────────────┘
                │
        ┌───────▼────────┐
        │  JSON Output   │  Matches POLTERGEIST contract
        │  (api/server)  │
        └────────────────┘
                │
        ┌───────▼────────────┐
        │  POLTERGEIST       │
        │  Frontend          │
        └────────────────────┘
```

## Component Descriptions

### CLI (cmd/astral)

- Entry point for command-line usage
- Commands: `version`, `serve`, `analyze`, `batch`
- Parses flags and delegates to packages
- Outputs summary tables or JSON

### Configuration (internal/config)

- Loads environment variables
- Validates configuration at startup
- Returns clear errors for invalid values
- No runtime state changes

### Horizon Client (internal/horizon)

- Fetches account operations from Stellar's public Horizon API
- Handles pagination (up to 1000 operations)
- Implements retry logic for 5xx errors (up to 2 retries with backoff)
- Respects configured timeouts
- Read-only: no transactions submitted
- Typed errors: NotFound, RateLimit, Upstream

### Operation Normalizer (internal/normalize)

- Transforms Horizon operations into common event format
- Handles: payment, create_account, path_payment operations
- Normalizes timestamps and account identifiers
- Maintains operation metadata for rule evaluation
- Events sorted ascending by time

### Detection Rules (internal/rules)

- Applies 5 heuristic-based rules to detect suspicious patterns
- Rules: payment_burst, dusting, account_fanout, round_trip, large_transfer
- Each rule returns matches with severity, observed/threshold values, and time range
- Rules are independent and composable
- Returns findings sorted by severity then start time

### Result Builder (internal/result)

- Formats analysis results as JSON matching POLTERGEIST contract
- Includes: source metadata, summary stats, findings with narratives, graph, timeline, activity
- Narratives use hedged language ("pattern consistent with...", "possible...")
- Evidence limited to first 8 events per finding
- Graph: max 60 nodes (flagged + neighbors + busiest)
- Activity: auto-selects bucket size from [1m, 5m, 15m, 1h, 6h, 24h]
- Validates all output: no nulls, sequential finding IDs, proper time formats

### HTTP API (internal/api)

- Runs the HTTP server
- Endpoints: `/healthz`, `/analyze` (POST), `/demo/stellar_demo` (GET), `/rules/config` (GET)
- Middleware: request ID, structured logging (slog), CORS, security headers, panic recovery, body limit (16KB)
- Error responses: consistent JSON shape `{"detail":"message"}`
- Per-IP rate limiting (configurable RPS)
- In-memory result caching (configurable TTL)
- Never logs request/response bodies
- Graceful shutdown on SIGINT/SIGTERM

### Demo Data (internal/demo)

- Provides synthetic demonstration data with deterministic account generation
- Includes examples: 20 dust payments, 35 payment burst events, 6 round-trip pairs
- Used for testing and development
- Never uses real Stellar accounts
- Runs through full analysis pipeline

## Data Flow

1. **Input**: User requests analysis via CLI or HTTP API
2. **Fetch**: Horizon client retrieves account operations
3. **Normalize**: Operations transformed to common event format
4. **Analyze**: Rules engine evaluates events, produces findings
5. **Format**: Result builder creates JSON output
6. **Return**: JSON sent to CLI/HTTP client or frontend

## Design Principles

- **Separation of Concerns**: Each package has one responsibility
- **Read-Only**: No transaction submission or credential handling
- **Stateless**: No persistent state between requests
- **Testable**: Table-driven tests, dependency injection, no globals
- **Observable**: Structured logging, request IDs, metrics-ready
- **Safe**: Input validation, bounded operations, graceful degradation

## Timing & Concurrency

- **HTTP Server**: Handles multiple concurrent requests
- **Context**: All I/O operations respect context deadlines
- **Timeouts**: Enforced per external API call
- **Rate Limiting**: Per-client-IP throttling in middleware
- **Caching**: Analysis results cached for configurable TTL

## Error Handling

- Errors wrapped with context using `fmt.Errorf(...%w...)`
- Clear, actionable error messages
- HTTP errors use consistent JSON shape: `{"detail":"message"}`
- Logs include error context (request ID, operation, etc.)

## Security

- **No secrets**: Configuration, never credentials
- **Input validation**: All boundaries validated
- **CORS**: Restricted to configured origins
- **Headers**: Security headers on all responses
- **Logging**: Structured, never logs request bodies or secrets

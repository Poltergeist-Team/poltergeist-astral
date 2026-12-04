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
- Subcommands: `version`, `serve`, `analyze` (stub)
- Parses flags and delegates to packages

### Configuration (internal/config)
- Loads environment variables
- Validates configuration at startup
- Returns clear errors for invalid values
- No runtime state changes

### Horizon Client (internal/horizon)
- **Status**: Coming next
- Fetches account operations from Stellar's public Horizon API
- Handles pagination and rate limits
- Respects configured timeouts
- Read-only: no transactions submitted

### Operation Normalizer (internal/normalize)
- **Status**: Coming next
- Transforms Horizon operations into a common event format
- Handles all operation types (payment, trust, offer, etc.)
- Normalizes timestamps and account identifiers
- Maintains operation metadata for rule evaluation

### Detection Rules (internal/rules)
- **Status**: Coming next
- Applies heuristic-based rules to detect suspicious patterns
- Each rule scores or flags operations
- Rules are independent and composable
- Returns findings with confidence and reasoning

### Result Builder (internal/result)
- **Status**: Coming next
- Formats analysis results as JSON
- Conforms to POLTERGEIST frontend contract
- Includes summaries, findings, and narratives
- Maintains compatibility with frontend expectations

### HTTP API (internal/api)
- Runs the HTTP server
- Implements `/healthz` endpoint (live; more coming)
- Middleware: request ID, logging, CORS, security headers, panic recovery, body limit
- Error responses: consistent JSON shape
- Graceful shutdown on SIGINT/SIGTERM

### Demo Data (internal/demo)
- **Status**: Coming next
- Provides synthetic demonstration data
- Used for testing and development
- Never uses real Stellar accounts
- Examples include port scans, brute force, data exfiltration patterns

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

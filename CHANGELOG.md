# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-05

### Added

**Core Engine**
- Horizon client with pagination, retry logic, and typed errors (NotFound, RateLimit, Upstream)
- Address validation with strkey checksum verification (CRC16-XModem)
- Operation normalization: transforms raw Horizon operations into structured events
- Rules engine with 5 detection rules:
  - `payment_burst`: ≥30 payments from one source in 5 minutes (medium severity)
  - `dusting`: ≤0.001 XLM sent to ≥20 recipients in 1 hour (high severity)
  - `account_fanout`: ≥10 account creations in 1 hour (high severity)
  - `round_trip`: ≥5 payments each direction between a pair in 1 hour (low severity)
  - `large_transfer`: >10x median amount, ≥1000 units (medium severity)
- Result builder: constructs full analysis JSON with findings, graph, timeline, activity buckets
- In-memory TTL cache for analysis results

**API & CLI**
- HTTP server with endpoints:
  - `POST /analyze` - analyze a Stellar account
  - `GET /demo/stellar_demo` - synthetic demo data (no network access)
  - `GET /healthz` - health check
  - `GET /rules/config` - current rule configuration
- CLI commands:
  - `astral analyze <account>` - analyze single account with summary or JSON output
  - `astral batch --input FILE` - batch analyze multiple accounts from file
  - `astral serve` - start HTTP server
  - `astral version` - show version (injected at build time)
- Request ID generation and structured logging (slog, JSON format)
- CORS middleware with configurable origins
- Security headers (X-Content-Type-Options, X-Frame-Options, X-XSS-Protection)
- Per-IP rate limiting (configurable RPS)
- Panic recovery middleware
- Request body size limiting (16 KB max)

**Safety & Security**
- Secret key rejection: inputs starting with 'S' are rejected with safe error message, never echoed or logged
- Mainnet protection: requires explicit `ASTRAL_ALLOW_MAINNET=true` environment variable
- Request/response bodies never logged
- All examples use synthetic accounts
- Hedged narrative language in findings ("pattern consistent with...", "possible...")

**Configuration**
- Environment-based configuration with sensible defaults
- Configurable Horizon URLs for testnet and mainnet
- Tunable detection rule thresholds
- HTTP timeout, cache TTL, rate limits all configurable

**Documentation**
- Comprehensive README with usage examples
- CONTRACT.md: JSON schema and field-by-field documentation
- RULES.md: Detection rule details with thresholds and false-positive notes
- ARCHITECTURE.md: System design and data flow
- API.md: HTTP endpoint documentation
- DEPLOYMENT.md: Deployment guide

**Testing**
- 50+ test cases across all packages
- All tests offline using httptest mock servers
- Table-driven tests for rules engine
- Integration tests for HTTP endpoints
- Secret key rejection tests
- Mainnet blocking tests
- golangci-lint passes with zero errors

**Development**
- Standard Go project layout (cmd/, internal/, docs/)
- Dev Container configuration for GitHub Codespaces
- CI workflow with linting and testing
- Makefile for common tasks
- No external dependencies beyond stdlib

### Build

Build with version injection:
```bash
go build -ldflags="-X main.Version=0.1.0" -o astral ./cmd/astral
```

[0.1.0]: https://github.com/Poltergeist-Team/poltergeist-astral/releases/tag/v0.1.0

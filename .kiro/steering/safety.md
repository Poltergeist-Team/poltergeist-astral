---
inclusion: always
---

# POLTERGEIST-ASTRAL Safety & Ethics

## Read-Only Principle

The application is strictly read-only:
- Never accepts secret keys, seed phrases, or private keys from users.
- Never submits transactions to Stellar or any other network.
- Never stores credentials, tokens, or sensitive authentication material.
- All data flows are unidirectional: Horizon API → normalization → analysis → output.

## Input Validation

- Validate all inputs at the boundary (API endpoints, CLI flags, environment variables).
- Reject inputs that exceed configured limits (max operations, max body size, timeouts).
- Sanitize inputs before logging or display (never log account IDs with PII, never echo secrets).
- Use type validation and bounds checking; return clear error messages for invalid input.

## Network Boundaries

- API calls to Horizon are made over HTTPS with certificate validation.
- Request timeouts are enforced; prevent hanging connections.
- Rate limiting is applied per client IP to prevent abuse.
- CORS is restrictive; only allow listed frontend origins.

## Logging & Observability

- Log structured data with fields: timestamp, level, message, request_id, duration, status_code.
- Never log:
  - Request/response bodies (they may contain account IDs or sensitive analysis)
  - Query parameters (they may contain account IDs)
  - Custom headers
  - Secret keys, tokens, or credentials
  - Personal identifying information
- Log errors with full context (stack traces in development; sanitized in production).
- Log at appropriate levels: ERROR for failures, WARN for recoverable issues, INFO for important events, DEBUG for development.

## Hedged Wording

When describing analysis results or patterns:
- Use speculative language: "may indicate", "consistent with", "possibly", "could suggest".
- Never label real accounts as "malicious", "criminal", or "compromised" without explicit evidence.
- Use synthetic or anonymized data in examples and documentation.
- Disclose that ASTRAL's analysis is a tool, not proof; human review is required.
- Include appropriate disclaimers in output and documentation.

## Rate Limiting & Abuse Prevention

- Rate limit: 2 requests per second per client IP (configurable).
- Track rate limit state in-memory per IP; older entries expire.
- Return 429 Too Many Requests when rate limit is exceeded.
- Reject requests with oversized bodies (>16 KB).

## Context & Cancellation

- Respect context deadlines; cancel in-flight requests if context is cancelled.
- Use timeouts for all external API calls (default 10s, configurable).
- Clean up resources (HTTP connections, file handles) on cancellation or timeout.

## Testing & Verification

- Use only synthetic test data; never test against real Stellar accounts.
- Write unit tests with clear expected behavior.
- Test error cases: invalid input, network failures, timeouts, rate limiting.
- Document test data: what it represents, why it was chosen, what it tests.

## Documentation & Disclosure

- README includes "read-only" and "no secrets" in the opening.
- SECURITY.md documents the read-only principle and how to report vulnerabilities.
- Code comments explain non-obvious safety decisions (e.g., why we validate input, why we don't cache credentials).
- Changelogs and PRs discuss security implications of changes.

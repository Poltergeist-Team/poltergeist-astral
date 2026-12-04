---
inclusion: always
---

# POLTERGEIST-ASTRAL Technical Standards

## Go Conventions

### Standard Layout

Follow the [Standard Go Project Layout](https://github.com/golang-standards/project-layout):

- `cmd/astral/`: CLI entry point. Single main() that parses flags and delegates to internal packages.
- `internal/`: All implementation packages. Packages in `internal/` cannot be imported by external code, enforcing clean boundaries.
- `docs/`: Architecture, contract, rules documentation.
- `testdata/`: Fixtures and test data files.

### Package Design

- **Small, focused packages**: Each package has one clear responsibility.
- **Clear naming**: Package names are descriptive (e.g., `config`, `horizon`, `rules`, not `util` or `helper`).
- **Internal organization**: Use `internal/` for all packages except the CLI. Only expose what's necessary.
- **doc.go files**: Each package has a one-line package comment in a `doc.go` file explaining its purpose.

### Error Handling

- Always wrap errors with `%w` in `fmt.Errorf()`: `fmt.Errorf("operation failed: %w", err)`.
- Errors must be contextual and actionable.
- Never swallow errors silently; log or return them.

### Context

- Context is passed as the first parameter to all functions that perform I/O or long-running operations.
- Use `context.Background()` only in `main()` and tests.
- Respect context cancellation and timeouts.

### No Globals

- No global state, no package-level variables that hold mutable state.
- Configuration is passed explicitly or loaded once at startup.
- Logging is injected or uses a singleton logger initialized in main().

### Testing

- **Table-driven tests**: Use struct slices to define test cases.
- **Test files**: Place `*_test.go` files in the same package as the code they test.
- **Helpers**: Use `t.Helper()` for test helper functions.
- **Mocking**: Prefer interfaces and dependency injection over global mocks.

### Code Style

- Follow `gofmt` formatting (enforced by CI).
- Use `golangci-lint` with these linters: govet, errcheck, staticcheck, gofmt, revive.
- Keep the linter config modest; don't over-configure.
- Prefer readability over cleverness.

## Logging

- Use `log/slog` (Go 1.21+) for structured logging.
- Log format in production: JSON with fields: `timestamp`, `level`, `message`, `request_id`.
- Log rotation and retention: handled by the deployment environment, not the app.
- Sensitive fields are NEVER logged: request bodies, response bodies, secret keys, tokens, credentials.

## HTTP

- Use `net/http` and `net/http.ServeMux` (no external routers).
- Request IDs: generate a unique ID per request and log it; pass it in a header or context.
- Timeouts: set read/write timeouts on the server; pass context with timeout to external calls.
- CORS: implement in middleware, only allow listed origins from config.
- Security headers: `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, etc.
- Error responses: always use a consistent shape `{"detail":"message"}`.

## Configuration

- Load from environment variables with sensible defaults.
- Validate at startup; return clear errors for invalid values.
- Never read `.env` files in production code (use a tool like `direnv` locally, or systemd env for servers).
- Document all environment variables in `.env.example`.

## Dependencies

- Prefer standard library. Add a dependency only if it saves significant effort.
- Keep dependencies minimal and well-maintained.
- Pin versions in go.mod; use `go mod tidy` and `go mod verify` regularly.
- Review dependencies before adding; note in PR why it was chosen.

## Build & Release

- Use Makefile for local development (build, test, lint, run, docker-build).
- Version is injected at build time via `-ldflags="-X main.Version=..."`.
- Docker image is multi-stage and produces a small static binary.
- Release binaries: build for linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64.

## Deployment

- The app is stateless and can be scaled horizontally.
- Listening address and port are configurable.
- Graceful shutdown: listen for SIGINT/SIGTERM and close listeners before exiting.
- Health check: GET /healthz should return 200 with `{"status":"ok"}` if the app is healthy.

# POLTERGEIST-ASTRAL

A read-only Stellar activity engine: analyze account operations from the Stellar Horizon API, detect suspicious patterns with rule-based detection, and serve results to the POLTERGEIST frontend.

**This is a read-only analysis tool. It never holds, accepts, or logs secret keys and never submits transactions.**

## What It Is

POLTERGEIST-ASTRAL fetches historical operations for Stellar accounts from [Horizon](https://developers.stellar.org/api/introduction/), normalizes them into a common event format, applies detection rules to flag suspicious activity patterns, and returns the results as JSON.

It works as:
- **HTTP API**: Serves analysis requests from the POLTERGEIST frontend
- **CLI tool**: Analyze accounts and generate reports locally

## Relationship to POLTERGEIST

POLTERGEIST-ASTRAL is the analysis backend for [POLTERGEIST](https://github.com/poltergeist-app/poltergeist), a browser-based network log visualization tool. The frontend consumes ASTRAL's JSON output and renders interactive network graphs.

## Quickstart

### Build

```bash
go build -o astral ./cmd/astral
```

### Run the Server

```bash
./astral serve
```

The server listens on `http://localhost:8080` by default.

### Health Check

```bash
curl http://localhost:8080/healthz
```

Expected response:
```json
{"status":"ok"}
```

### Version

```bash
./astral version
```

## Configuration

All configuration is via environment variables. See [.env.example](.env.example) for defaults.

| Variable | Default | Description |
|----------|---------|-------------|
| `ASTRAL_ADDR` | `:8080` | HTTP listen address |
| `ASTRAL_HORIZON_TESTNET_URL` | `https://horizon-testnet.stellar.org` | Testnet Horizon URL |
| `ASTRAL_HORIZON_MAINNET_URL` | `https://horizon.stellar.org` | Mainnet Horizon URL |
| `ASTRAL_ALLOW_MAINNET` | `false` | Allow mainnet analysis (default safe: testnet only) |
| `ASTRAL_CORS_ORIGINS` | `http://localhost:5173` | Comma-separated CORS allowed origins |
| `ASTRAL_MAX_OPS` | `1000` | Max operations to fetch per request (1-1000) |
| `ASTRAL_HTTP_TIMEOUT` | `10s` | Timeout for external HTTP calls |
| `ASTRAL_CACHE_TTL` | `60s` | Cache TTL for analysis results |
| `ASTRAL_RATE_LIMIT_RPS` | `2` | Rate limit: requests per second per IP |

## Planned Features

The following features are coming next and marked with status in their respective packages:

- **Horizon Integration** (`internal/horizon`): Fetch account operations from Horizon API
- **Operation Normalization** (`internal/normalize`): Transform Horizon operations into normalized events
- **Detection Rules** (`internal/rules`): Apply rule-based detection for suspicious patterns
- **Result Builder** (`internal/result`): Format and return analysis results matching the POLTERGEIST contract
- **Demo Mode** (`internal/demo`): Synthetic demonstration data for testing
- **CLI Analyze** (`cmd/astral analyze`): Analyze accounts from the command line

## API (Coming Next)

Endpoints will be documented as they are implemented. Currently available:

- `GET /healthz` — Health check

## Safety & Ethics

### Read-Only

This project is strictly **read-only**:
- Never accepts secret keys, seed phrases, or private keys from users
- Never submits transactions to Stellar or any network
- Never stores credentials or sensitive authentication material
- All data flows unidirectionally: Horizon → analysis → output

### Hedged Wording

When describing analysis results, we use speculative language:
- "May indicate", "consistent with", "possibly", "could suggest"
- Never label real accounts as "malicious", "criminal", or "compromised" without explicit evidence
- Use synthetic or anonymized data in examples and documentation

### Not Affiliated

POLTERGEIST-ASTRAL is **independent and not affiliated with the Stellar Development Foundation**. It is an open-source community project.

## Project Layout

```
cmd/astral/              CLI entry point
internal/config/         Configuration loading and validation
internal/horizon/        Horizon API client (coming)
internal/normalize/      Operation normalization (coming)
internal/rules/          Detection rules (coming)
internal/result/         Output types and builders (coming)
internal/api/            HTTP server and middleware
internal/demo/           Synthetic test data (coming)
docs/                    Architecture, contract, rules documentation
testdata/                Test fixtures
```

## Development

### Setup

1. Clone the repo
2. `make build` to build the binary
3. `make test` to run tests
4. `make lint` to run linters
5. `make run` to build and run the server

### Testing

```bash
make test
```

Generates coverage report at `coverage.html`.

### Linting

```bash
make lint
```

Runs `go vet`, `gofmt`, and `golangci-lint`.

## Contributing

We welcome contributions. Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT License. See [LICENSE](LICENSE) for details.

© 2026 poltergeist-astral contributors

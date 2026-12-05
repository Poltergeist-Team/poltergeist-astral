# poltergeist-astral

**A read-only Stellar activity engine.** Give it a Stellar account, and it fetches the account's recent operations from Horizon, flags suspicious-looking patterns with transparent rules, and returns a structured JSON investigation: findings, an account graph, a timeline and a plain-language story for each finding.

![CI](https://github.com/Poltergeist-Team/poltergeist-astral/actions/workflows/ci.yml/badge.svg)
![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)

> **Read-only by design.** This project never holds, accepts or logs secret keys, and it never submits transactions. It only reads public ledger data.

![POLTERGEIST](./public/images/poltergeist-logo.png)

---

## Why this exists

Everything on Stellar is public, but raw operations are hard to read. A single account can have thousands of payments, account creations and path payments, and patterns such as a burst of micro-payments to many strangers are easy to miss in a list.

`poltergeist-astral` turns that list into something you can reason about:

- **Findings** from simple, documented, tunable rules (no black-box model).
- **A graph** of who interacted with whom.
- **A timeline** so you can replay how the activity unfolded.
- **A hedged narrative** per finding that states only facts present in the evidence.

It is meant for developers, analysts, anyone who runs a service on Stellar and wants a quick, explainable look at an account's behaviour.

## How it fits with POLTERGEIST

[POLTERGEIST](https://github.com/Poltergeist-Team/poltergeist) is a browser-based investigation tool (dashboard, interactive graph, replay and printable report) that already analyses network logs. `poltergeist-astral` is the engine that gives it Stellar data:

```
POLTERGEIST (browser)  ──POST /analyze──►  poltergeist-astral  ──►  Stellar Horizon
        ▲                                         │
        └────────── AnalysisResult JSON ◄─────────┘
```

The two projects are independent. You can run `poltergeist-astral` alone from the command line, or point the POLTERGEIST frontend at it.

## Detection rules

All thresholds are configurable. Findings are _indicators_, not accusations.

| Rule             | What it detects                                  | Default threshold                  | Severity |
| ---------------- | ------------------------------------------------ | ---------------------------------- | -------- |
| `payment_burst`  | Many payments from one account in a short window | 30 or more in 5 minutes            | medium   |
| `dusting`        | Many tiny payments to many different recipients  | ≤0.001 to 20+ recipients in 1 hour | high     |
| `account_fanout` | One funder creating many new accounts            | 10 or more in 1 hour               | high     |
| `round_trip`     | Repeated payments back and forth between a pair  | 5 or more each way in 1 hour       | low      |
| `large_transfer` | A payment far above the account's own norm       | >10x median, ≥1000 units           | medium   |

## Usage

### CLI

```bash
# Analyze a Stellar account
./astral analyze GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL2LI --network testnet --format summary

# Batch analyze multiple accounts from a file
./astral batch --input accounts.txt --output results.json --network testnet

# Start the HTTP server
./astral serve
```

### HTTP API

```bash
# Analyze a specific account
curl -X POST http://localhost:8080/analyze \
  -H 'Content-Type: application/json' \
  -d '{"account":"GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL2LI","network":"testnet"}'

# Get synthetic demo data (no network access needed)
curl http://localhost:8080/demo/stellar_demo

# Health check
curl http://localhost:8080/healthz
```

## Try it

Here's what the demo endpoint returns (trimmed for readability):

```json
{
  "scenario": "stellar_demo",
  "source": {
    "kind": "stellar",
    "network": "testnet",
    "account": "GAEBAGBAFAYDQQCIKBMGA2DQPCAIREEYUCULBOGAZDINRYHI6D4QCCIR",
    "scannedOperations": 95,
    "truncated": false
  },
  "summary": {
    "totalEvents": 95,
    "flaggedEvents": 83,
    "uniqueIps": 24,
    "severity": {
      "high": 2,
      "medium": 2,
      "low": 1
    }
  },
  "findings": [
    {
      "id": "f1",
      "rule": "dusting",
      "severity": "high",
      "observed": 20,
      "threshold": 20,
      "narrative": "Pattern consistent with dust attacks or low-value distribution campaigns. Account sent small-value payments (≤0.001 units) to 20 distinct recipients within a 1-hour period.",
      "evidence": [ "... first 8 events ..." ]
    }
  ],
  "graph": { "... nodes and edges ..." },
  "timeline": [ "... chronological events ..." ],
  "activity": [ "... bucketed counts ..." ]
}
```

## Quickstart

You need Go 1.23+ (see `go.mod`).

```bash
git clone https://github.com/Poltergeist-Team/poltergeist-astral.git
cd poltergeist-astral

# Build with version info
go build -ldflags="-X main.Version=0.1.0" -o astral ./cmd/astral

# Check version
./astral version

# Start the server
./astral serve
```

In another terminal:

```bash
# Health check
curl http://localhost:8080/healthz
# {"status":"ok"}

# Try the demo
curl http://localhost:8080/demo/stellar_demo | jq '.summary'
```

Don't want to install Go? Open the repository in a Dev Container or GitHub Codespaces (see [Development](#development)).

## API Documentation

The HTTP API is fully documented in [OpenAPI 3.0 format](docs/openapi.yaml). You can:

- View it in [Swagger Editor](https://editor.swagger.io/) (paste the YAML)
- Generate client SDKs with [OpenAPI Generator](https://openapi-generator.tech/)
- Validate it locally: `npx @redocly/cli lint docs/openapi.yaml`

Quick API reference is also available in [docs/API.md](docs/API.md).

## Configuration

Everything is configured through environment variables. Copy `.env.example` to get started.

| Variable                     | Default                               | Description                                      |
| ---------------------------- | ------------------------------------- | ------------------------------------------------ |
| `ASTRAL_ADDR`                | `:8080`                               | HTTP listen address                              |
| `ASTRAL_HORIZON_TESTNET_URL` | `https://horizon-testnet.stellar.org` | Testnet Horizon URL                              |
| `ASTRAL_HORIZON_MAINNET_URL` | `https://horizon.stellar.org`         | Mainnet Horizon URL                              |
| `ASTRAL_ALLOW_MAINNET`       | `false`                               | Allow mainnet analysis (testnet only by default) |
| `ASTRAL_CORS_ORIGINS`        | `http://localhost:5173`               | Comma-separated allowed origins                  |
| `ASTRAL_MAX_OPS`             | `1000`                                | Maximum operations fetched per request (1-1000)  |
| `ASTRAL_HTTP_TIMEOUT`        | `10s`                                 | Timeout for outgoing HTTP calls                  |
| `ASTRAL_CACHE_TTL`           | `60s`                                 | How long results are cached                      |
| `ASTRAL_RATE_LIMIT_RPS`      | `2`                                   | Requests per second allowed per client IP        |

## Safety and ethics

- **Read-only.** No secret keys, seed phrases or private keys are ever accepted, stored or logged. If a secret-looking key is entered, it is rejected and never echoed. No transactions are ever submitted.
- **Testnet by default.** Mainnet analysis must be switched on explicitly.
- **Bounded.** Each request scans at most 1,000 operations and is rate limited.
- **Hedged wording.** Output says "consistent with" or "possible", never that an account _is_ malicious. Patterns are not proof of wrongdoing, and there are legitimate reasons for most of them.
- **Synthetic examples.** Docs, tests and demos use generated accounts, never real ones.
- **Independent.** This is a community project. It is not affiliated with or endorsed by the Stellar Development Foundation.

## Roadmap

See [open issues](https://github.com/Poltergeist-Team/poltergeist-astral/issues) for planned features and improvements. Issues labelled [`good first issue`](https://github.com/Poltergeist-Team/poltergeist-astral/labels/good%20first%20issue) are great starting points for new contributors.

Future enhancements:

- Soroban smart contract activity analysis
- Additional detection rules (community proposals welcome)
- Performance optimization for high-volume accounts
- Extended metrics and observability

## Project layout

```
cmd/astral/          CLI entry point (analyze, batch, serve commands)
internal/config/     Configuration loading and validation
internal/api/        HTTP server and middleware
internal/horizon/    Horizon client with pagination and retries
internal/normalize/  Operations -> events transformation
internal/rules/      Detection rules (5 implemented)
internal/result/     Output types and builder
internal/analyzer/   Analysis orchestration with caching
internal/demo/       Synthetic demo data generator
internal/stellar/    Address validation
internal/metrics/    Analysis metrics
docs/                Architecture, contract, rules, deployment guides
testdata/            Test fixtures
```

## Development

```bash
make build     # build the binary
make test      # run tests
make lint      # run linters
make run       # build and run the server
```

**No local Go install?** Open the repo in GitHub Codespaces or any Dev Container: the `.devcontainer` folder provides Go and the tools above.

## Contributing

Contributions are welcome. Read [CONTRIBUTING.md](CONTRIBUTING.md) and look for issues labelled `good first issue`. New detection ideas are especially useful: open a _new rule proposal_ issue with the pattern, a suggested threshold and the false-positive risks.

Please report security problems privately, as described in [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE).

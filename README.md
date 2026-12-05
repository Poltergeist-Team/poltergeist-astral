# poltergeist-astral

**A read-only Stellar activity engine.** Give it a Stellar account, and it fetches the account's recent operations from Horizon, flags suspicious-looking patterns with transparent rules, and returns a structured JSON investigation: findings, an account graph, a timeline and a plain-language story for each finding.

![CI](https://github.com/Poltergeist-Team/poltergeist-astral/actions/workflows/ci.yml/badge.svg)
![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)

> **Status: early development.** The server scaffold, configuration and CI are in place. The Horizon client, detection rules and analysis API are being built next. See the [roadmap](#roadmap). Nothing below marked _planned_ works yet.

> **Read-only by design.** This project never holds, accepts or logs secret keys, and it never submits transactions. It only reads public ledger data.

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

## What it will do (planned)

### Detection rules

All thresholds are defaults and will be configurable. Findings are _indicators_, not accusations.

| Rule             | Idea                                             | Planned default                 |
| ---------------- | ------------------------------------------------ | ------------------------------- |
| `payment_burst`  | Many payments from one account in a short window | 30 or more in 5 minutes         |
| `dusting`        | Many tiny payments to many different recipients  | 20 or more recipients in 1 hour |
| `account_fanout` | One funder creating many new accounts            | 10 or more in 1 hour            |
| `round_trip`     | Repeated payments back and forth between a pair  | 5 or more each way in 1 hour    |
| `large_transfer` | A payment far above the account's own norm       | more than 10x its median        |

### Planned usage

```bash
# CLI (planned)
astral analyze G... --network testnet --format summary

# HTTP API (planned)
curl -X POST http://localhost:8080/analyze \
  -H 'Content-Type: application/json' \
  -d '{"account":"G...","network":"testnet"}'

# Synthetic demo, no network access needed (planned)
curl http://localhost:8080/demo/stellar_demo
```

## Quickstart (what works today)

You need Go (the version in `go.mod`).

```bash
git clone https://github.com/Poltergeist-Team/poltergeist-astral.git
cd poltergeist-astral

go build -o astral ./cmd/astral
./astral version
./astral serve
```

In another terminal:

```bash
curl http://localhost:8080/healthz
# {"status":"ok"}
```

Don't want to install Go? Open the repository in a Dev Container or GitHub Codespaces (see [Development](#development)).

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

- [x] Project scaffold, configuration, health endpoint, CI
- [ ] Horizon client with pagination, retries and typed errors
- [ ] Account address validation (including secret-key rejection)
- [ ] Operation normalization
- [ ] Detection rules and tests
- [ ] Result builder matching the POLTERGEIST contract
- [ ] `analyze` command and `POST /analyze`
- [ ] Synthetic demo scenario
- [ ] Soroban contract activity (later)

## Project layout

```
cmd/astral/          CLI entry point
internal/config/     Configuration loading and validation
internal/api/        HTTP server and middleware
internal/horizon/    Horizon client            (planned)
internal/normalize/  Operations -> events      (planned)
internal/rules/      Detection rules           (planned)
internal/result/     Output types and builder  (planned)
internal/demo/       Synthetic demo data       (planned)
docs/                Architecture, contract, rules, labels
testdata/            Fixtures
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

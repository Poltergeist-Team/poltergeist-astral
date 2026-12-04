# Implementation Plan: POLTERGEIST-ASTRAL Engine MVP

**Objective**: Implement the complete analysis pipeline from Horizon API fetch through rule detection, result building, and CLI/API exposure.

**Key Decisions Made During Exploration**:
1. **No external SDK for Stellar/strkey**: `github.com/stellar/go/strkey` is not in go.mod and not needed; implement CRC16-XModem + base32 decode manually in `internal/stellar` for public key validation (small, inline code, no dependency burden).
2. **Synthetic test addresses**: Generate valid G... addresses deterministically in tests by encoding fixed 32-byte seeds with version byte (0x30 = 6<<3) and CRC16-XModem checksum, then base32 encoding.
3. **Build & test commands**: `make build`, `make test`, `make lint` per Makefile; go 1.23 with no external dependencies in go.mod.
4. **Existing files preserved**: `internal/api/server.go`, `internal/api/server_test.go`, `internal/config/config.go`, `cmd/astral/main.go` structure must not break; new handlers registered in `server.New()` mux.
5. **Demo scenario**: Deterministic synthetic operations with fixed seeds that trigger dusting, payment_burst, and round_trip rules; scenario field set to "stellar_demo".
6. **Activity bucketing**: Smallest bucket from [1m, 5m, 15m, 1h, 6h, 24h] yielding <= 240 buckets; contiguous with zeros; flagged = count of events in any match.

---

## Implementation Order (Dependencies First)

- [ ] 1. **internal/stellar: Address validation**
  - Files to create:
    - `internal/stellar/validate.go` — ValidateAccount(s string) error; rejects "S...", "M...", invalid checksum; uses error messages exactly as specified
    - `internal/stellar/validate_test.go` — table-driven tests: valid G addresses, secret key detection (no echo), muxed, invalid checksum, length mismatch; test helpers generateTestAddress(seed []byte) string
    - `internal/stellar/doc.go` — package comment
  - Implementation notes:
    - CRC16-XModem: seed byte 0x30 (version 6<<3) + 32-byte payload + 2-byte CRC in little-endian; base32 encode result with no padding; total 56 chars
    - Base32 alphabet: standard RFC 4648 (A-Z, 2-7)
    - ValidateAccount checks: starts with "G", length 56, valid base32, correct CRC16
  - Verify: `go test -race -cover ./internal/stellar` — all tests pass, no external deps

- [ ] 2. **internal/horizon: Horizon API client**
  - Files to create:
    - `internal/horizon/types.go` — Operation struct with JSON tags for id, type, created_at, transaction_hash, transaction_successful, source_account, and operation-specific fields (from, to, funder, account, starting_balance, asset_type, asset_code, asset_issuer, amount)
    - `internal/horizon/errors.go` — ErrNotFound, ErrRateLimited (with RetryAfter field), ErrUpstream error types with error() methods and constructors
    - `internal/horizon/client.go` — FetchOperations(ctx context.Context, baseURL, account string, maxOps int) ([]Operation, scanned int, truncated bool, error); pagination logic; User-Agent "poltergeist-astral/<version>"; per-request timeout from context; retry logic (2 retries on 5xx/network with 100ms, 200ms backoff); includes_failed=true in query
    - `internal/horizon/client_test.go` — table-driven tests with httptest: pagination across 3 pages (600 ops total), truncation flag, 404, 429 with Retry-After, 500-then-success retry, context cancellation, malformed JSON; at least 8 test cases
    - `internal/horizon/doc.go` — package comment
  - Implementation notes:
    - MaxOps hard cap 1000 (at most 5 pages of 200)
    - Follow _links.next.href to pagination; stop when no next link or maxOps reached
    - Unknown operation types kept as Operation with Type="other", source_account and created_at only
    - Respect context.Deadline() for per-request timeout; cancel in-flight requests if context cancelled
    - Version injected at build time; use "dev" as default if not set (passed to client or read from main.Version via init)
  - Verify: `go test -race -cover ./internal/horizon` — all tests pass, pagination, retries, errors, context handled

- [ ] 3. **internal/normalize: Operation normalization**
  - Files to create:
    - `internal/normalize/types.go` — Event struct with fields: Time time.Time, Src, Dst, Action, Asset, Amount, Status, TxHash (all strings except Time); JSON tags camelCase
    - `internal/normalize/normalize.go` — Normalize(ops []horizon.Operation) []Event; mapping rules: payment→src/dst/amount/asset, create_account→src=funder/dst=account, path_payment→from/to; sort ascending by Time; status "ok" or "failed"
    - `internal/normalize/normalize_test.go` — table-driven tests: payment native and non-native, create_account, path_payment_strict_send, path_payment_strict_receive, failed transaction, mixed types, empty input, sorting
    - `internal/normalize/doc.go` — package comment
  - Implementation notes:
    - Asset format: "XLM" for native (asset_type "native"), else "CODE:ISSUER"
    - Amount preserved as decimal string (from Horizon); no parsing/conversion
    - Only payment, create_account, path_payment_strict_send, path_payment_strict_receive produce events; other types skipped
    - Time taken from created_at (ISO 8601 string from Horizon, parse to time.Time)
    - Status: "ok" if transaction_successful true, "failed" if false
  - Verify: `go test -race -cover ./internal/normalize` — all test cases pass, sorting verified, asset format correct

- [ ] 4. **internal/rules: Detection rules engine**
  - Files to create:
    - `internal/rules/types.go` — Match struct: RuleID, Severity, Accounts []string, Observed, Threshold float64, Start, End time.Time, Events []Event, Reason string
    - `internal/rules/config.go` — Config struct with all thresholds (PaymentBurstWindow, PaymentBurstMin, DustingAmountMax, DustingRecipientMin, DustingWindow, FanoutMin, FanoutWindow, RoundTripMin, RoundTripWindow, LargeTransferMultiplier, LargeTransferMinPayments, LargeTransferMinAmount); NewDefaultConfig() constructor
    - `internal/rules/engine.go` — Rule interface (ID() string, Evaluate(events []Event) []Match); concrete rules: PaymentBurst, Dusting, AccountFanout, RoundTrip, LargeTransfer; Evaluate(cfg *Config, events []Event) []Match wrapper that runs all rules and returns sorted results (by RuleID then Start time)
    - `internal/rules/engine_test.go` — table-driven tests per rule: below threshold, at threshold, above threshold, boundary conditions (window edge), multiple sources, overlapping windows, empty input; at least 5 test cases per rule; verify deterministic output order
    - `internal/rules/doc.go` — package comment
  - Implementation notes:
    - **payment_burst** (medium): count payment/path_payment events per source in sliding 5-min windows; if any window >= 30, match with observed = max count
    - **dusting** (high): filter payments amount <= 0.001 by source; for each source, count distinct dst within 1 hour windows; if any window >= 20 recipients, match
    - **account_fanout** (high): count create_account events by funder within 1-hour windows; if any window >= 10, match
    - **round_trip** (low): for each pair (A, B), count A→B payments and B→A payments within 1-hour windows; if both >= 5 in same window, match; observed = min of counts
    - **large_transfer** (medium): for each source with >= 10 payments, compute median amount; find any payment > 10x median AND >= 1000 units; match with observed = amount, threshold = 10x median
    - Sliding windows implemented via iteration; deterministic order guaranteed by sorting before returning
    - Accounts field in Match: list of unique account IDs involved (sources + destinations)
  - Verify: `go test -race -cover ./internal/rules` — all rules tested, thresholds enforced, windows calculated correctly, order deterministic

- [ ] 5. **internal/result: Result types and builder**
  - Files to create:
    - `internal/result/types.go` — Full AnalysisResult struct and nested types (Source, Summary, Finding, Evidence, Node, Edge, TimelineEntry, ActivityBucket) with JSON tags (camelCase, times ISO 8601 format "2006-01-02T15:04:05Z")
    - `internal/result/builder.go` — Build(scenario string, network string, account string, ops []normalize.Event, matches []rules.Match, cfg *config.Config) AnalysisResult; implements all builder rules: finding sort, evidence cap, graph construction, timeline, activity bucketing, narratives
    - `internal/result/validate.go` — Validate(result AnalysisResult) error; checks edges reference nodes, firstSeen in range, timeline sorted/no gaps, counts consistent, evidence <= 8, unique ids, no nil fields when marshalled
    - `internal/result/builder_test.go` — table-driven tests for Build(): empty input, single finding, multiple findings, graph node cap, edge filtering, activity bucketing; validate golden JSON files
    - `internal/result/doc.go` — package comment
    - `testdata/golden/demo_stellar.json` — example demo result (create during demo.go implementation)
  - Implementation notes:
    - JSON types: all fields must conform exactly to CONTRACT.md field names and types (see AnalysisResult struct definition in original task)
    - Times: ISO 8601 UTC, format "2006-01-02T15:04:05Z"
    - Finding IDs: "f1", "f2", ... in order
    - Evidence: first 8 events from match; evidenceTotal = len(match.Events)
    - Narrative: 2-4 sentences, hedged language ("pattern consistent with", "possibly", "could suggest"), times as HH:MM UTC, accounts shortened first4...last4 chars; NO "attacker", "scam", "confirmed"
    - Graph nodes: cap at 60 — keep all flagged, then direct neighbors of flagged, then busiest others (by edge count)
    - Graph edges: directed, one per (src, dst) pair; count = number of events; flagged if pair in any match; firstSeen = earliest event time for that edge
    - Timeline: entries for flagged node first appearances (src or dst) + finding starts; sorted by t (ties by findingId)
    - Activity bucketing: choose bucket [1m, 5m, 15m, 1h, 6h, 24h] yielding <= 240 buckets; contiguous with zeros; normal/flagged counts per bucket
    - Validate checks: all builder rules above, fields present, types correct, consistency
  - Verify: `go test -race -cover ./internal/result` — all tests pass, Validate rejects malformed results, golden JSON tests pass

- [ ] 6. **internal/demo: Demonstration data**
  - Files to create:
    - `internal/demo/demo.go` — GenerateDemo() result.AnalysisResult; creates synthetic operations triggering dusting, payment_burst, round_trip; deterministic seeds; accounts generated via TestAddress helpers from stellar package; calls full pipeline (horizon ops → normalize → rules → build)
    - `internal/demo/demo_test.go` — tests: GenerateDemo() result passes Validate(), expected rules fire (dusting, payment_burst, round_trip present), result.Scenario == "stellar_demo", account IDs start with "G"
    - `internal/demo/doc.go` — package comment
  - Implementation notes:
    - Scenario set to "stellar_demo"
    - Network set to "testnet"
    - Use deterministic seeds to generate 5-6 synthetic accounts (via stellar.TestAddress helpers)
    - Create synthetic normalize.Event objects to trigger rules: dusting (1 source → 20+ recipients, amounts 0.0001), payment_burst (1 source → 30+ payments in 5 min), round_trip (2 accounts ping-ponging 5+ each)
    - Times: use fixed start time, increment within windows to trigger rules
    - Call result.Build() on the synthetic events with matches from rules.Evaluate()
  - Verify: `go test -race -cover ./internal/demo` — GenerateDemo() produces valid result, expected rules fire, Scenario correct

- [ ] 7. **internal/analyzer: Analysis pipeline**
  - Files to create:
    - `internal/analyzer/analyzer.go` — Analyze(ctx context.Context, cfg *config.Config, network, account string, maxOps int) (result.AnalysisResult, error); steps: ValidateAccount → FetchOperations → Normalize → ApplyRules → BuildResult; with in-memory TTL cache keyed by "network:account" (use sync.Map + expiry check); Horizon URL selected based on network; wrap errors with context
    - `internal/analyzer/analyzer_test.go` — table-driven tests with httptest Horizon server: valid account with operations, rate limit, 404, timeout, cache hit/miss, mainnet refusal (AllowMainnet=false), caching TTL expiration
    - `internal/analyzer/cache.go` — Cache type wrapping sync.Map with TTL; Get(key string) (value, ok bool), Set(key string, value interface{}, ttl time.Duration), Cleanup() to remove expired entries
    - `internal/analyzer/doc.go` — package comment
  - Implementation notes:
    - Cache keyed by "testnet:GABC..." or "mainnet:GABC..."
    - GetOperations returns ([]horizon.Operation, truncated bool, scanned int, error); respects maxOps
    - Normalize returns []Event
    - ApplyRules calls rules.Evaluate() with default config
    - BuildResult calls result.Build() with scenario "stellar_account"
    - Error wrapping: each step wraps errors with context
  - Verify: `go test -race -cover ./internal/analyzer` — all test cases pass, cache works, TTL respected, network selection correct

- [ ] 8. **internal/api: Extend HTTP server**
  - Files to modify:
    - `internal/api/server.go` — Add analyzer, demo, rate limiter fields to Server; in New(), instantiate per-IP rate limiter (in-memory, keyed by r.RemoteAddr, cfg.RateLimitRPS, entries expire after 10s); register handlers: POST /analyze, GET /demo/stellar_demo; pass cfg and analyzer to handlers
    - `internal/api/handlers.go` — New file; handleAnalyze(w, r) JSON body {"account":"G...", "network":"testnet"} → check rate limit (429), validate account (422), call analyzer.Analyze() (503 on upstream error), return AnalysisResult (200) or {"detail":"..."} (422); handleDemo(w, r) → call demo.GenerateDemo(), return JSON (200)
    - `internal/api/server_test.go` — Add tests: POST /analyze with valid account (200), invalid account (422), secret key (422 no echo), rate limiting (429), GET /demo (200 valid JSON), mainnet refused (422 when AllowMainnet=false); preserve existing tests
  - Implementation notes:
    - Rate limiter: per-IP, in-memory, checks RateLimitRPS; old entries expire to prevent memory leak
    - Request validation: account must pass stellar.ValidateAccount()
    - Error responses: always {"detail":"..."} shape
    - 422 errors: invalid input (bad account, missing fields)
    - 429 errors: rate limit exceeded
    - 503 errors: upstream error (Horizon API failure)
    - Mainnet refusal: check network param and cfg.AllowMainnet; if network=="mainnet" and !cfg.AllowMainnet, return 422 with message "Mainnet analysis requires ASTRAL_ALLOW_MAINNET=true"
    - Request body must not exceed 16KB (already enforced by bodyLimitMiddleware)
  - Verify: `go test -race -cover ./internal/api` — all new and existing tests pass, handlers work, rate limiting works, mainnet logic correct

- [ ] 9. **cmd/astral: Extend CLI**
  - Files to modify:
    - `cmd/astral/main.go` — Extend analyze command: `astral analyze <G...> [--network testnet|mainnet] [--max-ops N] [--format json|summary]` using flag package; call analyzer.Analyze(); print full AnalysisResult JSON (json format) or short table (summary format); mainnet refused unless ASTRAL_ALLOW_MAINNET=true (exit 2 with clear message); exit codes: 0 ok, 1 runtime error, 2 invalid input
  - Implementation notes:
    - parseAnalyzeCmd() helper: flag parsing, validation, mainnet check
    - json format: json.NewEncoder(os.Stdout).Encode(result)
    - summary format: short table with counts, findings table (rule, severity, observed/threshold)
    - Error messages: never echo account if input validation fails on secret-key-like input
    - Mainnet message: "Mainnet analysis requires ASTRAL_ALLOW_MAINNET=true environment variable"
  - Verify: `astral analyze GABC...WXYZ --format json` returns JSON, `astral analyze SABC... --format json` exits 2 without echoing address, mainnet refused, `make test` passes

- [ ] 10. **docs/CONTRACT.md: Fill JSON contract documentation**
  - Files to modify:
    - `docs/CONTRACT.md` — Replace placeholder with full field-by-field reference: AnalysisResult structure (all types, fields, formats), JSON field names (camelCase), time format (ISO 8601 UTC), array nullability rules, builder rules (finding sort, evidence cap, graph node cap, timeline, activity bucketing), validation rules; cite types from internal/result/types.go; include example JSON snippet for a simple finding
  - Verification: Content matches internal/result/types.go field names and JSON tags

- [ ] 11. **docs/RULES.md: Fill detection rules documentation**
  - Files to modify:
    - `docs/RULES.md` — Replace placeholder table with: payment_burst (medium, 30 ops in 5 min window, observed = max count), dusting (high, 20 distinct recipients in 1 hour, amount <= 0.001, observed = count), account_fanout (high, 10 creates in 1 hour, observed = count), round_trip (low, 5 payments each direction in 1 hour, observed = min), large_transfer (medium, > 10x median amount with >= 10 source payments and amount >= 1000, observed = amount); include threshold values and severities; example for each rule (synthetic data, no real accounts)
  - Verification: Content matches rules/config.go constants and engine.go rule implementations

- [ ] 12. **README.md: Update with CLI and API examples**
  - Files to modify:
    - `README.md` — Add sections:
      - **CLI Examples**: `astral analyze GABC...WXYZ --format json`, `astral analyze GABC...WXYZ --format summary`, `astral analyze SABC... --format json` (error), `ASTRAL_ALLOW_MAINNET=true astral analyze ... --network mainnet`
      - **API Examples**: `curl -X POST http://localhost:8080/analyze -d '{"account":"GABC...","network":"testnet"}' -H "Content-Type: application/json"`, `curl http://localhost:8080/demo/stellar_demo`
      - **Rules Summary Table**: brief table (rule ID, pattern, severity) pointing to docs/RULES.md
      - **Use with POLTERGEIST**: "ASTRAL's JSON output is consumed by POLTERGEIST frontend at app/contract.ts; ensure output conforms to that contract"
  - Verification: Examples are valid, paths are accurate, links work

- [ ] 13. **Final integration and verification**
  - Build: `make build` — binary created at dist/astral
  - Test: `make test` — all tests pass, coverage report generated
  - Lint: `make lint` — go vet, gofmt, golangci-lint pass
  - Manual smoke test: `./dist/astral version`, `./dist/astral serve &`, `curl http://localhost:8080/healthz`, `curl -X POST http://localhost:8080/analyze -d '...'`, `curl http://localhost:8080/demo/stellar_demo`, `./dist/astral analyze GABC...WXYZ --format json`
  - Verify: All commands work, JSON output conforms to contract, errors are actionable

---

## Verification Strategy

**Unit Test Coverage**: Each package has table-driven tests covering normal case, boundary conditions, error cases, and edge cases.

**Integration Verification**:
1. Run `make test` — all tests pass with -race flag
2. Build succeeds: `make build`
3. Lint passes: `make lint`
4. Smoke test CLI: `./dist/astral analyze <valid-account> --format json` and `--format summary`
5. Smoke test API: POST /analyze, GET /demo/stellar_demo, verify JSON shape
6. Verify golden JSON files in testdata/golden/ pass Validate()

**Offline Testing**: All tests use httptest servers and fixtures; no real network access.


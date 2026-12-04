# ASTRAL API Reference

ASTRAL is a Stellar activity analysis engine with a REST API for real-time account analysis and a demo endpoint for testing.

**Base URL**: `http://localhost:8080` (default)

**All responses** are JSON unless otherwise noted. Error responses follow the shape:

```json
{ "detail": "error message" }
```

---

## Endpoints

### GET /healthz

Health check endpoint. Use this to verify ASTRAL is running.

**Request:**

```bash
curl http://localhost:8080/healthz
```

**Response:**

```json
{ "status": "ok" }
```

**Status**: 200 OK  
**Cache**: Not cached (checked every request)  
**Rate Limit**: Not rate-limited (health check excluded)

---

### GET /demo/stellar_demo

Returns a pre-computed analysis result demonstrating all 5 detection rules without requiring network access to Horizon.

**Use this endpoint to:**

- Test frontend integration without real Stellar data
- Understand the AnalysisResult JSON structure
- Verify the API is working (demo data is always available)

**Request:**

```bash
curl http://localhost:8080/demo/stellar_demo
```

**Response:**

```json
{
  "scenario": "stellar_demo",
  "source": {
    "account": "GDEMO000000000000000000000000000000000000000000000000000000",
    "network": "testnet",
    "scannedOperations": 42,
    "scannedTimeRange": {
      "from": "2026-01-01T00:00:00Z",
      "to": "2026-01-15T00:00:00Z"
    }
  },
  "findings": [
    {
      "type": "dusting",
      "severity": "medium",
      "narrative": "Received 15 small payments from 12 unique accounts over 3 days. Pattern consistent with account enumeration or recipient probe.",
      "relatedOperations": [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]
    },
    {
      "type": "payment_burst",
      "severity": "medium",
      "narrative": "Sent 8 payments in 1 hour (2026-01-05 14:00-15:00 UTC). Unusual concentration compared to baseline.",
      "relatedOperations": [20, 21, 22, 23, 24, 25, 26, 27]
    },
    {
      "type": "round_trip",
      "severity": "low",
      "narrative": "Received 2 XLM from account GBBBBB... then sent 1.95 XLM back within 10 minutes. Possible test or fund withdrawal.",
      "relatedOperations": [35, 36]
    }
  ],
  "graph": {
    "nodes": [
      {
        "id": "GDEMO...",
        "label": "Demo Account",
        "type": "account",
        "metadata": {
          "isSubject": true
        }
      },
      {
        "id": "GBBBBB...",
        "label": "Account",
        "type": "account",
        "metadata": {
          "isSubject": false
        }
      }
    ],
    "edges": [
      {
        "id": "edge_1",
        "source": "GBBBBB...",
        "target": "GDEMO...",
        "type": "payment",
        "weight": 1.5,
        "metadata": {
          "count": 2,
          "totalXLM": 3.0
        }
      }
    ]
  },
  "summary": {
    "totalOperations": 42,
    "totalFindingsCount": 3,
    "findingsBySeverity": {
      "high": 0,
      "medium": 2,
      "low": 1
    },
    "findingsByType": {
      "dusting": 1,
      "payment_burst": 1,
      "round_trip": 1,
      "account_fanout": 0,
      "large_transfer": 0
    }
  }
}
```

**Status**: 200 OK  
**Cache**: Yes (default: 60 seconds, configured by `ASTRAL_CACHE_TTL`)  
**Rate Limit**: Yes (2 requests per second per IP)  
**Network**: No (demo data is generated locally)

**See**: [docs/CONTRACT.md](CONTRACT.md) for the full AnalysisResult schema.

---

### POST /analyze

Analyze a Stellar account for suspicious activity patterns.

**Request:**

```json
{
  "account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27",
  "network": "testnet"
}
```

**Query Parameters** (optional):

| Parameter   | Type   | Default | Range                                                              | Description                                     |
| ----------- | ------ | ------- | ------------------------------------------------------------------ | ----------------------------------------------- |
| `rule_id`   | string | -       | payment_burst, dusting, account_fanout, round_trip, large_transfer | Filter results by detection rule                |
| `severity`  | string | -       | low, medium, high                                                  | Filter results by severity level                |
| `min_score` | int    | 0       | 0-100                                                              | Filter by minimum risk score                    |
| `max_score` | int    | 100     | 0-100                                                              | Filter by maximum risk score                    |
| `min_ops`   | int    | 0       | ≥0                                                                 | Filter by minimum operation count               |
| `max_ops`   | int    | 999999  | ≥0                                                                 | Filter by maximum operation count               |
| `page`      | int    | -       | ≥1                                                                 | Page number for pagination (1-indexed)          |
| `page_size` | int    | 20      | 1-100                                                              | Results per page (default 20 if page specified) |

**Examples:**

```bash
# Basic analysis
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27",
    "network": "testnet"
  }'

# Filter by high-severity findings
curl -X POST 'http://localhost:8080/analyze?severity=high' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...", "network": "testnet"}'

# Filter by rule and paginate
curl -X POST 'http://localhost:8080/analyze?rule_id=dusting&page=2&page_size=10' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...", "network": "testnet"}'

# Score-based filtering
curl -X POST 'http://localhost:8080/analyze?min_score=50&max_score=100' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...", "network": "testnet"}'
```

````

**Parameters:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `account` | string | Yes | Stellar public address (starts with 'G'). Max 56 characters. |
| `network` | string | Yes | `"testnet"` or `"mainnet"`. Mainnet requires `ASTRAL_ALLOW_MAINNET=true`. |

**Example request:**
```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{
    "account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27",
    "network": "testnet"
  }' | jq
````

**Success Response (200 OK):**

Returns the full AnalysisResult JSON (see docs/CONTRACT.md):

```json
{
  "scenario": "analysis",
  "source": {
    "account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27",
    "network": "testnet",
    "scannedOperations": 127,
    "scannedTimeRange": {
      "from": "2025-06-01T10:30:00Z",
      "to": "2026-12-04T15:45:30Z"
    }
  },
  "findings": [
    {
      "type": "payment_burst",
      "severity": "medium",
      "narrative": "Sent 5 payments in 2 hours (2026-11-20 08:00-10:00 UTC). Above baseline of 0.3 payments per hour.",
      "relatedOperations": [42, 43, 44, 45, 46]
    }
  ],
  "graph": {
    "nodes": [...],
    "edges": [...]
  },
  "summary": {...}
}
```

---

## Error Responses

### 422 Unprocessable Entity — Invalid Input

**Bad account address:**

```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"account": "invalid", "network": "testnet"}'
```

**Response:**

```json
{ "detail": "Enter a valid Stellar account address (starts with G)." }
```

---

**Bad network:**

```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...", "network": "unknown"}'
```

**Response:**

```json
{ "detail": "Network must be 'testnet' or 'mainnet'." }
```

---

**Secret key provided (security rejection):**

```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"account": "SBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB", "network": "testnet"}'
```

**Response:**

```json
{
  "detail": "That looks like a secret key. Never share it. Enter a public account address that starts with G."
}
```

**Note**: The secret key itself is NOT included in the response or logs.

---

### 429 Too Many Requests — Rate Limited

When you exceed the rate limit (2 requests per second per client IP):

```bash
# Make 5 rapid requests
for i in {1..5}; do
  curl -X POST http://localhost:8080/analyze \
    -H "Content-Type: application/json" \
    -d '{"account": "GBRPYHIL...","network":"testnet"}' \
    -w "\nHTTP %{http_code}\n"
done
```

**Response (on 3rd+ request):**

```json
{ "detail": "Rate limit exceeded. Max 2 requests per second per IP." }
```

**Status**: 429 Too Many Requests  
**Retry-After**: None (wait 1 second and retry)

---

### 502 Bad Gateway — Horizon Unavailable

When ASTRAL cannot reach Stellar's Horizon API (network issue or Horizon down):

```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'
```

**Response:**

```json
{
  "detail": "Stellar network data is temporarily unavailable. Try again in 10 seconds."
}
```

**Status**: 502 Bad Gateway  
**Cause**: Network error, Horizon timeout, or Horizon returned an error  
**Action**: Retry after a short delay (10+ seconds)

---

### 403 Forbidden — Mainnet Not Allowed

When you request mainnet analysis but `ASTRAL_ALLOW_MAINNET` is false (default):

```bash
curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"mainnet"}'
```

**Response:**

```json
{
  "detail": "Mainnet analysis is disabled. Set ASTRAL_ALLOW_MAINNET=true to enable."
}
```

**Status**: 403 Forbidden  
**Security**: Mainnet defaults to off for safety. Only enable in production with explicit review.

---

### 500 Internal Server Error

An unexpected error occurred in ASTRAL. This should be rare.

**Response:**

```json
{ "detail": "Internal error. Please try again or contact support." }
```

**Status**: 500 Internal Server Error  
**Action**: Check ASTRAL logs for details. Report to maintainers if reproducible.

---

## Caching

Both `/demo/stellar_demo` and `/analyze` responses are cached to reduce redundant Horizon calls.

**Cache behavior:**

| Endpoint             | Cache Key                | TTL | Config Var         |
| -------------------- | ------------------------ | --- | ------------------ |
| `/demo/stellar_demo` | Fixed (always same data) | 60s | `ASTRAL_CACHE_TTL` |
| `/analyze`           | `{account}:{network}`    | 60s | `ASTRAL_CACHE_TTL` |

**Example:**

```bash
# First request: hits Horizon, caches result (60s)
time curl -X POST http://localhost:8080/analyze -d '{"account":"G...","network":"testnet"}'  # ~500ms

# Second request (within 60s): returns cached result
time curl -X POST http://localhost:8080/analyze -d '{"account":"G...","network":"testnet"}'  # ~1ms

# Third request (after 60s): hits Horizon again
```

**To disable caching**, set `ASTRAL_CACHE_TTL=0s` or restart ASTRAL (cache is in-memory, not persistent).

---

## Rate Limiting

ASTRAL applies per-IP rate limiting to prevent abuse:

**Limit**: 2 requests per second per client IP  
**Config**: `ASTRAL_RATE_LIMIT_RPS` (default: 2)

**How it works:**

- Requests are tracked per IP address
- Tokens refill at the configured rate (2 per second)
- Exceeding the limit returns 429 Too Many Requests
- Old entries expire after 1 minute

**Example:**

```bash
# IPs:
# 192.168.1.100 — 2 requests in past second (OK)
# 192.168.1.100 — 3rd request in same second (429)
# 192.168.1.101 — 1st request (OK, different IP)
```

---

## CORS

ASTRAL includes Cross-Origin Resource Sharing (CORS) headers for browser-based frontends.

**Default allowed origins:**

- `http://localhost:5173` (Vite dev server)

**Configure:**

```bash
export ASTRAL_CORS_ORIGINS=https://app.example.com,https://app2.example.com
./astral serve
```

**Headers sent:**

```
Access-Control-Allow-Origin: (from ASTRAL_CORS_ORIGINS)
Access-Control-Allow-Methods: GET, POST, OPTIONS
Access-Control-Allow-Headers: Content-Type
```

**Browser example:**

```javascript
// Frontend code
fetch("http://localhost:8080/analyze", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ account: "G...", network: "testnet" }),
})
  .then((r) => r.json())
  .then((data) => console.log(data)); // ✅ Works if origin is in ASTRAL_CORS_ORIGINS
```

---

## Timeouts

**Request timeout** (waiting for client to send full body): 30 seconds  
**Response timeout** (waiting for Horizon API): Configurable via `ASTRAL_HTTP_TIMEOUT` (default: 10 seconds)

**Example:** If Horizon doesn't respond within 10 seconds, ASTRAL returns 502 Bad Gateway.

---

## Security Considerations

### Never Logs Secrets

- Request bodies are **never** logged
- Response bodies are **never** logged
- If a secret key is submitted, it is rejected with an error message—the secret itself does NOT appear in logs or responses

### No Transaction Submission

- ASTRAL is **read-only**
- It never accepts private keys
- It never submits transactions
- It only reads account history from Horizon

### Input Validation

- All inputs are validated at the API boundary
- Requests with oversized bodies (>16 KB) are rejected
- Invalid account addresses are rejected immediately
- Secret key patterns are detected and rejected with clear messaging

---

## Examples

### Python

```python
import requests

url = "http://localhost:8080/analyze"
payload = {
    "account": "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27",
    "network": "testnet"
}

response = requests.post(url, json=payload)
result = response.json()

print(f"Findings: {len(result['findings'])}")
for finding in result['findings']:
    print(f"  - {finding['type']}: {finding['narrative']}")
```

### JavaScript / Node.js

```javascript
const response = await fetch("http://localhost:8080/analyze", {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({
    account: "GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27",
    network: "testnet",
  }),
});

const result = await response.json();
console.log(`Findings: ${result.findings.length}`);
result.findings.forEach((f) => {
  console.log(`  - ${f.type}: ${f.narrative}`);
});
```

### Bash / cURL

```bash
#!/bin/bash

ACCOUNT="GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27"
NETWORK="testnet"

curl -X POST http://localhost:8080/analyze \
  -H "Content-Type: application/json" \
  -d "{\"account\": \"$ACCOUNT\", \"network\": \"$NETWORK\"}" \
  | jq '.findings[] | "\(.type): \(.narrative)"'
```

---

## See Also

- [docs/CONTRACT.md](CONTRACT.md) — Full JSON contract and schema
- [docs/RULES.md](RULES.md) — Detection rule definitions
- [docs/DEPLOYMENT.md](DEPLOYMENT.md) — How to deploy ASTRAL
- [README.md](../README.md) — Project overview

## GET /rules/config

Returns the current detection rule configuration and thresholds.

**Request:**

```bash
curl http://localhost:8080/rules/config
```

**Response (200 OK):**

```json
{
  "payment_burst_count": 30,
  "payment_burst_minutes": 5,
  "dusting_amount": 0.001,
  "dusting_recipients": 20,
  "dusting_hours": 1,
  "account_fanout_count": 10,
  "account_fanout_hours": 1,
  "round_trip_count": 5,
  "round_trip_hours": 1,
  "large_transfer_multiple": 10,
  "large_transfer_minimum": 1000,
  "large_transfer_min_ops": 10
}
```

---

## PUT /rules/config

Update detection rule thresholds without restarting the server. Partial updates supported — only specified fields are changed.

**Request:**

```bash
curl -X PUT http://localhost:8080/rules/config \
  -H "Content-Type: application/json" \
  -d '{
    "payment_burst_count": 50,
    "dusting_recipients": 25,
    "large_transfer_multiple": 15
  }'
```

**Response (200 OK):**

```json
{
  "payment_burst_count": 50,
  "payment_burst_minutes": 5,
  "dusting_amount": 0.001,
  "dusting_recipients": 25,
  "dusting_hours": 1,
  "account_fanout_count": 10,
  "account_fanout_hours": 1,
  "round_trip_count": 5,
  "round_trip_hours": 1,
  "large_transfer_multiple": 15,
  "large_transfer_minimum": 1000,
  "large_transfer_min_ops": 10
}
```

**Side Effects:**

- Analysis cache is cleared when configuration changes
- New configuration applies to all subsequent analyses
- Changes are in-memory only (not persisted across restarts)

**Error Response (400 Bad Request):**

```json
{ "detail": "Invalid config: large_transfer_multiple must be >= 1, got 0.5" }
```

---

## GET /metrics

Prometheus-compatible metrics endpoint. Use this for monitoring and observability.

**Request:**

```bash
curl http://localhost:8080/metrics
```

**Response (200 OK):**

```
# HELP astral_requests_total Total requests processed
# TYPE astral_requests_total counter
astral_requests_total{endpoint="/analyze",method="POST",status="200"} 42
astral_requests_total{endpoint="/analyze",method="POST",status="400"} 3

# HELP astral_request_duration_ms Request duration in milliseconds
# TYPE astral_request_duration_ms histogram
astral_request_duration_ms_bucket{endpoint="/analyze",le="10"} 5
astral_request_duration_ms_bucket{endpoint="/analyze",le="100"} 35
astral_request_duration_ms_bucket{endpoint="/analyze",le="1000"} 42

# HELP astral_analysis_flags_found Analysis flags detected
# TYPE astral_analysis_flags_found gauge
astral_analysis_flags_found{account="GBRPYHIL...",rule="payment_burst"} 1
astral_analysis_flags_found{account="GBRPYHIL...",rule="dusting"} 2

# HELP astral_cache_hits_total Cache hit count
# TYPE astral_cache_hits_total counter
astral_cache_hits_total 128

# HELP astral_cache_misses_total Cache miss count
# TYPE astral_cache_misses_total counter
astral_cache_misses_total 42
```

---

## POST /analyze (Advanced Usage)

### Filtering Results

Combine query parameters to filter results before returning them:

```bash
# High-severity findings only
curl -X POST 'http://localhost:8080/analyze?severity=high' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'

# Specific rule only
curl -X POST 'http://localhost:8080/analyze?rule_id=dusting' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'

# Score range filter
curl -X POST 'http://localhost:8080/analyze?min_score=50&max_score=100' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'

# Combined filters
curl -X POST 'http://localhost:8080/analyze?rule_id=payment_burst&severity=high' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'
```

### Pagination

Paginate results when there are many flags:

```bash
# First page (20 results per page)
curl -X POST 'http://localhost:8080/analyze?page=1&page_size=20' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'

# Response includes pagination metadata
{
  "data": {
    "scenario": "analysis",
    "source": {...},
    "findings": [...],  // Up to 20 items
    "graph": {...},
    "summary": {...}
  },
  "pagination": {
    "page": 1,
    "page_size": 20,
    "total": 42,
    "total_pages": 3
  }
}

# Next page
curl -X POST 'http://localhost:8080/analyze?page=2&page_size=20' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'
```

### Combining Filters and Pagination

```bash
# High-severity payment_burst findings, page 2, 10 per page
curl -X POST 'http://localhost:8080/analyze?rule_id=payment_burst&severity=high&page=2&page_size=10' \
  -H "Content-Type: application/json" \
  -d '{"account": "GBRPYHIL...","network":"testnet"}'
```

**Filter Query Parameters:**

| Parameter   | Type   | Valid Values                                                       | Example            |
| ----------- | ------ | ------------------------------------------------------------------ | ------------------ |
| `rule_id`   | string | payment_burst, dusting, account_fanout, round_trip, large_transfer | `?rule_id=dusting` |
| `severity`  | string | low, medium, high                                                  | `?severity=high`   |
| `min_score` | int    | 0-100                                                              | `?min_score=50`    |
| `max_score` | int    | 0-100                                                              | `?max_score=75`    |
| `min_ops`   | int    | ≥0                                                                 | `?min_ops=10`      |
| `max_ops`   | int    | ≥0                                                                 | `?max_ops=1000`    |
| `page`      | int    | ≥1                                                                 | `?page=2`          |
| `page_size` | int    | 1-100                                                              | `?page_size=50`    |

---

## Environment Variables

Configure ASTRAL behavior via environment variables:

| Variable                     | Type     | Default                               | Range           | Description                             |
| ---------------------------- | -------- | ------------------------------------- | --------------- | --------------------------------------- |
| `ASTRAL_ADDR`                | string   | `:8080`                               | -               | Server address (`:port` or `host:port`) |
| `ASTRAL_HORIZON_TESTNET_URL` | string   | `https://horizon-testnet.stellar.org` | -               | Testnet Horizon URL                     |
| `ASTRAL_HORIZON_MAINNET_URL` | string   | `https://public-horizon.stellar.org`  | -               | Mainnet Horizon URL                     |
| `ASTRAL_HTTP_TIMEOUT`        | duration | `10s`                                 | 1s-60s          | Timeout for HTTP requests               |
| `ASTRAL_CACHE_TTL`           | duration | `60s`                                 | 0s-24h          | Analysis result cache TTL               |
| `ASTRAL_ALLOW_MAINNET`       | bool     | `false`                               | true/false      | Allow mainnet analysis (dangerous)      |
| `ASTRAL_RATE_LIMIT_RPS`      | int      | `2`                                   | 1-100           | Rate limit: requests per second per IP  |
| `ASTRAL_MAX_OPERATIONS`      | int      | `200`                                 | 1-500           | Max operations to analyze per account   |
| `ASTRAL_CORS_ORIGINS`        | string   | `*`                                   | comma-separated | CORS allowed origins                    |

**Example:**

```bash
export ASTRAL_ADDR=":9000"
export ASTRAL_CACHE_TTL="120s"
export ASTRAL_RATE_LIMIT_RPS="5"
./astral
```

---

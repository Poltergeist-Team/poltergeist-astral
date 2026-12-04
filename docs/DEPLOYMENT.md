# ASTRAL Deployment Guide

This guide covers building, running, and monitoring ASTRAL in various environments.

---

## Quick Start

### Local Development

**Prerequisites**: Go 1.23+, make

**Build:**
```bash
cd /path/to/poltergeist-astral
make build
```

**Run:**
```bash
./dist/astral serve
```

**Verify:**
```bash
curl http://localhost:8080/healthz
```

Expected response: `{"status":"ok"}`

---

### Docker

**Build image:**
```bash
make docker-build VERSION=1.0.0
```

**Run container:**
```bash
docker run -d \
  --name astral \
  -p 8080:8080 \
  -e ASTRAL_ALLOW_MAINNET=false \
  -e ASTRAL_CORS_ORIGINS=http://localhost:5173 \
  astral:1.0.0 serve
```

**Check logs:**
```bash
docker logs astral
```

**Stop:**
```bash
docker stop astral
docker rm astral
```

---

## Configuration

All configuration is via environment variables. No config files required (except `.env` for local development with `direnv`).

### Environment Variables

| Variable | Default | Required | Description |
|----------|---------|----------|-------------|
| `ASTRAL_ADDR` | `:8080` | No | HTTP listen address (`:8080` = all interfaces on port 8080) |
| `ASTRAL_HORIZON_TESTNET_URL` | `https://horizon-testnet.stellar.org` | No | Testnet Horizon endpoint |
| `ASTRAL_HORIZON_MAINNET_URL` | `https://horizon.stellar.org` | No | Mainnet Horizon endpoint |
| `ASTRAL_ALLOW_MAINNET` | `false` | No | **Safety**: Allow mainnet analysis (default: off) |
| `ASTRAL_CORS_ORIGINS` | `http://localhost:5173` | No | Comma-separated list of allowed CORS origins |
| `ASTRAL_MAX_OPS` | `1000` | No | Max operations to fetch per request (1-1000, clamped) |
| `ASTRAL_HTTP_TIMEOUT` | `10s` | No | Timeout for Horizon API calls (Go duration, e.g., `5s`, `1m`) |
| `ASTRAL_CACHE_TTL` | `60s` | No | Cache TTL for analysis results (set to `0s` to disable) |
| `ASTRAL_RATE_LIMIT_RPS` | `2` | No | Rate limit: requests per second per IP (1-100) |

### Configuration Examples

**Development (local):**
```bash
export ASTRAL_ADDR=:8080
export ASTRAL_ALLOW_MAINNET=false
export ASTRAL_CORS_ORIGINS=http://localhost:5173
export ASTRAL_CACHE_TTL=60s
export ASTRAL_RATE_LIMIT_RPS=10  # Relaxed for testing
./dist/astral serve
```

**Production (safe defaults):**
```bash
export ASTRAL_ADDR=0.0.0.0:8080  # Listen on all IPs
export ASTRAL_ALLOW_MAINNET=false  # Safety-first
export ASTRAL_CORS_ORIGINS=https://app.example.com
export ASTRAL_MAX_OPS=500  # Lower limit for load control
export ASTRAL_HTTP_TIMEOUT=5s  # Faster timeout
export ASTRAL_CACHE_TTL=120s  # Longer cache
export ASTRAL_RATE_LIMIT_RPS=2  # Stricter rate limit
./dist/astral serve
```

**Production (mainnet-enabled, review required):**
```bash
# ⚠️ Only enable after security review ⚠️
export ASTRAL_ALLOW_MAINNET=true
export ASTRAL_RATE_LIMIT_RPS=1  # Stricter due to higher stakes
./dist/astral serve
```

---

## Deployment Checklist

Before deploying ASTRAL to production:

- [ ] **Environment**: Set all required env vars (see table above)
- [ ] **Mainnet**: Review policy (should `ASTRAL_ALLOW_MAINNET=true`?)
- [ ] **CORS**: Whitelist only trusted frontend origins
- [ ] **Rate Limit**: Set `ASTRAL_RATE_LIMIT_RPS` based on expected load
- [ ] **Logging**: Configure structured logging (ASTRAL uses `log/slog`)
- [ ] **Health Check**: Verify `/healthz` returns 200 OK
- [ ] **Demo**: Test `/demo/stellar_demo` works
- [ ] **Analysis**: Test `/analyze` with a known account
- [ ] **Errors**: Test error responses (bad address, rate limit, etc.)
- [ ] **Timeouts**: Verify Horizon timeout works (set to `1s`, make Horizon call, should timeout)
- [ ] **Monitoring**: Set up monitoring for:
  - HTTP error rates (5xx errors)
  - Request latency (p50, p95, p99)
  - Rate limit hits (429 responses)
  - Horizon availability (failed requests)

---

## Running as a System Service

### Linux (systemd)

**Create service file** `/etc/systemd/system/astral.service`:

```ini
[Unit]
Description=POLTERGEIST-ASTRAL Stellar Activity Engine
After=network.target

[Service]
Type=simple
User=astral
WorkingDirectory=/opt/astral
ExecStart=/opt/astral/astral serve
Restart=on-failure
RestartSec=10

Environment="ASTRAL_ADDR=0.0.0.0:8080"
Environment="ASTRAL_ALLOW_MAINNET=false"
Environment="ASTRAL_CORS_ORIGINS=https://app.example.com"
Environment="ASTRAL_CACHE_TTL=120s"
Environment="ASTRAL_RATE_LIMIT_RPS=2"

# Logging
StandardOutput=journal
StandardError=journal

# Security
PrivateTmp=yes
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes

[Install]
WantedBy=multi-user.target
```

**Enable and start:**
```bash
sudo systemctl daemon-reload
sudo systemctl enable astral
sudo systemctl start astral
sudo systemctl status astral
```

**Check logs:**
```bash
sudo journalctl -u astral -f
```

---

### macOS (launchd)

**Create plist** `~/Library/LaunchAgents/com.astral.plist`:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.astral</string>
    <key>ProgramArguments</key>
    <array>
        <string>/usr/local/bin/astral</string>
        <string>serve</string>
    </array>
    <key>WorkingDirectory</key>
    <string>/usr/local/opt/astral</string>
    <key>EnvironmentVariables</key>
    <dict>
        <key>ASTRAL_ADDR</key>
        <string>0.0.0.0:8080</string>
        <key>ASTRAL_ALLOW_MAINNET</key>
        <string>false</string>
        <key>ASTRAL_CORS_ORIGINS</key>
        <string>https://app.example.com</string>
    </dict>
    <key>StandardOutPath</key>
    <string>/var/log/astral/out.log</string>
    <key>StandardErrorPath</key>
    <string>/var/log/astral/err.log</string>
    <key>KeepAlive</key>
    <true/>
</dict>
</plist>
```

**Load and start:**
```bash
launchctl load ~/Library/LaunchAgents/com.astral.plist
launchctl start com.astral
```

---

### Windows (NSSM)

Install [NSSM](https://nssm.cc/):
```cmd
choco install nssm
```

**Create service:**
```cmd
nssm install ASTRAL C:\path\to\astral.exe serve
nssm set ASTRAL AppDirectory C:\path\to\astral
nssm set ASTRAL AppEnvironmentExtra ASTRAL_ADDR=0.0.0.0:8080
nssm set ASTRAL AppEnvironmentExtra ASTRAL_ALLOW_MAINNET=false
nssm start ASTRAL
```

**Check status:**
```cmd
nssm status ASTRAL
```

---

## Monitoring & Observability

### Structured Logging

ASTRAL uses `log/slog` for JSON structured logging in production.

**Log format:**
```json
{
  "time": "2026-12-04T15:30:45.123Z",
  "level": "ERROR",
  "message": "Horizon request failed",
  "request_id": "uuid-here",
  "account": "<redacted>",
  "error": "context deadline exceeded",
  "duration_ms": 1500
}
```

**Key fields:**
- `time` — ISO 8601 UTC timestamp
- `level` — WARN, ERROR, INFO, DEBUG
- `message` — Human-readable message
- `request_id` — Unique per request (for tracing)
- `error` — Error details (if applicable)
- `duration_ms` — Request latency

**Never logged:**
- Request/response bodies
- Query parameters containing account IDs
- Secret keys or tokens
- Personal information

### Health Checks

**Kubernetes readiness probe:**
```yaml
readinessProbe:
  httpGet:
    path: /healthz
    port: 8080
  initialDelaySeconds: 2
  periodSeconds: 5
  failureThreshold: 2
```

**Kubernetes liveness probe:**
```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 10
  failureThreshold: 3
```

### Metrics to Monitor

| Metric | Alert Threshold | Why |
|--------|-----------------|-----|
| **HTTP 5xx errors** | >5% of requests | Indicates bugs or infrastructure issues |
| **HTTP 429 rate limit hits** | >10% of requests | Indicates abuse or misconfigured limits |
| **HTTP 502 Gateway errors** | >1% of requests | Horizon API unavailable or slow |
| **Request latency (p95)** | >5s | Indicates Horizon slowness or processing issues |
| **Request latency (p99)** | >10s | Extreme slow requests (probably Horizon timeout) |
| **Memory usage** | >500 MB | Cache growth (consider restarting) |
| **Cache hit rate** | <50% | Indicates cache TTL is too low or unusual patterns |

### Example Prometheus Metrics (Future)

ASTRAL will expose Prometheus-compatible metrics at `/metrics`:
```
astral_requests_total{method="POST",endpoint="/analyze",status="200"} 1234
astral_request_duration_seconds_bucket{le="0.1",endpoint="/analyze"} 1200
astral_horizon_errors_total{reason="timeout"} 5
astral_cache_hits_total 2000
astral_cache_misses_total 500
astral_rate_limit_hits_total{ip="192.168.1.1"} 3
```

---

## Troubleshooting

### ASTRAL starts but `/analyze` returns 502

**Problem**: Horizon API is unreachable.

**Check:**
```bash
curl https://horizon-testnet.stellar.org/accounts/GBRPYHIL2CI3WHZDTOOQFC6EB4CGQWF57JSXGW4733FOALXIANSLL27
```

**Solution**:
- Verify network connectivity
- Check firewall rules (port 443 to horizon-testnet.stellar.org)
- Verify `ASTRAL_HORIZON_TESTNET_URL` is correct
- Reduce `ASTRAL_HTTP_TIMEOUT` to fail faster and check logs

---

### Rate limit is too strict (getting 429 too often)

**Problem**: `ASTRAL_RATE_LIMIT_RPS=2` is too low for your usage.

**Solution**:
```bash
export ASTRAL_RATE_LIMIT_RPS=5  # Increase to 5 req/sec
./dist/astral serve
```

---

### Cache hits are low (request latency high)

**Problem**: Requests are always hitting Horizon.

**Check**:
```bash
# Make same request twice, measure latency
time curl -X POST http://localhost:8080/analyze -d '{"account":"G...","network":"testnet"}'  # ~500ms
time curl -X POST http://localhost:8080/analyze -d '{"account":"G...","network":"testnet"}'  # Should be ~1ms
```

**Solution**:
- Increase `ASTRAL_CACHE_TTL=120s` (default 60s)
- Verify requests are identical (same account, same network)
- Check cache is not disabled (`ASTRAL_CACHE_TTL=0s`)

---

### ASTRAL crashes with memory growth

**Problem**: In-memory cache grows unbounded.

**Check**: Look for:
- Unique accounts being requested (each creates new cache entry)
- Cache TTL misconfiguration
- Memory leak in Horizon client

**Solution**:
- Reduce `ASTRAL_MAX_OPS` (fewer operations = smaller results)
- Restart ASTRAL periodically (cache is in-memory only)
- Monitor cache hit rate; if low, increase TTL or reduce unique account requests

---

## Scaling & Performance

### Single Instance

**Typical specs**:
- CPU: 1 core (request handling is I/O-bound)
- Memory: 256 MB (baseline) + cache
- Network: Unlimited outbound to Horizon

**Throughput**: ~100 requests/sec with 2 req/sec rate limit per IP (1 user = slow; 50 unique IPs = fast)

### Multiple Instances

**Load balancer** (nginx example):
```nginx
upstream astral {
    server astral1.example.com:8080;
    server astral2.example.com:8080;
    server astral3.example.com:8080;
}

server {
    listen 8080;
    location / {
        proxy_pass http://astral;
        proxy_set_header X-Forwarded-For $remote_addr;
    }
}
```

**Note**: Rate limiting is per-instance (not shared). If you need global rate limiting, use Redis or add logic to load balancer.

### Kubernetes

**Example deployment:**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: astral
spec:
  replicas: 3
  selector:
    matchLabels:
      app: astral
  template:
    metadata:
      labels:
        app: astral
    spec:
      containers:
      - name: astral
        image: astral:1.0.0
        ports:
        - containerPort: 8080
        env:
        - name: ASTRAL_ADDR
          value: "0.0.0.0:8080"
        - name: ASTRAL_ALLOW_MAINNET
          value: "false"
        - name: ASTRAL_CORS_ORIGINS
          value: "https://app.example.com"
        resources:
          requests:
            cpu: "100m"
            memory: "256Mi"
          limits:
            cpu: "500m"
            memory: "512Mi"
        readinessProbe:
          httpGet:
            path: /healthz
            port: 8080
          initialDelaySeconds: 2
          periodSeconds: 5
        livenessProbe:
          httpGet:
            path: /healthz
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
---
apiVersion: v1
kind: Service
metadata:
  name: astral
spec:
  type: LoadBalancer
  ports:
  - port: 8080
    targetPort: 8080
  selector:
    app: astral
```

---

## Security Considerations

### Never Run as Root

**Always run as a non-root user:**
```bash
useradd -r -s /bin/false astral
chown astral:astral /opt/astral
systemctl --user start astral  # For user services
```

### HTTPS/TLS

ASTRAL does NOT handle TLS internally. Use a reverse proxy:

**nginx:**
```nginx
server {
    listen 443 ssl http2;
    server_name api.example.com;

    ssl_certificate /etc/ssl/certs/api.example.com.crt;
    ssl_certificate_key /etc/ssl/private/api.example.com.key;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header X-Forwarded-For $remote_addr;
        proxy_set_header X-Forwarded-Proto https;
    }
}
```

### API Keys (Future)

ASTRAL currently has no authentication. If needed, add via reverse proxy or middleware.

### Firewall

**Allow inbound**: Only from load balancer or trusted sources on port 8080  
**Allow outbound**: Only to Horizon API endpoints (443)

---

## Backup & Recovery

**ASTRAL has no persistent state.**

- No database to backup
- No config files to versioning (use env vars)
- No secrets stored locally

**To recover from crash:**
1. Restart ASTRAL (same env vars)
2. In-memory cache is regenerated on first request
3. No data loss

---

## See Also

- [docs/API.md](API.md) — API reference
- [.env.example](../.env.example) — Environment variable template
- [README.md](../README.md) — Project overview
- [Dockerfile](../Dockerfile) — Docker build definition


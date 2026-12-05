# Multi-stage build
FROM golang:1.23-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache ca-certificates tzdata git

# Copy go mod files
COPY go.* ./

# Download dependencies
RUN go mod download

# Copy source
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags="-X main.Version=$(git describe --tags --always --dirty) -s -w" \
  -o astral ./cmd/astral

# Final image
FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /build/astral /astral

# Create non-root user (scratch doesn't support adduser)
# Run as UID 1000
USER 1000

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/astral", "healthz"] || exit 1

ENTRYPOINT ["/astral", "serve"]

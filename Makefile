.PHONY: build test lint run docker-build tidy help

# Default version if not set
VERSION ?= dev

help:
	@echo "Available targets:"
	@echo "  make build          Build the binary"
	@echo "  make test           Run tests"
	@echo "  make lint           Run linters"
	@echo "  make run            Build and run the server"
	@echo "  make docker-build   Build Docker image"
	@echo "  make tidy           Tidy dependencies"

build:
	CGO_ENABLED=0 go build -ldflags="-X main.Version=$(VERSION)" -o dist/astral ./cmd/astral

test:
	go test -race -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	go vet ./...
	go fmt ./...
	golangci-lint run --timeout=5m || true

run: build
	./dist/astral serve

docker-build:
	docker build -t astral:$(VERSION) .

tidy:
	go mod tidy
	go mod verify

.PHONY: build test test-unit test-integration test-contract run docker-build docker-run clean

# Build the service
build:
	go build -o tenant-service ./cmd/server

# Run unit tests
test-unit:
	go test -v -race -coverprofile=coverage.out ./internal/...

# Run integration tests
test-integration:
	go test -v -tags=integration -race -coverprofile=integration_coverage.out ./test/integration/...

# Run contract tests
test-contract:
	go test -v -tags=contract ./test/contract/...

# Run all tests
test: test-unit test-integration test-contract

# Run the service locally
run:
	go run ./cmd/server

# Build Docker image
docker-build:
	docker build -t bhukkad/tenant-service:latest -f docker/Dockerfile .

# Run with docker-compose
docker-run:
	docker-compose -f docker/docker-compose.yml up -d

# Stop docker-compose
docker-stop:
	docker-compose -f docker/docker-compose.yml down

# Clean build artifacts
clean:
	rm -f tenant-service
	rm -f coverage.out integration_coverage.out
	docker-compose -f docker/docker-compose.yml down -v

# Generate protobuf code
proto:
	buf generate

# Generate Wire DI code
wire:
	go generate ./...

# Run linter
lint:
	golangci-lint run ./...

# Format code
fmt:
	gofmt -w .
	goimports -w .

# Install dependencies
deps:
	go mod tidy
	go mod download

# Run all checks
check: fmt lint test

# Generate mocks
mocks:
	go generate ./...

# Run migration
migrate:
	go run ./cmd/server migrate

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the service"
	@echo "  test           - Run all tests"
	@echo "  test-unit      - Run unit tests"
	@echo "  test-integration - Run integration tests"
	@echo "  test-contract  - Run contract tests"
	@echo "  run            - Run the service locally"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run with docker-compose"
	@echo "  docker-stop    - Stop docker-compose"
	@echo "  clean          - Clean build artifacts"
	@echo "  proto          - Generate protobuf code"
	@echo "  wire           - Generate Wire DI code"
	@echo "  lint           - Run linter"
	@echo "  fmt            - Format code"
	@echo "  deps           - Install dependencies"
	@echo "  check          - Run all checks"
	@echo "  mocks          - Generate mocks"
	@echo "  migrate        - Run database migration"
	@echo "  help           - Show this help"
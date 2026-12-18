# Makefile for Bhukkad Backend - Test and Coverage

.PHONY: test test-unit test-integration test-all coverage coverage-html clean deps lint

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOVET=$(GOCMD) vet

# Test parameters
TEST_FLAGS=-v -race -count=1
COVERAGE_FLAGS=-coverprofile=coverage.out -covermode=atomic
INTEGRATION_TAGS=-tags=integration

# Directories
PLATFORM_DIR=platform
SERVICES_DIRS=services/admin services/auth services/catalog services/commerce services/engagement services/gateway services/identity services/notification services/platform-lib services/tenant

# Default target
all: test

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go work sync
	go mod download

# Run unit tests (short mode)
test-unit:
	@echo "Running unit tests..."
	@for d in $(PLATFORM_DIR) $(SERVICES_DIRS); do \
		echo "Testing $$d..."; \
		(cd $$d && $(GOTEST) ./... -short $(TEST_FLAGS) $(COVERAGE_FLAGS)) || exit 1; \
	done

# Run integration tests (requires Docker)
test-integration:
	@echo "Running integration tests..."
	@for d in $(SERVICES_DIRS); do \
		echo "Running integration tests for $$d..."; \
		(cd $$d && $(GOTEST) $(INTEGRATION_TAGS) ./... $(TEST_FLAGS) $(COVERAGE_FLAGS)) || exit 1; \
	done

# Run all tests
test-all: test-unit test-integration

# Run all tests with coverage
test: test-all

# Generate coverage report
coverage:
	@echo "Generating coverage report..."
	@$(GOTEST) ./... -short -coverprofile=coverage.out -covermode=atomic
	@$(GOCMD) tool cover -func=coverage.out | tail -1

# Generate HTML coverage report
coverage-html: coverage
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run --timeout=10m

# Run vet
vet:
	@echo "Running go vet..."
	$(GOVET) ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f coverage.out coverage.html test-report.xml
	@for d in $(PLATFORM_DIR) $(SERVICES_DIRS); do \
		(cd $$d && $(GOCLEAN)); \
	done

# Generate test report in JUnit format
test-report:
	@go install github.com/jstemmer/go-junit-report/v2@latest
	go test ./... -short -v 2>&1 | go-junit-report > test-report.xml

# SonarQube scan
sonar:
	@if [ -z "$$SONAR_TOKEN" ]; then \
		echo "SONAR_TOKEN not set"; \
		exit 1; \
	fi
	@if [ -z "$$SONAR_HOST_URL" ]; then \
		echo "SONAR_HOST_URL not set"; \
		exit 1; \
	fi
	@$(GOTEST) ./... -short -coverprofile=coverage.out -covermode=atomic
	sonar-scanner \
		-Dsonar.projectKey=bhukkad-backend \
		-Dsonar.projectName="Bhukkad Backend" \
		-Dsonar.sources=. \
		-Dsonar.tests=. \
		-Dsonar.test.inclusions=**/*_test.go \
		-Dsonar.exclusions="**/*_test.go,**/migrations/**,**/vendor/**,**/mocks/**,**/integration_test.go,**/tests/**" \
		-Dsonar.go.coverage.reportPaths=coverage.out \
		-Dsonar.go.test.reportPaths=test-report.xml \
		-Dsonar.coverage.exclusions="**/*_test.go,**/mocks/**,**/integration_test.go,**/tests/**,**/*.gen.go" \
		-Dsonar.qualitygate.wait=true

# Run tests with coverage for a specific service
test-service:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Usage: make test-service SERVICE=<service-name>"; \
		exit 1; \
	fi
	@cd services/$(SERVICE) && $(GOTEST) ./... -short $(TEST_FLAGS) $(COVERAGE_FLAGS)

# Run integration tests for a specific service
integration-service:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Usage: make integration-service SERVICE=<service-name>"; \
		exit 1; \
	fi
	@cd services/$(SERVICE) && $(GOTEST) $(INTEGRATION_TAGS) ./... $(TEST_FLAGS) $(COVERAGE_FLAGS)

# Generate coverage for all services
coverage-all:
	@echo "Generating coverage for all services..."
	@for d in $(PLATFORM_DIR) $(SERVICES_DIRS); do \
		echo "Coverage for $$d..."; \
		(cd $$d && $(GOTEST) ./... -short $(COVERAGE_FLAGS) && $(GOCMD) tool cover -func=coverage.out | tail -1); \
	done

# SonarQube scan
sonar-scan:
	@if [ -z "$$SONAR_TOKEN" ]; then \
		echo "SONAR_TOKEN not set"; \
		exit 1; \
	fi
	@if [ -z "$$SONAR_HOST_URL" ]; then \
		echo "SONAR_HOST_URL not set"; \
		exit 1; \
	fi
	@$(GOTEST) ./... -short -coverprofile=coverage.out -covermode=atomic
	sonar-scanner \
		-Dsonar.projectKey=bhukkad-backend \
		-Dsonar.projectName="Bhukkad Backend" \
		-Dsonar.sources=. \
		-Dsonar.tests=. \
		-Dsonar.test.inclusions=**/*_test.go \
		-Dsonar.exclusions="**/*_test.go,**/migrations/**,**/vendor/**,**/mocks/**,**/integration_test.go,**/tests/**" \
		-Dsonar.go.coverage.reportPaths=coverage.out \
		-Dsonar.go.test.reportPaths=test-report.xml \
		-Dsonar.coverage.exclusions="**/*_test.go,**/mocks/**,**/integration_test.go,**/tests/**,**/*.gen.go" \
		-Dsonar.qualitygate.wait=true

# Run tests with coverage for a specific service
test-service:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Usage: make test-service SERVICE=<service-name>"; \
		exit 1; \
	fi
	@cd services/$(SERVICE) && $(GOTEST) ./... -short $(TEST_FLAGS) $(COVERAGE_FLAGS)

# Run integration tests for a specific service
integration-service:
	@if [ -z "$(SERVICE)" ]; then \
		echo "Usage: make integration-service SERVICE=<service-name>"; \
		exit 1; \
	fi
	@cd services/$(SERVICE) && $(GOTEST) $(INTEGRATION_TAGS) ./... $(TEST_FLAGS) $(COVERAGE_FLAGS)

# Generate coverage for all services
coverage-all:
	@echo "Generating coverage for all services..."
	@for d in $(PLATFORM_DIR) $(SERVICES_DIRS); do \
		echo "Coverage for $$d..."; \
		(cd $$d && $(GOTEST) ./... -short $(COVERAGE_FLAGS) && $(GOCMD) tool cover -func=coverage.out | tail -1); \
	done

# SonarQube scan
sonar-scan:
	@if [ -z "$$SONAR_TOKEN" ]; then \
		echo "SONAR_TOKEN not set"; \
		exit 1; \
	fi
	@if [ -z "$$SONAR_HOST_URL" ]; then \
		echo "SONAR_HOST_URL not set"; \
		exit 1; \
	fi
	@$(GOTEST) ./... -short -coverprofile=coverage.out -covermode=atomic
	sonar-scanner \
		-Dsonar.projectKey=bhukkad-backend \
		-Dsonar.projectName="Bhukkad Backend" \
		-Dsonar.sources=. \
		-Dsonar.tests=. \
		-Dsonar.test.inclusions=**/*_test.go \
		-Dsonar.exclusions="**/*_test.go,**/migrations/**,**/vendor/**,**/mocks/**,**/integration_test.go,**/tests/**" \
		-Dsonar.go.coverage.reportPaths=coverage.out \
		-Dsonar.go.test.reportPaths=test-report.xml \
		-Dsonar.coverage.exclusions="**/*_test.go,**/mocks/**,**/integration_test.go,**/tests/**,**/*.gen.go" \
		-Dsonar.qualitygate.wait=true

# Help
help:
	@echo "Available targets:"
	@echo "  test              - Run all tests (unit + integration)"
	@echo "  test-unit         - Run unit tests only"
	@echo "  test-integration  - Run integration tests (requires Docker)"
	@echo "  test-all          - Run all tests"
	@echo "  coverage          - Generate coverage report"
	@echo "  coverage-html     - Generate HTML coverage report"
	@echo "  coverage-all      - Generate coverage for all services"
	@echo "  test-report       - Generate JUnit test report"
	@echo "  lint              - Run linter"
	@echo "  vet               - Run go vet"
	@echo "  sonar             - Run SonarQube scan"
	@echo "  sonar-scan        - Run SonarQube scan (alias)"
	@echo "  test-service      - Run tests for specific service (SERVICE=name)"
	@echo "  integration-service - Run integration tests for specific service (SERVICE=name)"
	@echo "  coverage-all      - Generate coverage for all services"
	@echo "  clean             - Clean build artifacts"
	@echo "  deps              - Download dependencies"
	@echo "  lint              - Run linter"
	@echo "  vet               - Run go vet"
	@echo "  help              - Show this help"
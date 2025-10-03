# Tweaker Makefile

# Variables
BINARY_NAME=tweaker
BUILD_DIR=bin
GO_FILES=$(shell find . -name "*.go" -type f)

# Default target
.PHONY: all
all: build

# Build the binary
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) cmd/tweaker/main.go
	@echo "✓ Binary built: $(BUILD_DIR)/$(BINARY_NAME)"

# Install the binary globally
.PHONY: install
install: build
	@echo "Installing $(BINARY_NAME) globally..."
	go install cmd/tweaker/main.go
	@echo "✓ $(BINARY_NAME) installed globally"

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	go clean
	@echo "✓ Clean complete"

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	go test -v ./...
	@echo "✓ Tests complete"

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report generated: coverage.html"

# Run tests for specific package
.PHONY: test-pkg
test-pkg:
	@echo "Running tests for package: $(PKG)"
	go test -v ./$(PKG)/...

# Run tests with race detection
.PHONY: test-race
test-race:
	@echo "Running tests with race detection..."
	go test -v -race ./...
	@echo "✓ Race tests complete"

# Format code
.PHONY: fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Code formatted"

# Lint code
.PHONY: lint
lint:
	@echo "Linting code..."
	golangci-lint run
	@echo "✓ Linting complete"

# Tidy dependencies
.PHONY: tidy
tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	@echo "✓ Dependencies tidied"

# Development build (faster, less optimized)
.PHONY: dev
dev:
	@echo "Building for development..."
	@mkdir -p $(BUILD_DIR)
	go build -race -o $(BUILD_DIR)/$(BINARY_NAME) cmd/tweaker/main.go
	@echo "✓ Development binary built: $(BUILD_DIR)/$(BINARY_NAME)"

# Production build (optimized)
.PHONY: prod
prod:
	@echo "Building for production..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o $(BUILD_DIR)/$(BINARY_NAME) cmd/tweaker/main.go
	@echo "✓ Production binary built: $(BUILD_DIR)/$(BINARY_NAME)"

# Cross-compile for multiple platforms
.PHONY: cross-compile
cross-compile:
	@echo "Cross-compiling for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 cmd/tweaker/main.go
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 cmd/tweaker/main.go
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 cmd/tweaker/main.go
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe cmd/tweaker/main.go
	@echo "✓ Cross-compilation complete"

# Run with example commands
.PHONY: example-env
example-env: build
	@echo "Running example env command..."
	./$(BUILD_DIR)/$(BINARY_NAME) env --help

.PHONY: example-resources
example-resources: build
	@echo "Running example resources command..."
	./$(BUILD_DIR)/$(BINARY_NAME) resources --help

# Setup Kind cluster for integration testing
.PHONY: setup-kind
setup-kind:
	@echo "Setting up Kind cluster for integration testing..."
	./scripts/setup-kind-cluster.sh

# Cleanup Kind cluster
.PHONY: cleanup-kind
cleanup-kind:
	@echo "Cleaning up Kind cluster..."
	kind delete cluster --name tweaker-test || true
	@echo "Removing Kind kubeconfig..."
	rm -f test/integration/kind-kubeconfig.yaml

# Run integration tests (requires Kind cluster)
.PHONY: test-integration
test-integration: build
	@echo "Running integration tests..."
	@if ! kubectl cluster-info --context kind-tweaker-test >/dev/null 2>&1; then \
		echo "❌ Kind cluster 'tweaker-test' not found. Run 'make setup-kind' first."; \
		exit 1; \
	fi
	@if [ ! -f "test/integration/kind-kubeconfig.yaml" ]; then \
		echo "❌ Kind kubeconfig not found. Run 'make setup-kind' first."; \
		exit 1; \
	fi
	INTEGRATION_KUBECONFIG="$$(pwd)/test/integration/kind-kubeconfig.yaml" go test -v -tags=integration ./test/integration/...
	@echo "✓ Integration tests complete"

# Run all tests (unit + integration)
.PHONY: test-all
test-all: test test-integration
	@echo "✓ All tests complete"

# Full integration workflow
.PHONY: integration-workflow
integration-workflow: setup-kind test-integration
	@echo "✓ Full integration workflow complete"

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  install        - Build and install globally"
	@echo "  clean          - Clean build artifacts"
	@echo "  test           - Run unit tests"
	@echo "  test-integration - Run integration tests (requires Kind cluster)"
	@echo "  test-all       - Run unit and integration tests"
	@echo "  setup-kind     - Setup Kind cluster for integration testing"
	@echo "  cleanup-kind   - Delete Kind cluster"
	@echo "  integration-workflow - Full setup + integration test workflow"
	@echo "  fmt            - Format code"
	@echo "  lint           - Lint code"
	@echo "  tidy           - Tidy dependencies"
	@echo "  dev            - Development build"
	@echo "  prod           - Production build"
	@echo "  cross-compile  - Cross-compile for multiple platforms"
	@echo "  example-env    - Show env command help"
	@echo "  example-resources - Show resources command help"
	@echo "  help           - Show this help"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  test-pkg PKG=<package> - Run tests for specific package"
	@echo "  test-race      - Run tests with race detection"
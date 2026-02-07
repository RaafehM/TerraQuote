# Makefile for terraquote
# Provides common development tasks including building, testing, and linting

.PHONY: help build test lint lint-docs check-docs format clean install-tools

# Build metadata
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date +%Y-%m-%dT%H:%M:%S)
LDFLAGS := -X github.com/raafeh/terraquote/internal/version.Version=$(VERSION) \
	-X github.com/raafeh/terraquote/internal/version.Commit=$(COMMIT) \
	-X github.com/raafeh/terraquote/internal/version.BuildDate=$(BUILD_DATE)

# Default target
help:
	@echo "Available targets:"
	@echo "  build        - Build the terraquote binary"
	@echo "  test         - Run all tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  lint         - Run all linters (including documentation checks)"
	@echo "  lint-docs    - Run only documentation-related linters"
	@echo "  check-docs   - Check for missing documentation (pre-commit hook)"
	@echo "  format       - Format code and verify documentation"
	@echo "  clean        - Remove build artifacts"
	@echo "  install-tools - Install required development tools"

# Build the binary
build:
	@echo "Building terraquote..."
	@mkdir -p bin
	@go build -ldflags "$(LDFLAGS)" -o bin/terraquote ./cmd/terraquote
	@echo "Build complete: bin/terraquote"

# Display current build metadata
version:
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"
	@echo "Build Date: $(BUILD_DATE)"

# Run all tests
test:
	@echo "Running tests..."
	@go test -tags=unit,integration ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Run all linters (including documentation checks)
lint: install-tools
	@echo "Running linters..."
	@golangci-lint run

# Run only documentation-related linters
lint-docs: install-tools
	@echo "Running documentation linters..."
	@golangci-lint run --disable-all --enable=godot --enable=revive --enable=misspell

# Check for missing documentation (used by pre-commit hook)
check-docs: install-tools
	@echo "Checking for missing documentation..."
	@./scripts/check-docs.sh

# Format code and verify documentation
format:
	@echo "Formatting code..."
	@gofmt -w .
	@goimports -w .
	@echo "Code formatted"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -f coverage.out coverage.html
	@rm -f *.test  # Add this line
	@echo "Clean complete"

# Install required development tools
install-tools:
	@echo "Installing development tools..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8)
	@which goimports > /dev/null || (echo "Installing goimports..." && go install golang.org/x/tools/cmd/goimports@latest)
	@echo "Tools installed"

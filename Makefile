# Makefile for terraquote
# Provides common development tasks including building, testing, and linting

.PHONY: help build test lint lint-docs check-docs format clean install-tools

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
	@go build -o bin/terraquote ./cmd/terraquote
	@echo "Build complete: bin/terraquote"

# Run all tests
test:
	@echo "Running tests..."
	@go test ./...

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
	@echo "Clean complete"

# Install required development tools
install-tools:
	@echo "Installing development tools..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@which goimports > /dev/null || (echo "Installing goimports..." && go install golang.org/x/tools/cmd/goimports@latest)
	@echo "Tools installed"

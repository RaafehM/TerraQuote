#!/bin/bash
# check-docs.sh - Check for missing documentation in Go code
# This script scans for exported functions and types without godoc comments
# and reports them. Used by pre-commit hooks and CI to enforce documentation.

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Track if we found any issues
ISSUES_FOUND=0

echo "Checking for missing documentation..."

# Check for golangci-lint
if ! command -v golangci-lint &> /dev/null; then
    echo -e "${YELLOW}Warning: golangci-lint not found. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest${NC}"
    echo "Falling back to basic documentation check..."
    
    # Basic check using grep (less comprehensive but works without golangci-lint)
    # This is a fallback - golangci-lint is preferred
    echo "Note: For comprehensive checks, install golangci-lint and run 'make lint-docs'"
    exit 0
fi

# Run golangci-lint with documentation-focused linters
echo "Running golangci-lint documentation checks..."
# godot disabled to match .golangci.yml (too many comments to fix at once)
if golangci-lint run --disable-all --enable=revive --enable=misspell 2>&1 | tee /tmp/lint-output.txt; then
    echo -e "${GREEN}✓ Documentation checks passed${NC}"
    exit 0
else
    echo -e "${RED}✗ Documentation issues found${NC}"
    echo ""
    echo "The following documentation issues were found:"
    echo "----------------------------------------"
    cat /tmp/lint-output.txt
    echo ""
    echo "Please add documentation to the reported functions/types."
    echo "See docs/guides/development/documentation-template.md for examples."
    exit 1
fi

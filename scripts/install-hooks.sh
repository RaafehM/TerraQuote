#!/bin/bash
# install-hooks.sh - Install git hooks for terraquote
# This script copies hooks from .githooks/ to .git/hooks/

set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "Installing git hooks..."

# Check if we're in a git repository
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    echo -e "${RED}Error: Not in a git repository${NC}"
    exit 1
fi

# Get the git hooks directory
GIT_HOOKS_DIR="$(git rev-parse --git-dir)/hooks"
SOURCE_HOOKS_DIR=".githooks"

# Check if source hooks directory exists
if [ ! -d "$SOURCE_HOOKS_DIR" ]; then
    echo -e "${RED}Error: Source hooks directory $SOURCE_HOOKS_DIR not found${NC}"
    exit 1
fi

# Create hooks directory if it doesn't exist
mkdir -p "$GIT_HOOKS_DIR"

# Install each hook
INSTALLED=0
for hook in "$SOURCE_HOOKS_DIR"/*; do
    if [ -f "$hook" ]; then
        hook_name=$(basename "$hook")
        target="$GIT_HOOKS_DIR/$hook_name"
        
        # Copy the hook
        cp "$hook" "$target"
        
        # Make it executable
        chmod +x "$target"
        
        echo -e "${GREEN}✓ Installed $hook_name${NC}"
        INSTALLED=$((INSTALLED + 1))
    fi
done

if [ $INSTALLED -eq 0 ]; then
    echo -e "${YELLOW}Warning: No hooks found in $SOURCE_HOOKS_DIR${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}Successfully installed $INSTALLED git hook(s)${NC}"
echo ""
echo "To bypass hooks in an emergency, use: git commit --no-verify"
echo "To uninstall hooks, delete files from: $GIT_HOOKS_DIR"

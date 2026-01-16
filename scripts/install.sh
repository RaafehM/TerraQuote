#!/bin/bash
# install.sh - Installation script for terraquote
# Detects OS/architecture and installs the appropriate binary

set -e

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
REPO="raafeh/terraquote"
INSTALL_DIR="${HOME}/.local/bin"
VERSION="${TERRAQUOTE_VERSION:-latest}"

# Detect OS and architecture
detect_platform() {
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)
    
    case $ARCH in
        x86_64)
            ARCH="amd64"
            ;;
        arm64|aarch64)
            ARCH="arm64"
            ;;
        *)
            echo -e "${RED}Unsupported architecture: $ARCH${NC}"
            exit 1
            ;;
    esac
    
    case $OS in
        linux)
            PLATFORM="linux_${ARCH}"
            ;;
        darwin)
            PLATFORM="darwin_${ARCH}"
            ;;
        *)
            echo -e "${RED}Unsupported OS: $OS${NC}"
            exit 1
            ;;
    esac
    
    echo -e "${BLUE}Detected platform: $PLATFORM${NC}"
}

# Get latest version from GitHub
get_latest_version() {
    if [ "$VERSION" = "latest" ]; then
        VERSION=$(curl -s "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    fi
    echo -e "${BLUE}Installing terraquote version: $VERSION${NC}"
}

# Download binary
download_binary() {
    URL="https://github.com/${REPO}/releases/download/${VERSION}/terraquote_${VERSION}_${PLATFORM}.tar.gz"
    
    echo -e "${BLUE}Downloading from: $URL${NC}"
    
    # Create temporary directory
    TMP_DIR=$(mktemp -d)
    trap "rm -rf $TMP_DIR" EXIT
    
    # Download and extract
    curl -L -o "${TMP_DIR}/terraquote.tar.gz" "$URL"
    tar -xzf "${TMP_DIR}/terraquote.tar.gz" -C "$TMP_DIR"
    
    # Verify binary exists
    if [ ! -f "${TMP_DIR}/terraquote" ]; then
        echo -e "${RED}Error: Binary not found in archive${NC}"
        exit 1
    fi
    
    # Create install directory
    mkdir -p "$INSTALL_DIR"
    
    # Install binary
    cp "${TMP_DIR}/terraquote" "${INSTALL_DIR}/terraquote"
    chmod +x "${INSTALL_DIR}/terraquote"
    
    echo -e "${GREEN}✓ Binary installed to ${INSTALL_DIR}/terraquote${NC}"
}

# Verify installation
verify_installation() {
    if [ -f "${INSTALL_DIR}/terraquote" ]; then
        VERSION_OUT=$("${INSTALL_DIR}/terraquote" version 2>&1 || echo "")
        if [ -n "$VERSION_OUT" ]; then
            echo -e "${GREEN}✓ Installation verified${NC}"
            echo -e "${BLUE}$VERSION_OUT${NC}"
        else
            echo -e "${YELLOW}⚠ Installation complete but version check failed${NC}"
        fi
    else
        echo -e "${RED}✗ Installation failed${NC}"
        exit 1
    fi
}

# Add to PATH
add_to_path() {
    SHELL_RC=""
    case $SHELL in
        */zsh)
            SHELL_RC="${HOME}/.zshrc"
            ;;
        */bash)
            SHELL_RC="${HOME}/.bashrc"
            ;;
        *)
            SHELL_RC="${HOME}/.profile"
            ;;
    esac
    
    if ! grep -q "${INSTALL_DIR}" "$SHELL_RC" 2>/dev/null; then
        echo "" >> "$SHELL_RC"
        echo "# terraquote" >> "$SHELL_RC"
        echo "export PATH=\"\$PATH:${INSTALL_DIR}\"" >> "$SHELL_RC"
        echo -e "${GREEN}✓ Added ${INSTALL_DIR} to PATH in $SHELL_RC${NC}"
        echo -e "${YELLOW}Run 'source $SHELL_RC' or restart your terminal${NC}"
    else
        echo -e "${BLUE}PATH already configured${NC}"
    fi
}

# Main installation
main() {
    echo -e "${BLUE}Installing terraquote...${NC}"
    echo ""
    
    detect_platform
    get_latest_version
    download_binary
    verify_installation
    add_to_path
    
    echo ""
    echo -e "${GREEN}Installation complete!${NC}"
    echo -e "${BLUE}Run 'terraquote --help' to get started${NC}"
}

# Run installation
main

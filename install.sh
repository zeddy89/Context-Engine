#!/bin/bash
set -e

# Context Engine Installer
# Usage: curl -fsSL https://raw.githubusercontent.com/zeddy89/Context-Engine/v4-go-rewrite/install.sh | bash

VERSION="${CE_VERSION:-latest}"
INSTALL_DIR="${CE_INSTALL_DIR:-$HOME/.local/bin}"
REPO="zeddy89/Context-Engine"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

info() { echo -e "${GREEN}[INFO]${NC} $1"; }
warn() { echo -e "${YELLOW}[WARN]${NC} $1"; }
error() { echo -e "${RED}[ERROR]${NC} $1"; exit 1; }

# Detect OS
detect_os() {
    case "$(uname -s)" in
        Linux*)  OS="linux" ;;
        Darwin*) OS="darwin" ;;
        MINGW*|MSYS*|CYGWIN*) OS="windows" ;;
        *) error "Unsupported operating system: $(uname -s)" ;;
    esac
}

# Detect architecture
detect_arch() {
    case "$(uname -m)" in
        x86_64|amd64) ARCH="amd64" ;;
        arm64|aarch64) ARCH="arm64" ;;
        *) error "Unsupported architecture: $(uname -m)" ;;
    esac
}

# Get latest version from GitHub
get_latest_version() {
    if [ "$VERSION" = "latest" ]; then
        VERSION=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep '"tag_name"' | sed -E 's/.*"([^"]+)".*/\1/')
        if [ -z "$VERSION" ]; then
            error "Failed to fetch latest version"
        fi
    fi
    info "Installing Context Engine ${VERSION}"
}

# Download and install
install() {
    SUFFIX=""
    if [ "$OS" = "windows" ]; then
        SUFFIX=".exe"
    fi

    BINARY_NAME="ce-${OS}-${ARCH}${SUFFIX}"
    DOWNLOAD_URL="https://github.com/${REPO}/releases/download/${VERSION}/${BINARY_NAME}"

    info "Downloading from ${DOWNLOAD_URL}"

    # Create install directory if it doesn't exist
    mkdir -p "$INSTALL_DIR"

    # Download binary
    TMP_FILE=$(mktemp)
    if ! curl -fsSL "$DOWNLOAD_URL" -o "$TMP_FILE"; then
        rm -f "$TMP_FILE"
        error "Failed to download binary. Check if release ${VERSION} exists."
    fi

    # Install binary
    INSTALL_PATH="${INSTALL_DIR}/ce${SUFFIX}"
    mv "$TMP_FILE" "$INSTALL_PATH"
    chmod +x "$INSTALL_PATH"

    info "Installed to ${INSTALL_PATH}"

    # Check if install dir is in PATH
    if [[ ":$PATH:" != *":$INSTALL_DIR:"* ]]; then
        warn "${INSTALL_DIR} is not in your PATH"
        echo ""
        echo "Add it to your shell config:"
        echo "  echo 'export PATH=\"\$PATH:${INSTALL_DIR}\"' >> ~/.bashrc"
        echo "  source ~/.bashrc"
        echo ""
    fi

    # Verify installation
    if command -v ce &> /dev/null; then
        info "Installation complete!"
        ce version
    else
        info "Installation complete! Run 'ce version' to verify."
    fi
}

main() {
    echo ""
    echo "=================================="
    echo "  Context Engine Installer"
    echo "=================================="
    echo ""

    detect_os
    detect_arch
    info "Detected: ${OS}/${ARCH}"

    get_latest_version
    install

    echo ""
    echo "Get started:"
    echo "  ce new my-project"
    echo "  cd my-project"
    echo "  ce init -D \"your project description\""
    echo "  ce loop"
    echo ""
}

main

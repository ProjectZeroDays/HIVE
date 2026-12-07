#!/bin/bash
# OpenFable (HIVE) Installation Script
# Installs OpenFable via .deb package from GitHub Releases
set -euo pipefail

VERSION="${1:-1.0.0}"
ARCH="${2:-amd64}"
REPO="ProjectZeroDays/HIVE"
RELEASE_TAG="${VERSION}"

echo "=== OpenFable Installer ==="
echo "Version: $VERSION"
echo "Arch: $ARCH"
echo ""

# Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower-case]')"
if [ "$OS" != "linux" ]; then
    echo "Error: This installer currently supports Linux only."
    exit 1
fi

# Check for root
if [ "$EUID" -ne 0 ]; then
    echo "Please run as root (use sudo)."
    exit 1
fi

echo "Downloading OpenFable $VERSION for $ARCH..."
DEB_URL="https://github.com/${REPO}/releases/download/${RELEASE_TAG}/openfable_${VERSION}_${ARCH}.deb"
TMPFILE=$(mktemp)

curl -fsSL -o "$TMPFILE" "${DEB_URL}" || {
    echo "Failed to download $DEB_URL"
    rm -f "$TMPFILE"
    exit 1
}

echo "Installing OpenFable..."
dpkg -i "$TMPFILE" || apt-get install -y -f
rm -f "$TMPFILE"

echo ""
echo "========================================="
echo "OpenFable installed successfully!"
echo "========================================="
echo ""
echo "Run: openfable --help"
echo "Run: openfable --help"
echo ""
echo "For first-time setup, run: python3 setup.py"
echo "Or configure Tailscale: python3 setup.py --configure-tailscale --tailscale-authkey <key>"
echo ""

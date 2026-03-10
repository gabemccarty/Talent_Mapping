#!/usr/bin/env bash
# Add this app's bin and project root to PATH so you can run the binary and use make from anywhere.
# Usage: source scripts/setup-path.sh   (from repo root)
# Or: . scripts/setup-path.sh

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]:-.}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BIN_DIR="$REPO_ROOT/bin"

mkdir -p "$BIN_DIR"
if [[ ":$PATH:" != *":$BIN_DIR:"* ]]; then
  export PATH="$BIN_DIR:$PATH"
  echo "Added $BIN_DIR to PATH"
fi
if [[ ":$PATH:" != *":$REPO_ROOT:"* ]]; then
  export PATH="$REPO_ROOT:$PATH"
  echo "Added $REPO_ROOT to PATH"
fi
echo "Run 'make install' from repo root to install the talent-mapping binary to $BIN_DIR"

#!/usr/bin/env bash
set -euo pipefail

GO_BIN="${GO_BIN:-$HOME/.local/go1.20/bin/go}"
if ! command -v "$GO_BIN" >/dev/null 2>&1; then
  GO_BIN="go"
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"
mkdir -p dist

LDFLAGS="-s -w"

echo "==> Go version: $("$GO_BIN" version)"

echo "==> Building Windows 7~11 (amd64)..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o dist/phone-airmouse-win-amd64.exe .

echo "==> Building Windows 7~11 (386 / 32-bit)..."
CGO_ENABLED=0 GOOS=windows GOARCH=386 "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o dist/phone-airmouse-win-386.exe .

echo "==> Building macOS Apple Silicon (arm64)..."
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o dist/phone-airmouse-mac-arm64 .

echo "==> Building macOS Intel (amd64)..."
CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o dist/phone-airmouse-mac-amd64 .

echo "==> Building Linux ARM64 (Raspberry Pi / ARM SBC)..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o dist/phone-airmouse-linux-arm64 .

echo "==> Building Linux x64 (Ubuntu / Debian)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o dist/phone-airmouse-linux-amd64 .

echo ""
echo "==> Build complete! Artifacts in dist/:"
ls -lh dist/

#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CORE_DIR="$ROOT_DIR/core"
DIST_DIR="$ROOT_DIR/dist"

mkdir -p "$DIST_DIR"

echo "🧪 Exécution de la suite de tests Go..."
(cd "$CORE_DIR" && go test -count=1 -v ./...)

echo "🔨 Compilation de just-a-guard-cli (Linux, macOS, Windows)..."

(
  cd "$CORE_DIR"
  CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$DIST_DIR/just-a-guard-cli-linux-amd64" ./cmd/cli
  CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o "$DIST_DIR/just-a-guard-cli-linux-arm64" ./cmd/cli
  CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$DIST_DIR/just-a-guard-cli-darwin-amd64" ./cmd/cli
  CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o "$DIST_DIR/just-a-guard-cli-darwin-arm64" ./cmd/cli
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$DIST_DIR/just-a-guard-cli-windows-amd64.exe" ./cmd/cli
)

echo "🔐 Génération des empreintes SHA-256..."
(
  cd "$DIST_DIR"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum just-a-guard-cli-* > SHA256SUMS.txt
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 just-a-guard-cli-* > SHA256SUMS.txt
  fi
)

echo "✅ Binaires générés dans $DIST_DIR :"
ls -lh "$DIST_DIR"

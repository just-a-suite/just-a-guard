#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CORE_DIR="$ROOT_DIR/core"
ANDROID_LIBS_DIR="$ROOT_DIR/clients/android/app/libs"

if ! command -v gomobile &> /dev/null; then
  echo "❌ Erreur : 'gomobile' n'est pas installé ou absent du PATH."
  echo "   Installez-le avec :"
  echo "   go install golang.org/x/mobile/cmd/gomobile@latest && gomobile init"
  exit 1
fi

echo "🧪 Validation des tests Go avant export Android..."
(cd "$CORE_DIR" && go test -count=1 -v ./...)

mkdir -p "$ANDROID_LIBS_DIR"

echo "📦 Compilation de l'archive native Android (justaguard.aar)..."
(
  cd "$CORE_DIR"
  gomobile bind -v -target=android -androidapi 26 -o "$ANDROID_LIBS_DIR/justaguard.aar" .
)

echo "✅ Archive Android générée avec succès : $ANDROID_LIBS_DIR/justaguard.aar"

#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

mkdir -p dist

echo "Compilation de LecteurMD.exe (Windows x64, interface graphique)…"
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build \
  -trimpath \
  -ldflags="-H windowsgui -s -w" \
  -o dist/LecteurMD.exe \
  ./cmd/lecteurmd

echo "Binaire produit : $ROOT/dist/LecteurMD.exe"
if command -v file >/dev/null 2>&1; then
  file dist/LecteurMD.exe
fi

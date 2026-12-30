#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-dist}"
mkdir -p "$OUT_DIR"

targets=(
  "linux amd64 filternet-desktop-linux-amd64"
  "linux arm64 filternet-desktop-linux-arm64"
  "windows amd64 filternet-desktop-windows-amd64.exe"
  "windows arm64 filternet-desktop-windows-arm64.exe"
  "darwin amd64 filternet-desktop-macos-amd64"
  "darwin arm64 filternet-desktop-macos-arm64"
)

for entry in "${targets[@]}"; do
  read -r goos goarch outname <<< "$entry"
  echo "Building $outname ($goos/$goarch)..."
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -ldflags="-s -w" -o "$OUT_DIR/$outname" ./cmd/filternet-desktop
done

echo "All FilterNet Desktop Studio binaries built in $OUT_DIR"

#!/usr/bin/env bash
set -euo pipefail

OUT_DIR="${1:-dist}"
mkdir -p "$OUT_DIR"
rm -f "$OUT_DIR"/filternet-desktop-* "$OUT_DIR"/filternet-go-* "$OUT_DIR"/SHA256SUMS.txt

targets=(
  "linux amd64 filternet-desktop-linux-amd64 ./cmd/filternet-desktop"
  "linux arm64 filternet-desktop-linux-arm64 ./cmd/filternet-desktop"
  "windows amd64 filternet-desktop-windows-amd64.exe ./cmd/filternet-desktop"
  "windows arm64 filternet-desktop-windows-arm64.exe ./cmd/filternet-desktop"
  "darwin amd64 filternet-desktop-macos-amd64 ./cmd/filternet-desktop"
  "darwin arm64 filternet-desktop-macos-arm64 ./cmd/filternet-desktop"
  "linux amd64 filternet-go-linux-amd64 ./cmd/filternet-go"
  "linux arm64 filternet-go-linux-arm64 ./cmd/filternet-go"
  "windows amd64 filternet-go-windows-amd64.exe ./cmd/filternet-go"
  "windows arm64 filternet-go-windows-arm64.exe ./cmd/filternet-go"
  "darwin amd64 filternet-go-macos-amd64 ./cmd/filternet-go"
  "darwin arm64 filternet-go-macos-arm64 ./cmd/filternet-go"
)

for entry in "${targets[@]}"; do
  read -r goos goarch outname pkgpath <<< "$entry"
  echo "Building $outname ($goos/$goarch)..."
  CGO_ENABLED=0 GOOS="$goos" GOARCH="$goarch" go build -trimpath -ldflags="-s -w" -o "$OUT_DIR/$outname" "$pkgpath"
done

(cd "$OUT_DIR" && sha256sum filternet-desktop-* filternet-go-* > SHA256SUMS.txt)
echo "All FilterNet v3.2.0 Desktop Studio and CLI binaries built in $OUT_DIR"

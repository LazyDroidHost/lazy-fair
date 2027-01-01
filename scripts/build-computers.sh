#!/usr/bin/env bash
# Builds LazyFair for computers into dist/, with checksums: scripts/build-computers.sh v1.0.0
set -euo pipefail
cd "$(dirname "$0")/.."

rm -rf dist
mkdir dist
for target in linux-amd64 linux-arm64 linux-armv7 macos-arm64 macos-amd64 windows-amd64; do
  os="${target%-*}"
  arch="${target#*-}"
  file="lazy-fair-$target"
  if [ "$os" = windows ]; then file="$file.exe"; fi
  CGO_ENABLED=0 GOOS="${os/macos/darwin}" GOARCH="${arch/armv7/arm}" GOARM=7 \
    go build -trimpath -ldflags "-s -w -X main.version=${1:-dev}" -o "dist/$file" .
done
cd dist
if command -v sha256sum >/dev/null; then sha256sum -- lazy-fair-*; else shasum -a 256 -- lazy-fair-*; fi > SHA256SUMS.txt

#!/usr/bin/env bash
# Downloads ldh, which packs and signs the web app, to bin/. For the 64-bit Linux machines of GitHub Actions.
set -euo pipefail
cd "$(dirname "$0")/.."

# ldh gets the signing key, so take exactly this file. For a newer version, change both lines together.
version=v1.2.0
checksum=8af9a4fc675ed4f218f813682f85594cc2781abec1b53abea9c0cfe18c8afded
file=ldh-linux-amd64
mkdir -p bin
gh release download "$version" --repo LazyDroidHost/ldh-cli --pattern "$file" --dir bin --clobber
echo "$checksum  bin/$file" | sha256sum --check
mv "bin/$file" bin/ldh
chmod +x bin/ldh

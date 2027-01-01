#!/usr/bin/env bash
# Builds LazyFair for Android into build/, ready for "ldh pack build". The version is the first word after it.
# Needs Go and the Android NDK, whose folder is in ANDROID_NDK_HOME. GitHub's Ubuntu machines have both.
set -euo pipefail
version="${1:-dev}"
cd "$(dirname "$0")/.."

compilers=("${ANDROID_NDK_HOME:?Set it to the folder of the Android NDK}"/toolchains/llvm/prebuilt/*/bin)
rm -rf build
mkdir build
cp ldh.json build/

# $1: the folder, $2: Go's name of the processor, $3: the start of the compiler's name.
# 28 is Android 9, the oldest one that LazyDroidHost runs on.
build() {
  CGO_ENABLED=1 GOOS=android GOARCH="$2" GOARM=7 CC="${compilers[0]}/$3"28-clang \
    go build -trimpath -ldflags "-s -w -X main.version=$version" -o "build/bin/$1/lazy-fair" .
}
build arm64-v8a arm64 aarch64-linux-android
build armeabi-v7a arm armv7a-linux-androideabi

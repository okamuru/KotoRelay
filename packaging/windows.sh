#!/usr/bin/env bash
set -euo pipefail
export GOOS=windows CGO_ENABLED=1
case "$1" in
  amd64) prefix=x86_64-w64-mingw32 ;;
  arm64) prefix=aarch64-w64-mingw32 ;;
  *) exit 2 ;;
esac
export GOARCH=$1 CC=$prefix-clang CXX=$prefix-clang++
if [[ "$1" == arm64 ]]; then
  npm ci --ignore-scripts --no-audit --no-fund
  node packaging/webgpu.cjs
fi
mkdir -p "build/$1"
"$prefix-windres" -i packaging/icon.rc -o "resource_windows_$1.syso"
go build -trimpath -mod=readonly -buildvcs=false -tags desktop,production \
  -ldflags '-H windowsgui -s -w -extldflags=-static' -o "build/$1/KotoRelay.exe" .

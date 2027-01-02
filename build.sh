#!/usr/bin/env bash
# Engine5'i Docker olmadan Linux ve Windows için derler: dist/engine5, dist/engine5.exe
#   GOARCH=arm64 ./build.sh   # başka bir işlemci için (varsayılan: amd64)
set -euo pipefail
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOARCH="${GOARCH:-amd64}"
GOOS=linux go build -trimpath -ldflags='-s -w' -o dist/engine5 ./cmd/engine5
GOOS=windows go build -trimpath -ldflags='-s -w' -o dist/engine5.exe ./cmd/engine5
ls -lh dist

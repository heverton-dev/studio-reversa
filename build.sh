#!/usr/bin/env sh
set -eu
mkdir -p bin
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=1.0.0" -o bin/studio-reversa ./cmd/server
echo "Build Linux concluido: bin/studio-reversa"

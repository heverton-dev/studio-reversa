#!/usr/bin/env sh
set -eu
mkdir -p bin

APPVER="$(tr -d '[:space:]' < VERSION)"
if [ -z "$APPVER" ]; then
  echo "Erro: VERSION vazia" >&2
  exit 1
fi

echo "[1/4] Sincronizando versao unica v${APPVER}..."
python3 scripts/sync_version.py

echo "[2/4] Compilando binarios estaticos Desktop Linux/macOS v${APPVER} (CGO_ENABLED=0)..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=${APPVER}" -o bin/studio-reversa-linux-amd64 ./cmd/server
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w -X main.version=${APPVER}" -o bin/studio-reversa-linux-arm64 ./cmd/server
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="-s -w -X main.version=${APPVER}" -o bin/studio-reversa-darwin-amd64 ./cmd/server
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="-s -w -X main.version=${APPVER}" -o bin/studio-reversa-darwin-arm64 ./cmd/server

echo "[3/4] Empacotando pacote universal do Launcher (bin/studio-reversa.zip v${APPVER})..."
python3 scripts/pack_launcher_zip.py

echo "[4/4] Build multi-SO concluido em bin/ (v${APPVER})."

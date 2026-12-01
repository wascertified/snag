#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

MODE="${1:-release}"
SNAG_VERSION="${SNAG_VERSION:-0.1.0}"
SNAG_REPO="${SNAG_REPO:-}"
LDX="-X main.appVersion=${SNAG_VERSION} -X main.updateRepo=${SNAG_REPO}"

if ! command -v go >/dev/null 2>&1; then
  echo "Go is not installed. Install golang (1.26+)."
  exit 1
fi
if ! command -v npm >/dev/null 2>&1; then
  echo "Node.js is not installed."
  exit 1
fi

echo "[1/4] Installing frontend packages"
pushd frontend >/dev/null
npm install --no-audit --no-fund

echo "[2/4] Building frontend"
npm run build
popd >/dev/null

echo "[3/4] Fetching Go modules"
GOTOOLCHAIN=auto go mod tidy

echo "[4/4] Building Snag"
mkdir -p bin
if [ "$MODE" = "debug" ]; then
  go build -ldflags "$LDX" -o bin/snag-debug .
  echo "Done: bin/snag-debug"
else
  go build -tags production -trimpath -buildvcs=false -ldflags "-w -s $LDX" -o bin/snag .
  echo "Done: bin/snag"
fi

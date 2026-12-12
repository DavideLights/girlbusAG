#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

mkdir -p dist/web

echo "[girlbusAG] Building WebAssembly binary..."
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o dist/web/girlbus.wasm .

# Locate wasm_exec.js from Go's GOROOT
GOROOT_DIR="$(go env GOROOT)"
WASM_EXEC=""
for candidate in "$GOROOT_DIR/misc/wasm/wasm_exec.js" "$GOROOT_DIR/lib/wasm/wasm_exec.js"; do
  if [[ -f "$candidate" ]]; then
    WASM_EXEC="$candidate"
    break
  fi
done

if [[ -n "$WASM_EXEC" ]]; then
  cp "$WASM_EXEC" dist/web/wasm_exec.js
else
  echo "[girlbusAG] Warning: wasm_exec.js not found in GOROOT ($GOROOT_DIR)"
fi

if command -v brotli >/dev/null 2>&1; then
  echo "[girlbusAG] Compressing girlbus.wasm with brotli..."
  brotli -f -q 11 dist/web/girlbus.wasm -o dist/web/girlbus.wasm.br
fi

cp scripts/index.html dist/web/index.html

echo "[girlbusAG] Done: dist/web/"

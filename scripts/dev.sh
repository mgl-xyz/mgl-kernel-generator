#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

cleanup() {
  trap - INT TERM EXIT
  kill 0 2>/dev/null || true
}
trap cleanup INT TERM EXIT

echo "==> API  http://127.0.0.1:8090"
echo "==> Web  http://127.0.0.1:5173  (Vite 热更新，代理到 API)"
echo "    Ctrl+C 同时停止前后端"

go run ./cmd/mgl-gen/ &
(
  cd web
  npm install
  npm run dev
)

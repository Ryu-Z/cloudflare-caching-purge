#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_DIR="${ROOT_DIR}/backend"
FRONTEND_DIR="${ROOT_DIR}/frontend"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

mkdir -p "${BACKEND_DIR}/.cache/go-build" "${BACKEND_DIR}/.cache/gomod"

cleanup() {
  if [[ -n "${FRONTEND_PID:-}" ]]; then
    kill "${FRONTEND_PID}" >/dev/null 2>&1 || true
  fi
  if [[ -n "${BACKEND_PID:-}" ]]; then
    kill "${BACKEND_PID}" >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

echo "[1/5] 后端单元/集成测试"
(
  cd "${BACKEND_DIR}"
  GOCACHE="$(pwd)/.cache/go-build" \
  GOMODCACHE="$(pwd)/.cache/gomod" \
  go test ./...
)

echo "[2/5] 生成后端 HTML 报告"
(
  cd "${BACKEND_DIR}"
  GOCACHE="$(pwd)/.cache/go-build" \
  GOMODCACHE="$(pwd)/.cache/gomod" \
  bash scripts/go-test-report.sh
)

echo "[3/5] 前端构建"
(
  cd "${FRONTEND_DIR}"
  npm run build
)

echo "[4/5] 启动前后端服务"
(
  cd "${BACKEND_DIR}"
  mkdir -p data
  GOCACHE="$(pwd)/.cache/go-build" \
  GOMODCACHE="$(pwd)/.cache/gomod" \
  go run ./cmd/server
) >/tmp/cloudflare-caching-purge-backend.log 2>&1 &
BACKEND_PID=$!

(
  cd "${FRONTEND_DIR}"
  npm run dev -- --host 127.0.0.1
) >/tmp/cloudflare-caching-purge-frontend.log 2>&1 &
FRONTEND_PID=$!

sleep 3

echo "[5/5] 前端 E2E 与报告"
(
  cd "${FRONTEND_DIR}"
  find tests/logs -maxdepth 1 -type f -delete
  find tests/screenshots -maxdepth 1 -type f -delete
  find tests/snapshots -maxdepth 1 -type f -delete
  npm run test:e2e
  npm run test:e2e:report
)

echo
echo "测试完成。"
echo "后端报告: ${ROOT_DIR}/reports/go-test-report.html"
echo "前端报告: ${ROOT_DIR}/frontend/tests/reports/frontend-test-report.html"

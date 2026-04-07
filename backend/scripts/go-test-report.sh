#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
ROOT_DIR="$(cd "${BACKEND_DIR}/.." && pwd)"

mkdir -p "${ROOT_DIR}/reports"

cd "${BACKEND_DIR}"
go test -json ./... > "${ROOT_DIR}/reports/go-test-report.json"
go run ./scripts/go_test_report.go \
  -input "${ROOT_DIR}/reports/go-test-report.json" \
  -output "${ROOT_DIR}/reports/go-test-report.html"

echo "Go HTML 测试报告已生成: ${ROOT_DIR}/reports/go-test-report.html"

#!/usr/bin/env bash
# Bhukkad load test runner (wraps scripts/k6/load-test-100k.js).
# Usage:
#   ./scripts/loadtest.sh [BASE_URL]
# Env: BASE_URL (default http://localhost:8090), TOKEN, RESTAURANT_ID, MENU_ITEM_UUID
#
# NOTE: scripts/k6/load-test-100k.js uses a closed-model ramping-VU
# executor; VU counts in its comments are nominal, not measured TPS.
# For certified 100K TPS evidence, run an open-model constant-arrival-rate
# test (distributed k6 runners) against a staging stack and record
# achieved RPS, p99 latency, and error rate per stage.
set -euo pipefail

BASE_URL="${1:-${BASE_URL:-http://localhost:8090}}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"

command -v k6 >/dev/null 2>&1 || { echo "k6 not found: install k6 (https://k6.io/docs/get-started/installation/)"; exit 1; }

echo "Running load test against $BASE_URL (script: scripts/k6/load-test-100k.js)"
k6 run -e BASE_URL="$BASE_URL" \
       -e TOKEN="${TOKEN:-}" \
       -e RESTAURANT_ID="${RESTAURANT_ID:-}" \
       -e MENU_ITEM_UUID="${MENU_ITEM_UUID:-}" \
       "$ROOT/scripts/k6/load-test-100k.js"

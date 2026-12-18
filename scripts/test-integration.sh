#!/usr/bin/env bash
# Run integration tests (files with the `integration` build tag) for every
# Go module that has them. Requires a reachable Docker daemon — the tests
# use platform/testcontainers to spin up PostgreSQL/Redis/Kafka themselves.
#
# Coverage: each module's integration run also emits a coverprofile. These are
# merged into coverage-integration.out so SonarQube can credit lines that are
# only reachable through a real dependency (Postgres/Redis/Kafka).
#
# Usage:
#   ./scripts/test-integration.sh
#   MODULES="services/identity services/auth" ./scripts/test-integration.sh
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

export TESTCONTAINERS_RYUK_DISABLED="${TESTCONTAINERS_RYUK_DISABLED:-true}"

if ! docker info >/dev/null 2>&1; then
  echo "WARNING: Docker daemon not reachable — integration tests will be skipped by RequireDocker" >&2
fi

if [ -n "${MODULES:-}" ]; then
  # shellcheck disable=SC2206
  MODS=($MODULES)
else
  MODS=(platform gen/go services/admin services/auth services/catalog services/commerce services/engagement services/gateway services/identity services/notification services/platform-lib services/tenant)
fi

MERGED="$ROOT/coverage-integration.out"
: > "$MERGED"
echo "mode: atomic" > "$MERGED"

FAILED=0
for mod in "${MODS[@]}"; do
  [ -d "$mod" ] || continue
  if ! grep -rl --include='*.go' -m1 '//go:build integration' "$mod" >/dev/null 2>&1; then
    echo "SKIP $mod (no integration-tagged tests)"
    continue
  fi
  echo "=== INTEGRATION $mod ==="
  name="$(echo "$mod" | tr '/' '_')"
  prof="/tmp/${name}.integration.cover.out"
  if ! (cd "$mod" && go test -tags=integration -count=1 -timeout "${INTEGRATION_TIMEOUT:-20m}" \
        -covermode=atomic -coverprofile="$prof" ./...); then
    echo "FAIL: $mod"
    FAILED=1
  fi
  if [ -s "$prof" ]; then
    tail -n +2 "$prof" >> "$MERGED"
    mod_cov="$(go tool cover -func="$prof" 2>/dev/null | tail -1 | awk '{print $NF}' | tr -d '%')"
    echo "--- integration coverage: $mod = ${mod_cov:-n/a}%"
  else
    echo "--- integration coverage: $mod = no profile"
  fi
done

echo "=== MERGED INTEGRATION COVERAGE ==="
TOTAL="$(go tool cover -func="$MERGED" 2>/dev/null | tail -1 | awk '{print $NF}' | tr -d '%')"
echo "integration statements coverage: ${TOTAL:-?}%"

exit "$FAILED"

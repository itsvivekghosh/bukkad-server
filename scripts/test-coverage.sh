#!/usr/bin/env bash
# Run unit tests for every Go module in go.work (or $MODULES subset),
# merge coverprofiles into ./coverage.out for SonarQube, and optionally
# enforce a minimum total coverage via COVERAGE_MIN (e.g. COVERAGE_MIN=100).
#
# Usage:
#   ./scripts/test-coverage.sh
#   MODULES="platform services/identity" ./scripts/test-coverage.sh
#   COVERAGE_MIN=100 ./scripts/test-coverage.sh   # merged total gate
#   COVERAGE_MIN_PER_MODULE=100 ./scripts/test-coverage.sh  # per-module gate (generated modules skipped)
#   RUN_JUNIT=1 ./scripts/test-coverage.sh   # also emit reports/test-report-*.xml
set -uo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# Modules whose code is generated (protobuf/etc.) and therefore not expected to
# be covered by unit tests. They still run/tests but are skipped by the
# per-module gate.
GENERATED_MODULES="${GENERATED_MODULES:-gen/go}"

if [ -n "${MODULES:-}" ]; then
  # shellcheck disable=SC2206
  MODS=($MODULES)
else
  MODS=(platform gen/go services/admin services/auth services/catalog services/commerce services/engagement services/gateway services/identity services/notification services/platform-lib services/tenant)
fi

MERGED="$ROOT/coverage.out"
REPORTS="$ROOT/reports"
mkdir -p "$REPORTS" "$(dirname "$MERGED")"
: > "$MERGED"
echo "mode: atomic" > "$MERGED"

# Product profile = every module EXCEPT generated code (protobuf etc).
# Generated code is excluded from the SonarQube denominator (see
# sonar-project.properties: sonar.coverage.exclusions=**/gen/**), so it must
# also be excluded from the coverage gate, otherwise 100% is unreachable.
PRODUCT="$ROOT/coverage-product.out"
: > "$PRODUCT"
echo "mode: atomic" > "$PRODUCT"

FAILED=0
for mod in "${MODS[@]}"; do
  [ -d "$mod" ] || { echo "SKIP missing module: $mod"; continue; }
  name="$(echo "$mod" | tr '/' '_')"
  prof="/tmp/${name}.cover.out"
  json="/tmp/${name}.test.json"
  echo "=== TEST $mod ==="
  # -count=1: never serve stale cached test results in CI.
  if (cd "$mod" && go test ./... -count=1 -coverprofile="$prof" -covermode=atomic -json 2>/dev/null | tee "$json" | grep -E '"Action":"(fail|pass)"' | tail -1); then
    :
  fi
  # go test exit status is lost through the pipe; recover it from the JSON stream.
  if grep -q '"Action":"fail"' "$json" 2>/dev/null; then
    echo "FAIL: $mod"
    FAILED=1
  else
    echo "PASS: $mod"
  fi
  if [ -s "$prof" ]; then
    tail -n +2 "$prof" >> "$MERGED"
    mod_cov="$(go tool cover -func="$prof" 2>/dev/null | tail -1 | awk '{print $NF}' | tr -d '%')"
    echo "--- coverage: $mod = ${mod_cov:-n/a}%"
    is_generated=0
    for g in ${GENERATED_MODULES//,/ }; do
      if [ "$mod" = "$g" ]; then is_generated=1; fi
    done
    if [ "$is_generated" -eq 0 ]; then
      tail -n +2 "$prof" >> "$PRODUCT"
    fi
    if [ "${COVERAGE_MIN_PER_MODULE:-0}" != "0" ] && [ "$is_generated" -eq 0 ] && [ -n "${mod_cov:-}" ]; then
      if awk -v t="$mod_cov" -v m="$COVERAGE_MIN_PER_MODULE" 'BEGIN{exit !(t+0 < m+0)}'; then
        echo "ERROR: $mod coverage ${mod_cov}% is below COVERAGE_MIN_PER_MODULE=${COVERAGE_MIN_PER_MODULE}%"
        FAILED=1
      fi
    fi
  else
    echo "--- coverage: $mod = no profile"
  fi
  if [ "${RUN_JUNIT:-0}" = "1" ] && command -v go-junit-report >/dev/null 2>&1; then
    go-junit-report < "$json" > "$REPORTS/test-report-${name}.xml" || true
  fi
done

echo "=== MERGED COVERAGE (all modules, incl. generated) ==="
TOTAL="$(go tool cover -func="$MERGED" 2>/dev/null | tail -1 | awk '{print $NF}' | tr -d '%')"
echo "total statements coverage: ${TOTAL:-?}%"

echo "=== PRODUCT COVERAGE (generated modules excluded) ==="
PRODUCT_TOTAL="$(go tool cover -func="$PRODUCT" 2>/dev/null | tail -1 | awk '{print $NF}' | tr -d '%')"
echo "product statements coverage: ${PRODUCT_TOTAL:-?}%"

# COVERAGE_MIN gates PRODUCT code (generated code excluded), matching the
# SonarQube denominator. The merged total above is informational only.
if [ -n "${COVERAGE_MIN:-}" ] && [ -n "${PRODUCT_TOTAL:-}" ]; then
  # Portable float comparison via awk.
  if awk -v t="$PRODUCT_TOTAL" -v m="$COVERAGE_MIN" 'BEGIN{exit !(t+0 < m+0)}'; then
    echo "ERROR: product coverage ${PRODUCT_TOTAL}% is below COVERAGE_MIN=${COVERAGE_MIN}%"
    FAILED=1
  fi
fi

# go-junit-report may be absent locally; CI installs it. Warn, don't fail.
if [ "${RUN_JUNIT:-0}" = "1" ] && ! command -v go-junit-report >/dev/null 2>&1; then
  echo "WARNING: RUN_JUNIT=1 but go-junit-report not on PATH; JUnit reports skipped"
fi

exit "$FAILED"

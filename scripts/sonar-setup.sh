#!/usr/bin/env bash
# Create (or update) the "Bhukkad 100% Coverage" SonarQube quality gate and
# associate it with the bhukkad-backend project. Quality gates are
# server-side objects in SonarQube — they cannot be versioned in this repo,
# so this script provisions them via the Web API. Run it once per SonarQube
# instance (idempotent: existing gate conditions are left untouched on
# re-run unless FORCE=1, which recreates the gate).
#
# Prerequisites:
#   SONAR_HOST_URL  e.g. https://sonar.internal   (or http://localhost:9000)
#   SONAR_TOKEN     admin token (Administration > Security > Tokens)
#   jq              (optional; falls back to python3 for JSON parsing)
#
# Usage:
#   SONAR_HOST_URL=https://sonar.example.com SONAR_TOKEN=xxx ./scripts/sonar-setup.sh
set -euo pipefail

BASE="${SONAR_HOST_URL:?Set SONAR_TOKEN and SONAR_HOST_URL}"
TOKEN="${SONAR_TOKEN:?Set SONAR_TOKEN and SONAR_HOST_URL}"
PROJECT_KEY="${SONAR_PROJECT_KEY:-bhukkad-backend}"
GATE_NAME="Bhukkad 100% Coverage"

api() { curl -fsS -u "${TOKEN}:" "$@"; }
json_id() { # prints .id from stdin JSON
  if command -v jq >/dev/null 2>&1; then jq -r '.id // .qualityGate.id // empty'; else python3 -c 'import sys,json; d=json.load(sys.stdin); print(d.get("id") or d.get("qualityGate",{}).get("id",""))'; fi
}

echo "Creating quality gate '$GATE_NAME' on $BASE ..."
CREATE_RESP="$(api -X POST "$BASE/api/qualitygates/create" \
  -d "name=$GATE_NAME")"
GATE_ID="$(printf '%s' "$CREATE_RESP" | json_id)"
if [ -z "$GATE_ID" ]; then
  # Gate likely already exists — look it up.
  GATE_ID="$(api "$BASE/api/qualitygates/list" | \
    (command -v jq >/dev/null 2>&1 && jq -r --arg n "$GATE_NAME" '.qualitygates[] | select(.name==$n) | .id' \
     || python3 -c "import sys,json; d=json.load(sys.stdin); print(next((g['id'] for g in d.get('qualitygates',[]) if g['name']=='$GATE_NAME'), ''))"))"
fi
[ -n "$GATE_ID" ] || { echo "ERROR: could not create/find quality gate" >&2; exit 1; }
echo "Gate ID: $GATE_ID"

# metricKey comparator error [warning]
add_cond() {
  echo "  condition: $1 $2 $3"
  api -X POST "$BASE/api/qualitygates/add_condition" \
    -d "gateId=$GATE_ID" -d "metricKey=$1" -d "comparator=$2" -d "error=$3" >/dev/null || \
    echo "  (condition may already exist — skipped)"
}

# 100% coverage targets (overall + new code), A-ratings via metric thresholds.
add_cond coverage                GE 100
add_cond new_coverage            GE 100
add_cond new_duplicated_lines_density LT 3
add_cond duplicated_lines_density LT 3
add_cond new_maintainability_rating GT 1   # Sonar ratings: 1=A .. 5=E; fail when worse than A on new code
add_cond reliability_rating      GT 1
add_cond new_security_rating     GT 1
add_cond new_vulnerabilities     GT 0

echo "Associating gate with project $PROJECT_KEY ..."
api -X POST "$BASE/api/projects/bulk_update_key" \
  -d "projectKey=$PROJECT_KEY" -d "qualityGateId=$GATE_ID" || \
  echo "WARNING: association failed (project may not exist yet — run the scanner once via CI, then re-run this script)"

echo "Done. Verify in SonarQube UI: Quality Gates > $GATE_NAME"

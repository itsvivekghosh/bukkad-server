#!/usr/bin/env bash
# Endpoint parity audit wrapper.
# Usage: scripts/parity_audit.sh [--verbose|--json|--strict]
set -euo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
exec python3 "$DIR/parity_audit.py" "$@"
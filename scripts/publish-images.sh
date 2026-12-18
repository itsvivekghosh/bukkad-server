#!/usr/bin/env bash
# Build (and optionally push) all production images defined in docker-compose.prod.yml.
#
# Usage:
#   scripts/publish-images.sh [--dry-run] [--push]
# Env:
#   REGISTRY   image registry prefix, e.g. ghcr.io/myorg/bhukkad (default: local names only)
#   TAG        image tag (default: git short SHA, or "prod" when not in a git checkout)
#
# Without --push this only builds locally and prints image IDs/digests — safe to run in CI dry-runs.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

SHA="$(git rev-parse --short HEAD 2>/dev/null || echo prod)"
TAG="${TAG:-$SHA}"
REGISTRY="${REGISTRY:-}"
DRY_RUN=0; PUSH=0
for arg in "$@"; do
  case "$arg" in
    --dry-run) DRY_RUN=1 ;;
    --push) PUSH=1 ;;
    *) echo "unknown arg: $arg" >&2; exit 2 ;;
  esac
done

prefix() { # $1 = local image name e.g. bhukkad/identity:prod
  local img="$1"
  if [ -n "$REGISTRY" ]; then
    echo "${REGISTRY}/${img%%:*}:${TAG}"
  else
    echo "${img%%:*}:${TAG}"
  fi
}

build_and_maybe_push() {
  local context="$1" dockerfile="$2" image="$3"
  local target; target="$(prefix "$image")"
  echo "== build $target (context=$context dockerfile=$dockerfile)"
  if [ "$DRY_RUN" = "1" ]; then
    echo "   [dry-run] docker build -f $dockerfile -t $target $context"
    return 0
  fi
  docker build -f "$dockerfile" -t "$target" "$context"
  docker image inspect "$target" --format '   id={{.Id}} digests={{json .RepoDigests}}'
  if [ "$PUSH" = "1" ]; then
    docker push "$target"
  fi
}

# Patroni (shared by patroni-1..3)
build_and_maybe_push "./infra/patroni" "infra/patroni/Dockerfile" "bhukkad-patroni:16"

# Application services (mirrors docker-compose.prod.yml build sections)
for svc in identity gateway auth tenant catalog commerce engagement admin notification platform-lib; do
  df="services/$svc/Dockerfile.prod"
  [ -f "$df" ] || df="services/$svc/Dockerfile"
  build_and_maybe_push "./services/$svc" "$df" "bhukkad/$svc:prod"
done

echo "done. tag=$TAG registry=${REGISTRY:-<local>} push=$PUSH dry_run=$DRY_RUN"
echo "Pin digests in deployment manifests (docker image inspect ... RepoDigests) before go-live."

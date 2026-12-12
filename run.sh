#!/bin/bash
# Bhukkad Run Script - local, dev, prod
# Usage: ./run.sh [local|dev|prod] [command] [service]

set -euo pipefail

ENV="${1:-local}"
shift || true

case "$ENV" in
  local) COMPOSE_FILE="docker-compose.local.yml" ;;
  dev)   COMPOSE_FILE="docker-compose.dev.yml" ;;
  prod)  COMPOSE_FILE="docker-compose.prod.yml" ;;
  *) echo "Usage: ./run.sh [local|dev|prod] [command] [service]"; exit 1 ;;
esac

log_info() { echo -e "\033[0;34m[INFO]\033[0m $*"; }
log_error() { echo -e "\033[0;31m[ERROR]\033[0m $*"; }

dc() { docker compose -f "$COMPOSE_FILE" "$@"; }

check_docker() {
    command -v docker >/dev/null || { echo "Docker not found"; exit 1; }
    docker compose version >/dev/null || { echo "Docker Compose v2 required"; exit 1; }
}

CMD="${1:-help}"
SERVICE="${2:-}"

check_docker

case "$CMD" in
  start)
    echo "Starting $ENV..."
    [[ -n "$SERVICE" ]] && docker compose -f "$COMPOSE_FILE" up -d "$SERVICE" || docker compose -f "$COMPOSE_FILE" up -d
    sleep 3
    docker compose -f "$COMPOSE_FILE" ps
    ;;
  stop)
    [[ -n "$SERVICE" ]] && docker compose -f "$COMPOSE_FILE" stop "$SERVICE" || docker compose -f "$COMPOSE_FILE" down
    ;;
  restart)
    [[ -n "$SERVICE" ]] && docker compose -f "$COMPOSE_FILE" restart "$SERVICE" || docker compose -f "$COMPOSE_FILE" restart
    ;;
  logs)
    docker compose -f "$COMPOSE_FILE" logs -f --tail=100 ${SERVICE:-}
    ;;
  status)
    docker compose -f "$COMPOSE_FILE" ps
    docker stats --no-stream --format "table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}" 2>/dev/null || true
    ;;
  build)
    echo "Building $ENV (no cache)..."
    [[ -n "$SERVICE" ]] && docker compose -f "$COMPOSE_FILE" build --no-cache "$SERVICE" || docker compose -f "$COMPOSE_FILE" build --no-cache
    ;;
  build-cached)
    echo "Building $ENV (with cache)..."
    [[ -n "$SERVICE" ]] && docker compose -f "$COMPOSE_FILE" build "$SERVICE" || docker compose -f "$COMPOSE_FILE" build
    ;;
  clean)
    docker compose -f "$COMPOSE_FILE" down -v --remove-orphans
    docker system prune -f --volumes
    ;;
  clean-all)
    echo "Removing ALL Docker cache and images..."
    docker compose -f "$COMPOSE_FILE" down -v --remove-orphans --rmi all
    docker builder prune -af
    docker system prune -af --volumes
    ;;
  prune)
    echo "Pruning Docker build cache..."
    docker builder prune -af
    ;;
  shell)
    [[ -z "$SERVICE" ]] && { echo "Service required"; exit 1; }
    docker compose -f "$COMPOSE_FILE" exec "$SERVICE" sh
    ;;
  ps)
    docker compose -f "$COMPOSE_FILE" ps
    ;;
  pull)
    docker compose -f "$COMPOSE_FILE" pull
    ;;
  *)
    cat <<EOF
Usage: ./run.sh [local|dev|prod] [command] [service]

Environments:
  local  - PostgreSQL + Redis + Zookeeper + Kafka + Core (~512MB)
  dev    - Full infra + all services (~1.2GB)
  prod   - Full HA + observability (~8GB)

Commands:
  start [service]     Start all services
  stop [service]      Stop services
  restart [service]   Restart services
  logs [service]      Follow logs (default 100 lines)
  status              Show status and memory
  build [service]     Build images (NO CACHE - always fresh)
  build-cached [service]  Build images (with cache)
  clean               Remove containers, networks, volumes
  clean-all           Remove EVERYTHING including all images and build cache
  prune               Prune only Docker build cache
  shell <service>     Open shell in container
  ps                  List containers
  pull                Pull latest base images

Examples:
  ./run.sh local start        # Start local (PostgreSQL + Redis + ZK + Kafka + Core ~512MB)
  ./run.sh local build        # Fresh build (no cache)
  ./run.sh local build-cached # Build with cache
  ./run.sh local clean-all    # Remove everything including cache
  ./run.sh local prune        # Prune only build cache
  ./run.sh local logs identity
  ./run.sh local status
EOF
    ;;
esac
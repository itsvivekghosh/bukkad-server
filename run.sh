#!/bin/bash
# Bhukkad Run Script - local, dev, prod
# Usage: ./run.sh [local|dev|prod] [command] [service]
#        ./run.sh --help

set -euo pipefail

# --- Helpers ---
log_info()  { echo -e "\033[0;34m[INFO]\033[0m  $*"; }
log_error() { echo -e "\033[0;31m[ERROR]\033[0m $*" >&2; }
log_warn()  { echo -e "\033[0;33m[WARN]\033[0m  $*" >&2; }

check_docker() {
    command -v docker >/dev/null 2>&1 || { log_error "Docker not found. Please install Docker."; exit 1; }
    docker compose version >/dev/null 2>&1 || { log_error "Docker Compose v2 required."; exit 1; }
}

validate_env_file() {
    local env="$1"
    local compose_file
    case "$env" in
        local) compose_file="docker-compose.local.yml" ;;
        dev)   compose_file="docker-compose.dev.yml" ;;
        prod)  compose_file="docker-compose.prod.yml" ;;
        *)     log_error "Unknown environment: $env. Use: local, dev, or prod."; return 1 ;;
    esac
    [[ -f "$compose_file" ]] || { log_error "Compose file not found: $compose_file"; return 1; }
    echo "$compose_file"
}

show_usage() {
    cat <<EOF
Usage: ./run.sh [local|dev|prod] [command] [service]
       ./run.sh --help

Environments:
  local  - PostgreSQL + Redis + Zookeeper + Kafka + Core (~512MB)
  dev    - Full infra + all services (~1.2GB)
  prod   - Full HA + observability (~8GB)

Commands:
  start [service]     Start all services (or one service)
  stop  [service]     Stop services (or one service)
  restart [service]   Restart services (or one service)
  logs  [service]     Follow logs (default 100 lines)
  status              Show service status and memory
  build [service]     Build images (NO CACHE - always fresh)
  build-cached [service]  Build images (with cache)
  clean               Remove containers, networks, volumes
  clean-all           Remove EVERYTHING including all images and build cache
  prune               Prune only Docker build cache
  shell <service>     Open shell in container
  ps                  List containers
  pull                Pull latest base images

Examples:
  ./run.sh local start        # Start local infra (~512MB)
  ./run.sh dev start          # Start all dev services (~1.2GB)
  ./run.sh dev start identity # Start only the identity service
  ./run.sh local logs identity
  ./run.sh local status
  ./run.sh dev build identity
EOF
}

# --- Main ---
ENV="${1:-}"
shift 2>/dev/null || true

# Handle --help / -h as first arg
if [[ "$ENV" == "--help" || "$ENV" == "-h" || "$ENV" == "help" ]]; then
    show_usage
    exit 0
fi

# Validate environment
COMPOSE_FILE=$(validate_env_file "$ENV") || exit 1

# Remaining args: command [service]
CMD="${1:-help}"
SERVICE="${2:-}"

check_docker

dc() {
    docker compose -f "$COMPOSE_FILE" "$@"
}

case "$CMD" in
    start)
        log_info "Starting $ENV ($COMPOSE_FILE)..."
        # Build services sequentially to avoid OOM from parallel builds
        log_info "Building services sequentially..."
        for svc in identity gateway auth tenant catalog commerce engagement admin notification; do
            dc build "$svc" 2>&1 || log_warn "Build failed for $svc, will attempt start anyway"
        done
        if [[ -n "$SERVICE" ]]; then
            dc up -d "$SERVICE"
        else
            dc up -d
        fi
        sleep 3
        dc ps
        ;;
    stop)
        if [[ -n "$SERVICE" ]]; then
            dc stop "$SERVICE"
        else
            dc down
        fi
        ;;
    restart)
        if [[ -n "$SERVICE" ]]; then
            dc restart "$SERVICE"
        else
            dc restart
        fi
        ;;
    logs)
        dc logs -f --tail=100 "${SERVICE:-}"
        ;;
    status)
        dc ps
        docker stats --no-stream --format "table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}" 2>/dev/null || true
        ;;
    build)
        log_info "Building $ENV (no cache)..."
        if [[ -n "$SERVICE" ]]; then
            dc build --no-cache "$SERVICE"
        else
            dc build --no-cache
        fi
        ;;
    build-cached)
        log_info "Building $ENV (with cache)..."
        if [[ -n "$SERVICE" ]]; then
            dc build "$SERVICE"
        else
            dc build
        fi
        ;;
    clean)
        dc down -v --remove-orphans
        docker system prune -f --volumes
        ;;
    clean-all)
        log_info "Removing ALL Docker cache and images..."
        dc down -v --remove-orphans --rmi all
        docker builder prune -af
        docker system prune -af --volumes
        ;;
    prune)
        log_info "Pruning Docker build cache..."
        docker builder prune -af
        ;;
    shell)
        [[ -z "$SERVICE" ]] && { log_error "Service required. Usage: ./run.sh $ENV shell <service>"; exit 1; }
        dc exec "$SERVICE" sh
        ;;
    ps)
        dc ps
        ;;
    pull)
        dc pull
        ;;
    help|--help|-h|"")
        show_usage
        ;;
    *)
        log_error "Unknown command: $CMD"
        show_usage
        exit 1
        ;;
esac

: '
# Show usage
./run.sh --help

# Check Docker and compose status
./run.sh local status

# Start only the local infrastructure (lightweight)
./run.sh local start

# Start everything in dev mode
./run.sh dev start

# Start a single service in dev mode
./run.sh dev start identity
./run.sh dev start catalog
./run.sh dev start kafka

# View logs for a specific service
./run.sh dev logs identity
./run.sh dev logs commerce

# Restart a single service
./run.sh dev restart catalog

# Build all images fresh (no cache)
./run.sh dev build

# Build just one service
./run.sh dev build payments

# Open a shell inside the identity container
./run.sh dev shell identity

# Pull latest base images
./run.sh dev pull

# Stop everything
./run.sh dev stop

# Full cleanup (containers, networks, volumes)
./run.sh local clean

# Nuclear option: remove everything including images and build cache
./run.sh local clean-all'
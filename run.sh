#!/bin/bash
# Bhukkad Run Script - local, dev, prod
# Usage: ./run.sh [local|dev|prod] [command] [service]
#        ./run.sh --help

set -euo pipefail

# --- Helpers ---
log_info()  { echo -e "\033[0;34m[INFO]\033[0m  $*"; }
log_error() { echo -e "\033[0;31m[ERROR]\033[0m  $*" >&2; }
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
  start [service]     Start all services (or one service) using pre-built binaries
  build-binaries      Build all service binaries on host (fast, ~1-2 min)
  stop  [service]     Stop services (or one service)
  restart [service]   Restart services (or one service)
  logs  [service]     Follow logs (default 100 lines)
  status              Show service status and memory
  ps                  List containers
  pull                Pull latest base images
  clean               Remove containers, networks, volumes
  clean-all           Remove EVERYTHING including all images and build cache
  prune               Prune only Docker build cache
  shell <service>     Open shell in container

Examples:
  ./run.sh local start        # Start local infra (~512MB)
  ./run.sh dev start          # Start all dev services (~1.2GB)
  ./run.sh dev start identity # Start only the identity service
  ./run.sh dev build-binaries # Build all binaries on host (~1-2 min)
  ./run.sh local logs identity
  ./run.sh local status
  ./run.sh dev shell identity
  ./run.sh dev pull
  ./run.sh dev stop
  ./run.sh local clean
  ./run.sh local clean-all
EOF
}

# --- Build binaries on host ---
build_binaries() {
    SERVICES=(
        "services/admin:cmd/api"
        "services/auth:cmd/server"
        "services/catalog:cmd/api"
        "services/commerce:cmd/server"
        "services/engagement:cmd/api"
        "services/identity:cmd/api"
        "services/notification:cmd/server"
        "services/tenant:cmd/server"
        "services/gateway:cmd/api"
    )

    BUILD_DIR=".build-binaries"
    mkdir -p "$BUILD_DIR"

    echo "Building binaries on host..."
    for svc in "${SERVICES[@]}"; do
        dir="${svc%:*}"
        cmd="${svc##*:}"
        name="${dir##*/}"

        echo "  Building $name..."
        cd "$dir"
        CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-w -s -extldflags '-static'" -o "../../$BUILD_DIR/$name" "./$cmd"
        cd - > /dev/null
    done

    echo "All binaries built in $BUILD_DIR/"
    ls -lh "$BUILD_DIR/"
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

dc() {
    docker compose -f "$COMPOSE_FILE" "$@"
}

case "$CMD" in
    start)
        log_info "Starting $ENV ($COMPOSE_FILE)..."

        # Ensure log directory exists
        mkdir -p /usr/local/bhukkad/logs

        # Build binaries on host first (fast, ~1-2 min), then start containers
        log_info "Building service binaries on host..."
        build_binaries

        log_info "Starting containers..."
        if [[ -n "$SERVICE" ]]; then
            dc up -d "$SERVICE"
        else
            dc up -d
        fi
        sleep 3
        dc ps
        ;;
    build-binaries)
        build_binaries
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
    ps)
        dc ps
        ;;
    pull)
        dc pull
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
    help|--help|-h|"")
        show_usage
        ;;
    *)
        log_error "Unknown command: $CMD"
        show_usage
        exit 1
        ;;
esac
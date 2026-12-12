#!/bin/bash
# ============================================================================
# Bhukkad Run Script - Multiple deployment modes
# ============================================================================
# Usage: ./run.sh [mode] [command] [service]
# Modes:
#   lite    - SQLite, embedded Redis, no Kafka (lowest memory ~300MB)
#   minimal - Full infra + core services only (~840MB)
#   full    - Full infra + all services (~1.6GB - needs >1GB RAM)
#   prod    - Production-style with HA configs
#
# Commands:
#   start [profile] [service]  - Start services
#   stop [service]             - Stop services
#   restart [service]          - Restart services
#   logs [service] [lines]     - Show logs
#   status                     - Show service status and memory
#   build [service]            - Build Docker images
#   clean                      - Clean up containers/volumes
#   shell <service>            - Open shell in service
#   validate                   - Pre-deployment checks
#
# Profiles (lite/full):
#   core      - identity, auth, tenant, gateway (required for basic API)
#   business  - catalog, commerce, engagement, admin, notification
# ============================================================================

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Defaults
MODE="${MODE:-lite}"
COMPOSE_FILES=()
PROJECT_NAME="bhukkad"

log_info() { echo -e "${BLUE}[INFO]${NC} $*"; }
log_success() { echo -e "${GREEN}[OK]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

# Parse mode from first argument if it matches known modes
parse_mode() {
    case "${1:-}" in
        lite|minimal|full|prod)
            MODE="$1"
            shift
            ;;
    esac
}

# Set compose files based on mode
set_compose_files() {
    case "$MODE" in
        lite)
            COMPOSE_FILES=("-f" "docker-compose.lite.yml")
            ;;
        minimal)
            COMPOSE_FILES=("-f" "docker-compose.minimal.yml")
            ;;
        full)
            COMPOSE_FILES=("-f" "docker-compose.full.yml")
            ;;
        prod)
            COMPOSE_FILES=("-f" "docker-compose.yml" "-f" "docker-compose.ha.yml")
            ;;
        *)
            log_error "Unknown mode: $MODE"
            exit 1
            ;;
    esac
    log_info "Using mode: $MODE (${COMPOSE_FILES[*]})"
}

# Check Docker and compose
check_docker() {
    if ! command -v docker &> /dev/null; then
        log_error "Docker not found. Please install Docker."
        exit 1
    fi
    if ! docker compose version &> /dev/null; then
        log_error "Docker Compose v2 not found. Please update Docker."
        exit 1
    fi
}

# Build images
build_images() {
    local service=${1:-}
    if [[ -n "$service" ]]; then
        log_info "Building $service..."
        docker compose "${COMPOSE_FILES[@]}" build "$service"
    else
        log_info "Building all images..."
        docker compose "${COMPOSE_FILES[@]}" build
    fi
}

# Start services
start_services() {
    local profile=${1:-core}
    local service=${2:-}
    
    log_info "Starting profile: $profile (mode: $MODE)"
    
    if [[ -n "$service" ]]; then
        docker compose "${COMPOSE_FILES[@]}" --profile "$profile" up -d "$service"
    else
        docker compose "${COMPOSE_FILES[@]}" --profile "$profile" up -d
    fi
    
    log_success "Services started. Waiting for health checks..."
    sleep 3
    show_status
}

# Stop services
stop_services() {
    local service=${1:-}
    
    if [[ -n "$service" ]]; then
        log_info "Stopping $service..."
        docker compose "${COMPOSE_FILES[@]}" stop "$service"
    else
        log_info "Stopping all services..."
        docker compose "${COMPOSE_FILES[@]}" down
    fi
    log_success "Services stopped"
}

# Show logs
show_logs() {
    local service=${1:-}
    local lines=${2:-100}
    
    if [[ -n "$service" ]]; then
        docker compose "${COMPOSE_FILES[@]}" logs -f --tail="$lines" "$service"
    else
        docker compose "${COMPOSE_FILES[@]}" logs -f --tail="$lines"
    fi
}

# Show status
show_status() {
    log_info "Service Status:"
    docker compose "${COMPOSE_FILES[@]}" ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}"
    echo
    log_info "Memory Usage:"
    docker stats --no-stream --format "table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}" 2>/dev/null || true
}

# Clean up
clean_up() {
    log_warn "Cleaning up containers, networks, and volumes..."
    docker compose "${COMPOSE_FILES[@]}" down -v --remove-orphans
    docker system prune -f --volumes
    log_success "Cleanup complete"
}

# Open shell
open_shell() {
    local service=${1:-}
    if [[ -z "$service" ]]; then
        log_error "Service name required for shell"
        exit 1
    fi
    docker compose "${COMPOSE_FILES[@]}" exec "$service" sh
}

# Validate deployment
validate_deployment() {
    if [[ -f "validate-lite.sh" ]]; then
        ./validate-lite.sh
    else
        log_warn "validate-lite.sh not found, skipping validation"
    fi
}

# Show help
show_help() {
    cat <<EOF
Bhukkad Run Script - Multi-mode Deployment
=============================================

Usage: ./run.sh [mode] [command] [options]

Modes:
  lite      SQLite + embedded Redis, no Kafka (~300MB) - DEFAULT
  minimal   Full infra + core services only (~840MB) - RECOMMENDED for 1GB
  full      Full infra + all services (~1.6GB) - needs >1GB RAM
  prod      Production HA configs

Commands:
  start [profile] [service]   Start services (default profile: core)
  stop [service]              Stop services
  restart [service]           Restart services
  logs [service] [lines]      Show logs (default 100 lines)
  status                      Show service status and memory
  build [service]             Build Docker images
  clean                       Clean up everything
  validate                    Run pre-deployment checks
  shell <service>             Open shell in service container
  help                        Show this help

Profiles (lite/minimal/full):
  core       identity, auth, tenant, gateway (required for basic API)
  business   catalog, commerce, engagement, admin, notification

Examples:
  ./run.sh lite start                    # Start core (lite mode)
  ./run.sh minimal start core            # Start core with full infra
  ./run.sh minimal start business catalog # Start catalog with infra
  ./run.sh full start business           # Start all services (needs >1GB)
  ./run.sh stop                          # Stop all services
  ./run.sh logs identity 50              # Show identity logs (50 lines)
  ./run.sh status                        # Show status and memory
  ./run.sh build identity                # Build identity image
  ./run.sh clean                         # Clean up everything
  ./run.sh shell identity                # Open shell in identity container
  ./run.sh validate                      # Pre-deployment checks

Memory Budgets:
  LITE (~300MB):     SQLite + embedded Redis, no Kafka
  MINIMAL (~840MB):  PostgreSQL + Redis + Kafka + Core services
  FULL (~1.6GB):     All infrastructure + all services
  PROD:              HA configs, production settings

Quick Start (1GB RAM):
  ./run.sh minimal start core    # Best for 1GB - full infra + core API
  ./run.sh minimal status        # Check memory usage
EOF
}

# Main
main() {
    parse_mode "$@"
    set_compose_files
    check_docker
    
    case "${1:-help}" in
        start)
            start_services "${2:-core}" "${3:-}"
            ;;
        stop)
            stop_services "${2:-}"
            ;;
        restart)
            stop_services "${2:-}"
            sleep 1
            start_services "core" "${2:-}"
            ;;
        logs)
            show_logs "${2:-}" "${3:-100}"
            ;;
        status)
            show_status
            ;;
        build)
            build_images "${2:-}"
            ;;
        clean)
            clean_up
            ;;
        validate)
            validate_deployment
            ;;
        shell)
            open_shell "${2:-}"
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            log_error "Unknown command: $1"
            show_help
            exit 1
            ;;
    esac
}

# Helper functions
check_docker() {
    if ! command -v docker &> /dev/null; then
        log_error "Docker not found. Please install Docker."
        exit 1
    fi
    if ! docker compose version &> /dev/null; then
        log_error "Docker Compose v2 not found. Please update Docker."
        exit 1
    fi
}

build_images() {
    local service=${1:-}
    if [[ -n "$service" ]]; then
        log_info "Building $service..."
        docker compose "${COMPOSE_FILES[@]}" build "$service"
    else
        log_info "Building all images..."
        docker compose "${COMPOSE_FILES[@]}" build
    fi
}

start_services() {
    local profile=${1:-core}
    local service=${2:-}
    
    log_info "Starting profile: $profile (mode: $MODE)"
    
    if [[ -n "$service" ]]; then
        docker compose "${COMPOSE_FILES[@]}" --profile "$profile" up -d "$service"
    else
        docker compose "${COMPOSE_FILES[@]}" --profile "$profile" up -d
    fi
    
    log_success "Services started. Waiting for health checks..."
    sleep 3
    show_status
}

stop_services() {
    local service=${1:-}
    
    if [[ -n "$service" ]]; then
        log_info "Stopping $service..."
        docker compose "${COMPOSE_FILES[@]}" stop "$service"
    else
        log_info "Stopping all services..."
        docker compose "${COMPOSE_FILES[@]}" down
    fi
    log_success "Services stopped"
}

show_logs() {
    local service=${1:-}
    local lines=${2:-100}
    
    if [[ -n "$service" ]]; then
        docker compose "${COMPOSE_FILES[@]}" logs -f --tail="$lines" "$service"
    else
        docker compose "${COMPOSE_FILES[@]}" logs -f --tail="$lines"
    fi
}

show_status() {
    log_info "Service Status:"
    docker compose "${COMPOSE_FILES[@]}" ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}"
    echo
    log_info "Memory Usage:"
    docker stats --no-stream --format "table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}" 2>/dev/null || true
}

clean_up() {
    log_warn "Cleaning up containers, networks, and volumes..."
    docker compose "${COMPOSE_FILES[@]}" down -v --remove-orphans
    docker system prune -f --volumes
    log_success "Cleanup complete"
}

open_shell() {
    local service=${1:-}
    if [[ -z "$service" ]]; then
        log_error "Service name required for shell"
        exit 1
    fi
    docker compose "${COMPOSE_FILES[@]}" exec "$service" sh
}

validate_deployment() {
    if [[ -f "validate-lite.sh" ]]; then
        ./validate-lite.sh
    else
        log_warn "validate-lite.sh not found, skipping validation"
    fi
}

show_help() {
    cat <<EOF
Bhukkad Run Script - Multi-mode Deployment
=============================================

Usage: ./run.sh [mode] [command] [options]

Modes:
  lite      SQLite + embedded Redis, no Kafka (~300MB) - DEFAULT
  minimal   Full infra + core services only (~840MB) - BEST for 1GB
  full      Full infra + all services (~1.6GB) - needs >1GB RAM
  prod      Production HA configs

Commands:
  start [profile] [service]   Start services (default profile: core)
  stop [service]              Stop services
  restart [service]           Restart services
  logs [service] [lines]      Show logs (default 100 lines)
  status                      Show service status and memory
  build [service]             Build Docker images
  clean                       Clean up everything
  validate                    Run pre-deployment checks
  shell <service>             Open shell in service container
  help                        Show this help

Profiles (lite/minimal/full):
  core       identity, auth, tenant, gateway (required for basic API)
  business   catalog, commerce, engagement, admin, notification

Examples:
  ./run.sh minimal start core        # RECOMMENDED: Full infra + core API (~840MB)
  ./run.sh lite start core           # Lowest memory: SQLite only (~300MB)
  ./run.sh full start business       # All services (needs >1GB RAM)
  ./run.sh stop                      # Stop all services
  ./run.sh logs identity 50          # Show identity logs (50 lines)
  ./run.sh status                    # Show status and memory
  ./run.sh build identity            # Build identity image
  ./run.sh clean                     # Clean up everything
  ./run.sh shell identity            # Open shell in identity container
  ./run.sh validate                  # Pre-deployment checks

Memory Budgets:
  LITE (~300MB):     SQLite + embedded Redis, no Kafka
  MINIMAL (~840MB):  PostgreSQL + Redis + Kafka + Core services (BEST for 1GB)
  FULL (~1.6GB):     All infrastructure + all services
  PROD:              HA configs, production settings

Quick Start (1GB RAM):
  ./run.sh minimal start core    # RECOMMENDED: Full infra + core API (~840MB)
  ./run.sh minimal status        # Check memory usage
  ./run.sh minimal logs identity # View logs
EOF
}

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

log_info() { echo -e "${BLUE}[INFO]${NC} $*"; }
log_success() { echo -e "${GREEN}[OK]${NC} $*"; }
log_warn() { echo -e "${YELLOW}[WARN]${NC} $*"; }
log_error() { echo -e "${RED}[ERROR]${NC} $*"; }

# Main entry point
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    parse_mode "$@"
    set_compose_files
    
    case "${1:-help}" in
        start)
            check_docker
            start_services "${2:-core}" "${3:-}"
            ;;
        stop)
            check_docker
            stop_services "${2:-}"
            ;;
        restart)
            check_docker
            stop_services "${2:-}"
            sleep 1
            start_services "core" "${2:-}"
            ;;
        logs)
            check_docker
            show_logs "${2:-}" "${3:-100}"
            ;;
        status)
            check_docker
            show_status
            ;;
        build)
            check_docker
            build_images "${2:-}"
            ;;
        clean)
            check_docker
            clean_up
            ;;
        validate)
            validate_deployment
            ;;
        shell)
            check_docker
            open_shell "${2:-}"
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            log_error "Unknown command: $1"
            show_help
            exit 1
            ;;
    esac
fi

# Helper functions
check_docker() {
    if ! command -v docker &> /dev/null; then
        log_error "Docker not found. Please install Docker."
        exit 1
    fi
    if ! docker compose version &> /dev/null; then
        log_error "Docker Compose v2 not found. Please update Docker."
        exit 1
    fi
}

build_images() {
    local service=${1:-}
    if [[ -n "$service" ]]; then
        log_info "Building $service..."
        docker compose "${COMPOSE_FILES[@]}" build "$service"
    else
        log_info "Building all images..."
        docker compose "${COMPOSE_FILES[@]}" build
    fi
}

start_services() {
    local profile=${1:-core}
    local service=${2:-}
    
    log_info "Starting profile: $profile (mode: $MODE)"
    
    if [[ -n "$service" ]]; then
        docker compose "${COMPOSE_FILES[@]}" --profile "$profile" up -d "$service"
    else
        docker compose "${COMPOSE_FILES[@]}" --profile "$profile" up -d
    fi
    
    log_success "Services started. Waiting for health checks..."
    sleep 3
    show_status
}

stop_services() {
    local service=${1:-}
    
    if [[ -n "$service" ]]; then
        log_info "Stopping $service..."
        docker compose "${COMPOSE_FILES[@]}" stop "$service"
    else
        log_info "Stopping all services..."
        docker compose "${COMPOSE_FILES[@]}" down
    fi
    log_success "Services stopped"
}

show_logs() {
    local service=${1:-}
    local lines=${2:-100}
    
    if [[ -n "$service" ]]; then
        docker compose "${COMPOSE_FILES[@]}" logs -f --tail="$lines" "$service"
    else
        docker compose "${COMPOSE_FILES[@]}" logs -f --tail="$lines"
    fi
}

show_status() {
    log_info "Service Status:"
    docker compose "${COMPOSE_FILES[@]}" ps --format "table {{.Name}}\t{{.Status}}\t{{.Ports}}"
    echo
    log_info "Memory Usage:"
    docker stats --no-stream --format "table {{.Name}}\t{{.MemUsage}}\t{{.CPUPerc}}" 2>/dev/null || true
}

clean_up() {
    log_warn "Cleaning up containers, networks, and volumes..."
    docker compose "${COMPOSE_FILES[@]}" down -v --remove-orphans
    docker system prune -f --volumes
    log_success "Cleanup complete"
}

open_shell() {
    local service=${1:-}
    if [[ -z "$service" ]]; then
        log_error "Service name required for shell"
        exit 1
    fi
    docker compose "${COMPOSE_FILES[@]}" exec "$service" sh
}

validate_deployment() {
    if [[ -f "validate-lite.sh" ]]; then
        ./validate-lite.sh
    else
        log_warn "validate-lite.sh not found, skipping validation"
    fi
}
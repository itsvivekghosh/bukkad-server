#!/bin/bash
# Redis Cluster Initialization Script
# Initializes a 6-node Redis Cluster (3 masters + 3 replicas) with TLS
# Usage: ./redis-cluster-init.sh [OPTIONS]
#
# Environment Variables:
#   REDIS_PASSWORD       - Redis password (required)
#   REDIS_NODES          - Comma-separated list of node addresses (default: 6 nodes)
#   CLUSTER_YES          - Auto-accept cluster creation (default: yes)
#   TLS_ENABLED          - Enable TLS (default: true)
#   CA_CERT              - Path to CA certificate
#   NODE_CERT            - Path to node certificate
#   NODE_KEY             - Path to node key

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Default configuration
DEFAULT_NODES=(
    "redis-1:6380"
    "redis-2:6381"
    "redis-3:6382"
    "redis-4:6383"
    "redis-5:6384"
    "redis-6:6385"
)

REDIS_CLI="/usr/local/bin/redis-cli"
CLUSTER_YES="${CLUSTER_YES:-yes}"
TLS_ENABLED="${TLS_ENABLED:-true}"

# Parse command line arguments
usage() {
    cat <<EOF
Usage: $0 [OPTIONS]

Options:
    -h, --help              Show this help message
    -n, --nodes NODES       Comma-separated list of node addresses (host:port)
    -p, --password PASS     Redis password (or set REDIS_PASSWORD env var)
    -c, --create            Create cluster (default action)
    -k, --check             Check cluster health
    -r, --rebalance         Rebalance cluster slots
    -f, --failover          Trigger manual failover on a replica
    -a, --add-node          Add a new node to cluster
    -d, --del-node ID       Remove node by ID
    --tls                   Enable TLS (default: true)
    --no-tls                Disable TLS
    --ca-cert PATH          CA certificate path
    --cert PATH             Node certificate path
    --key PATH              Node key path
    --wait                  Wait for cluster to be ready
    --timeout SECONDS       Timeout for operations (default: 30)

Examples:
    $0 --create --password secret123
    $0 --check --nodes "redis-1:6380,redis-2:6381,redis-3:6382"
    $0 --rebalance --threshold 2
    $0 --failover --node redis-4:6383
EOF
}

# Build redis-cli command with TLS options
build_redis_cli() {
    local host="$1"
    local port="$2"
    local cmd=("$REDIS_CLI" "-h" "$host" "-p" "$port")

    if [[ "$TLS_ENABLED" == "true" ]]; then
        cmd+=("--tls")
        if [[ -n "${CA_CERT:-}" ]]; then
            cmd+=("--cacert" "$CA_CERT")
        fi
        if [[ -n "${NODE_CERT:-}" ]]; then
            cmd+=("--cert" "$NODE_CERT")
        fi
        if [[ -n "${NODE_KEY:-}" ]]; then
            cmd+=("--key" "$NODE_KEY")
        fi
    fi

    if [[ -n "${REDIS_PASSWORD:-}" ]]; then
        cmd+=("-a" "$REDIS_PASSWORD")
    fi

    echo "${cmd[@]}"
}

# Wait for a node to be ready
wait_for_node() {
    local host="$1"
    local port="$2"
    local timeout="${3:-30}"
    local cli_cmd
    cli_cmd=$(build_redis_cli "$host" "$port")

    echo -e "${BLUE}Waiting for $host:$port to be ready...${NC}"
    local start_time
    start_time=$(date +%s)

    while true; do
        if $cli_cmd ping >/dev/null 2>&1; then
            echo -e "${GREEN}✓ $host:$port is ready${NC}"
            return 0
        fi

        local current_time
        current_time=$(date +%s)
        if (( current_time - start_time > timeout )); then
            echo -e "${RED}✗ Timeout waiting for $host:$port${NC}"
            return 1
        fi

        sleep 1
    done
}

# Wait for all nodes
wait_for_all_nodes() {
    local nodes=("$@")
    for node in "${nodes[@]}"; do
        IFS=':' read -r host port <<< "$node"
        wait_for_node "$host" "$port" "${WAIT_TIMEOUT:-30}"
    done
}

# Create Redis Cluster
create_cluster() {
    local nodes=("$@")
    local node_args=()

    echo -e "${BLUE}Creating Redis Cluster with ${#nodes[@]} nodes...${NC}"

    for node in "${nodes[@]}"; do
        node_args+=("$node")
    done

    local cli_cmd
    cli_cmd=$(build_redis_cli "${nodes[0]%%:*}" "${nodes[0]##*:}")

    if [[ "$CLUSTER_YES" == "yes" ]]; then
        $cli_cmd --cluster create "${node_args[@]}" \
            --cluster-replicas 1 \
            --cluster-yes
    else
        $cli_cmd --cluster create "${node_args[@]}" \
            --cluster-replicas 1
    fi

    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✓ Cluster created successfully${NC}"
        verify_cluster "${nodes[0]}"
    else
        echo -e "${RED}✗ Cluster creation failed${NC}"
        return 1
    fi
}

# Verify cluster health
verify_cluster() {
    local first_node="$1"
    local cli_cmd
    cli_cmd=$(build_redis_cli "${first_node%%:*}" "${first_node##*:}")

    echo -e "${BLUE}Verifying cluster...${NC}"

    # Check cluster info
    echo -e "${YELLOW}Cluster Info:${NC}"
    $cli_cmd cluster info

    # Check nodes
    echo -e "${YELLOW}Cluster Nodes:${NC}"
    $cli_cmd cluster nodes

    # Check slots coverage
    echo -e "${YELLOW}Slots Coverage:${NC}"
    $cli_cmd cluster slots

    # Test read/write
    echo -e "${BLUE}Testing read/write...${NC}"
    $cli_cmd set "cluster:test:key" "cluster-test-value" >/dev/null
    local value
    value=$($cli_cmd get "cluster:test:key")
    if [[ "$value" == "cluster-test-value" ]]; then
        echo -e "${GREEN}✓ Read/write test passed${NC}"
        $cli_cmd del "cluster:test:key" >/dev/null
    else
        echo -e "${RED}✗ Read/write test failed${NC}"
        return 1
    fi

    echo -e "${GREEN}✓ Cluster verification complete${NC}"
}

# Check cluster health
check_cluster() {
    local nodes=("$@")
    local first_node="${nodes[0]}"
    local cli_cmd
    cli_cmd=$(build_redis_cli "${first_node%%:*}" "${first_node##*:}")

    echo -e "${BLUE}Checking cluster health...${NC}"

    # Cluster info
    echo -e "${YELLOW}=== Cluster Info ===${NC}"
    $cli_cmd cluster info

    # Nodes status
    echo -e "${YELLOW}=== Nodes Status ===${NC}"
    $cli_cmd cluster nodes | awk '{print $1, $2, $3, $6, $7, $8, $9}'

    # Slots coverage
    echo -e "${YELLOW}=== Slots Coverage ===${NC}"
    local slots
    slots=$($cli_cmd cluster slots | wc -l)
    echo "Total slot ranges: $slots"

    # Check for failed nodes
    echo -e "${YELLOW}=== Failed Nodes ===${NC}"
    $cli_cmd cluster nodes | grep -E "(fail|noaddr)" || echo "No failed nodes"

    # Memory info
    echo -e "${YELLOW}=== Memory Usage ===${NC}"
    for node in "${nodes[@]}"; do
        local ncli
        ncli=$(build_redis_cli "${node%%:*}" "${node##*:}")
        local used
        used=$($ncli info memory | grep "used_memory_human:" | cut -d: -f2 | tr -d '\r')
        echo "$node: $used"
    done
}

# Rebalance cluster
rebalance_cluster() {
    local nodes=("$@")
    local threshold="${REBALANCE_THRESHOLD:-2}"
    local first_node="${nodes[0]}"
    local cli_cmd
    cli_cmd=$(build_redis_cli "${first_node%%:*}" "${first_node##*:}")

    echo -e "${BLUE}Rebalancing cluster (threshold: $threshold)...${NC}"

    $cli_cmd --cluster rebalance \
        --cluster-threshold "$threshold" \
        --cluster-use-empty-masters \
        --cluster-yes

    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✓ Rebalance complete${NC}"
        verify_cluster "$first_node"
    else
        echo -e "${RED}✗ Rebalance failed${NC}"
        return 1
    fi
}

# Trigger manual failover
failover_node() {
    local target_node="$1"
    local cli_cmd
    cli_cmd=$(build_redis_cli "${target_node%%:*}" "${target_node##*:}")

    echo -e "${BLUE}Triggering manual failover on $target_node...${NC}"

    $cli_cmd cluster failover

    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✓ Failover triggered successfully${NC}"
    else
        echo -e "${RED}✗ Failover failed${NC}"
        return 1
    fi
}

# Add node to cluster
add_node() {
    local new_node="$1"
    local existing_node="$2"
    local role="${3:-master}"
    local cli_cmd
    cli_cmd=$(build_redis_cli "${existing_node%%:*}" "${existing_node##*:}")

    echo -e "${BLUE}Adding $role node $new_node to cluster...${NC}"

    if [[ "$role" == "replica" ]]; then
        # Need master ID for replica
        local master_id="${MASTER_ID:-}"
        if [[ -z "$master_id" ]]; then
            echo -e "${RED}✗ MASTER_ID required for adding replica${NC}"
            return 1
        fi
        $cli_cmd --cluster add-node "$new_node" "$existing_node" \
            --cluster-slave \
            --cluster-master-id "$master_id"
    else
        $cli_cmd --cluster add-node "$new_node" "$existing_node"
    fi

    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✓ Node added successfully${NC}"
    else
        echo -e "${RED}✗ Add node failed${NC}"
        return 1
    fi
}

# Remove node from cluster
del_node() {
    local node_id="$1"
    local existing_node="$2"
    local cli_cmd
    cli_cmd=$(build_redis_cli "${existing_node%%:*}" "${existing_node##*:}")

    echo -e "${BLUE}Removing node $node_id from cluster...${NC}"

    $cli_cmd --cluster del-node "$existing_node" "$node_id"

    if [[ $? -eq 0 ]]; then
        echo -e "${GREEN}✓ Node removed successfully${NC}"
    else
        echo -e "${RED}✗ Remove node failed${NC}"
        return 1
    fi
}

# Generate node configurations
generate_configs() {
    local output_dir="${1:-./generated-configs}"
    mkdir -p "$output_dir"

    echo -e "${BLUE}Generating node configurations in $output_dir...${NC}"

    # Master nodes
    cat > "$output_dir/redis-1.conf" <<EOF
port 6380
tls-port 6380
cluster-config-file nodes-6380.conf
appendfilename "appendonly-6380.aof"
EOF

    cat > "$output_dir/redis-2.conf" <<EOF
port 6381
tls-port 6381
cluster-config-file nodes-6381.conf
appendfilename "appendonly-6381.aof"
EOF

    cat > "$output_dir/redis-3.conf" <<EOF
port 6382
tls-port 6382
cluster-config-file nodes-6382.conf
appendfilename "appendonly-6382.aof"
EOF

    # Replica nodes
    cat > "$output_dir/redis-4.conf" <<EOF
port 6383
tls-port 6383
cluster-config-file nodes-6383.conf
appendfilename "appendonly-6383.aof"
replicaof redis-1 6380
EOF

    cat > "$output_dir/redis-5.conf" <<EOF
port 6384
tls-port 6384
cluster-config-file nodes-6384.conf
appendfilename "appendonly-6384.aof"
replicaof redis-2 6381
EOF

    cat > "$output_dir/redis-6.conf" <<EOF
port 6385
tls-port 6385
cluster-config-file nodes-6385.conf
appendfilename "appendonly-6385.aof"
replicaof redis-3 6382
EOF

    echo -e "${GREEN}✓ Configurations generated${NC}"
}

# Main function
main() {
    local action="create"
    local nodes=()
    local target_node=""
    local node_id=""

    # Parse arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -h|--help)
                usage
                exit 0
                ;;
            -n|--nodes)
                IFS=',' read -ra nodes <<< "$2"
                shift 2
                ;;
            -p|--password)
                REDIS_PASSWORD="$2"
                shift 2
                ;;
            -c|--create)
                action="create"
                shift
                ;;
            -k|--check)
                action="check"
                shift
                ;;
            -r|--rebalance)
                action="rebalance"
                shift
                ;;
            -f|--failover)
                action="failover"
                target_node="$2"
                shift 2
                ;;
            -a|--add-node)
                action="add-node"
                target_node="$2"
                shift 2
                ;;
            -d|--del-node)
                action="del-node"
                node_id="$2"
                shift 2
                ;;
            --tls)
                TLS_ENABLED="true"
                shift
                ;;
            --no-tls)
                TLS_ENABLED="false"
                shift
                ;;
            --ca-cert)
                CA_CERT="$2"
                shift 2
                ;;
            --cert)
                NODE_CERT="$2"
                shift 2
                ;;
            --key)
                NODE_KEY="$2"
                shift 2
                ;;
            --wait)
                WAIT_FOR_READY="true"
                shift
                ;;
            --timeout)
                WAIT_TIMEOUT="$2"
                shift 2
                ;;
            --generate-configs)
                action="generate-configs"
                shift
                ;;
            *)
                echo -e "${RED}Unknown option: $1${NC}"
                usage
                exit 1
                ;;
        esac
    done

    # Use default nodes if not specified
    if [[ ${#nodes[@]} -eq 0 ]]; then
        nodes=("${DEFAULT_NODES[@]}")
    fi

    # Validate password
    if [[ -z "${REDIS_PASSWORD:-}" ]]; then
        echo -e "${RED}Error: REDIS_PASSWORD not set${NC}"
        echo "Set REDIS_PASSWORD environment variable or use -p option"
        exit 1
    fi

    # Check redis-cli availability
    if ! command -v "$REDIS_CLI" >/dev/null 2>&1; then
        echo -e "${RED}Error: redis-cli not found at $REDIS_CLI${NC}"
        exit 1
    fi

    # Wait for nodes if requested
    if [[ "${WAIT_FOR_READY:-false}" == "true" ]]; then
        wait_for_all_nodes "${nodes[@]}"
    fi

    # Execute action
    case $action in
        create)
            create_cluster "${nodes[@]}"
            ;;
        check)
            check_cluster "${nodes[@]}"
            ;;
        rebalance)
            rebalance_cluster "${nodes[@]}"
            ;;
        failover)
            if [[ -z "$target_node" ]]; then
                echo -e "${RED}Error: --failover requires target node${NC}"
                exit 1
            fi
            failover_node "$target_node"
            ;;
        add-node)
            if [[ -z "$target_node" ]]; then
                echo -e "${RED}Error: --add-node requires new node address${NC}"
                exit 1
            fi
            add_node "$target_node" "${nodes[0]}" "${NODE_ROLE:-master}"
            ;;
        del-node)
            if [[ -z "$node_id" ]]; then
                echo -e "${RED}Error: --del-node requires node ID${NC}"
                exit 1
            fi
            del_node "$node_id" "${nodes[0]}"
            ;;
        generate-configs)
            generate_configs
            ;;
        *)
            echo -e "${RED}Unknown action: $action${NC}"
            exit 1
            ;;
    esac
}

# Run main
main "$@"
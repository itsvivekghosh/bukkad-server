#!/bin/bash
# Provision Redis clusters for all 6 services

set -e

echo "Setting up Redis clusters for all 6 services..."

# Redis ports for each service
declare -A REDIS_PORTS=(
    ["identity"]=6379
    ["catalog"]=6380
    ["commerce"]=6381
    ["engagement"]=6382
    ["admin"]=6381
    ["gateway"]=6385
    ["platform-lib"]=6386
)

for service in identity catalog commerce engagement admin gateway platform-lib; do
    port=${REDIS_PORTS[$service]}
    echo "Starting Redis for $service on port ${REDIS_PORTS[$service]}..."
    
    # Check if already running
    if redis-cli -p ${REDIS_PORTS[$service]} ping > /dev/null 2>&1; then
        echo "  Redis for $service already running on port ${REDIS_PORTS[$service]}"
    else
        # Start Redis instance
        redis-server --port ${REDIS_PORTS[$service]} --daemonize yes
        sleep 1
        if redis-cli -p ${REDIS_PORTS[$service]} ping > /dev/null 2>&1; then
            echo "  Redis for $service started on port ${REDIS_PORTS[$service]}"
        else
            echo "  Failed to start Redis for $service on port ${REDIS_PORTS[$service]}"
        fi
    fi
done

echo "All Redis instances started!"

# Verify connections
echo "Verifying Redis connections..."
for service in identity catalog commerce engagement admin gateway platform-lib; do
    port=${REDIS_PORTS[$service]}
    if redis-cli -p ${REDIS_PORTS[$service]} ping > /dev/null 2>&1; then
        echo "  $service (port ${REDIS_PORTS[$service]}): OK"
    else
        echo "  $service (port ${REDIS_PORTS[$service]}): FAILED"
    fi
done
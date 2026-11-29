#!/bin/bash
# Start Redis instances for all services on different ports

set -e

echo "Starting Redis instances for all services..."

# Redis ports for each service
identity_port=6379
catalog_port=6380
commerce_port=6381
engagement_port=6382
admin_port=6381
gateway_port=6385
platform_lib_port=6386

echo "Starting Redis instances for all services..."

for service_port in \
    "identity:$identity_port" \
    "catalog:$catalog_port" \
    "commerce:$commerce_port" \
    "engagement:$engagement_port" \
    "admin:$admin_port" \
    "gateway:$gateway_port" \
    "platform-lib:$platform_lib_port"
do
    service="${service_port%:*}"
    port="${service_port#*:}"
    
    echo "Starting Redis for $service on port $port..."
    
    # Check if Redis is already running on this port
    if redis-cli -p $port ping > /dev/null 2>&1; then
        echo "Redis for $service already running on port $port"
    else
        # Start Redis in background
        redis-server --port $port --daemonize yes
        sleep 1
        if redis-cli -p $port ping > /dev/null 2>&1; then
            echo "Redis for $service started on port $port"
        else
            echo "Failed to start Redis for $service on port $port"
        fi
    fi
done

echo "All Redis instances started!"
echo ""
echo "Redis ports:"
echo "  identity: $identity_port"
echo "  catalog: $catalog_port"
echo "  commerce: $commerce_port"
echo "  engagement: $engagement_port"
echo "  admin: $admin_port"
echo "  gateway: $gateway_port"
echo "  platform-lib: $platform_lib_port"
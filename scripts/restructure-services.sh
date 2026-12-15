#!/bin/bash
# Restructure script to reorganize services into standard directory structure
# Usage: ./restructure-services.sh

set -e

SERVICES_DIR="services"
SERVICES=("identity" "catalog" "commerce" "engagement" "admin" "gateway" "notification" "tenant" "auth")

echo "=== Starting service restructuring ==="

for SERVICE in "${SERVICES[@]}"; do
    echo "Restructuring $SERVICE..."
    SERVICE_PATH="$SERVICES_DIR/$SERVICE"

    if [ ! -d "$SERVICE_PATH" ]; then
        echo "  Service directory $SERVICE_PATH not found, skipping..."
        continue
    fi

    # Create standard directory structure
    mkdir -p "$SERVICE_PATH/internal"/{config,models,repos,services,controllers,middleware,dto/request,dto/response,events,di}
    mkdir -p "$SERVICE_PATH"/{cmd/api,pkg}

    echo "  Created directory structure for $SERVICE"

    # Move existing files to appropriate directories
    # This is a placeholder - actual moving would need to be done carefully
    # based on actual file content analysis

    echo "  Done restructuring $SERVICE"
done

echo "=== Restructuring complete ==="
#!/bin/bash
# Decommission Java services after 100% traffic shift
# This script stops and removes Java service containers/processes

set -e

echo "=== Decommissioning Java Services ==="

# List of Java services to decommission
JAVA_SERVICES=("identity-java" "catalog-java" "commerce-java" "engagement-java" "admin-java" "gateway-java")

for service in "${JAVA_SERVICES[@]}"; do
    echo "Stopping $service..."

    # Stop docker container if exists
    docker stop "$service" 2>/dev/null || true
    docker rm "$service" 2>/dev/null || true

    # Stop systemd service if exists
    sudo systemctl stop "$service" 2>/dev/null || true
    sudo systemctl disable "$service" 2>/dev/null || true

    echo "$service decommissioned"
done

# Remove Java service directories (backup first)
BACKUP_DIR="/var/backups/java-services-$(date +%Y%m%d-%H%M%S)"
mkdir -p "$BACKUP_DIR"

for service in "${JAVA_SERVICES[@]}"; do
    if [ -d "/opt/$service" ]; then
        echo "Backing up /opt/$service to $BACKUP_DIR"
        cp -r "/opt/$service" "$BACKUP_DIR/"
    fi
done

echo "Java services decommissioned. Backup at $BACKUP_DIR"
echo "=== Decommission Complete ==="
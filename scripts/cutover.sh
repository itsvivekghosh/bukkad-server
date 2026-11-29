#!/bin/bash
# Strangler-fig cutover script: gradually shift traffic from Java to Go services
# Usage: ./cutover.sh <percentage> (0-100)

set -e

PERCENTAGE=${1:-0}

if [ "$PERCENTAGE" -lt 0 ] || [ "$PERCENTAGE" -gt 100 ]; then
    echo "Error: percentage must be between 0 and 100"
    exit 1
fi

echo "=== Strangler-Fig Cutover: ${PERCENTAGE}% traffic to Go services ==="

# Gateway route configuration
GATEWAY_CONFIG="/etc/gateway/config.yaml"

# Update gateway routing weights
cat > "$GATEWAY_CONFIG" << EOF
routes:
  - name: identity
    path: /api/v1/auth/*
    methods: ["ALL"]
    uri: identity
    weight: ${PERCENTAGE}
  - name: catalog
    path: /api/v1/catalog/*
    methods: ["ALL"]
    uri: catalog
    weight: ${PERCENTAGE}
  - name: commerce
    path: /api/v1/orders/*
    methods: ["ALL"]
    uri: commerce
    weight: ${PERCENTAGE}
  - name: engagement
    path: /api/v1/social/*
    methods: ["ALL"]
    uri: engagement
    weight: ${PERCENTAGE}
  - name: admin
    path: /api/v1/admin/*
    methods: ["ALL"]
    uri: admin
    weight: ${PERCENTAGE}
  # Java fallback (remaining traffic)
  - name: java-fallback
    path: /api/v1/*
    methods: ["ALL"]
    uri: java-gateway
    weight: $((100 - PERCENTAGE))
EOF

echo "Gateway config updated: ${PERCENTAGE}% Go, $((100 - PERCENTAGE))% Java"

# Reload gateway
if command -v systemctl &> /dev/null; then
    sudo systemctl reload gateway
elif command -v docker &> /dev/null; then
    docker-compose -f infrastructure/gateway/docker-compose.yml restart gateway
fi

echo "Gateway reloaded with new routing weights"

# Monitor error rates
echo "Monitoring error rates for 5 minutes..."
sleep 300

# Check error rates from Prometheus
ERROR_RATE=$(curl -s "http://localhost:9090/api/v1/query?query=sum(rate(http_requests_total{status=~\"5..\"}[5m]))" | jq -r '.data.result[0].value[1] // "0"')

echo "Current 5xx error rate: ${ERROR_RATE}"

if (( $(echo "$ERROR_RATE > 0.05" | bc -l) )); then
    echo "WARNING: Error rate above 5%. Consider rolling back."
    echo "Run: ./cutover.sh 0 to rollback"
fi

echo "=== Cutover to ${PERCENTAGE}% complete ==="
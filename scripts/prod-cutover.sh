#!/bin/bash
# Production Cutover Script
# Executes strangler-fig cutover: gradually shifts traffic from Java to Go services
# Usage: ./prod-cutover.sh [start_percent] [end_percent] [step_percent]
# Example: ./prod-cutover.sh 0 100 10

set -e

START=${1:-0}
END=${2:-100}
STEP=${3:-10}

echo "=== Production Cutover: ${START}% → ${END}% (step ${STEP}%) ==="

# Pre-cutover checks
echo "Running pre-cutover checks..."
for port in 8000 8080 8081 8082 8083 8084; do
    if ! curl -sf "http://localhost:$port/health" > /dev/null 2>&1; then
        echo "ERROR: Service on port $port is not healthy"
        exit 1
    fi
done
echo "All services healthy"

# Cutover loop
current=$START
while [ $current -le $END ]; do
    echo ""
    echo "=== Cutover step: ${current}% → Go services ==="
    
    # Update gateway routing weights
    ./scripts/update-gateway-routes.sh $current
    
    # Monitor for 5 minutes
    echo "Monitoring for 5 minutes..."
    sleep 300
    
    # Check error rate
    ERROR_RATE=$(curl -s "http://localhost:9090/api/v1/query?query=sum(rate(http_requests_total{status=~\"5..\"}[5m]))" | jq -r '.data.result[0].value[1] // "0"')
    echo "Current error rate: ${ERROR_RATE}"
    
    if (( $(echo "$ERROR_RATE > 0.05" | bc -l) )); then
        echo "ERROR: Error rate above 5%. Rolling back to 0%."
        ./scripts/prod-cutover.sh 0
        exit 1
    fi
    
    current=$((current + STEP))
done

echo ""
echo "=== Cutover complete: ${END}% traffic on Go services ==="
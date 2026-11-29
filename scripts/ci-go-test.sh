#!/bin/bash
# CI test script for Bhukkad Go microservices
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

echo "========================================="
echo "Bhukkad Go Microservices - CI Test Suite"
echo "========================================="

# Check Go installation
if ! command -v go &> /dev/null; then
    echo "ERROR: Go is not installed"
    exit 1
fi

echo "Go version: $(go version)"

# Run unit tests for all services
SERVICES=("platform-lib" "gateway" "identity" "catalog" "commerce" "engagement" "admin")

FAILED=0
for svc in "${SERVICES[@]}"; do
    echo ""
    echo "-----------------------------------------"
    echo "Testing service: ${svc}"
    echo "-----------------------------------------"
    
    cd "${ROOT_DIR}/services/${svc}"
    
    # Build
    echo "Building ${svc}..."
    if ! go build -buildvcs=false ./...; then
        echo "FAIL: Build failed for ${svc}"
        FAILED=1
        continue
    fi
    
    # Vet
    echo "Vetting ${svc}..."
    if ! go vet -buildvcs=false ./...; then
        echo "FAIL: Vet failed for ${svc}"
        FAILED=1
        continue
    fi
    
    # Test
    echo "Testing ${svc}..."
    if ! go test -buildvcs=false ./... -count=1 -timeout 60s; then
        echo "FAIL: Tests failed for ${svc}"
        FAILED=1
        continue
    fi
    
    echo "PASS: ${svc}"
done

echo ""
echo "========================================="
if [ ${FAILED} -eq 0 ]; then
    echo "ALL TESTS PASSED"
else
    echo "SOME TESTS FAILED"
fi
echo "========================================="

exit ${FAILED}

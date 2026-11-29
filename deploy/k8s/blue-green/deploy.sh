#!/bin/bash
# blue-green-deploy.sh
# Usage: ./blue-green-deploy.sh <service> <version>

set -e

SERVICE=${1}
VERSION=${2}
NAMESPACE="bhukkad"

if [ -z "$SERVICE" ] || [ -z "$VERSION" ]; then
    echo "Usage: $0 <service> <version>"
    echo "Example: $0 commerce-service v1.2.4"
    exit 1
fi

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}Starting blue-green deployment for ${SERVICE} version ${VERSION}${NC}"

# Get current active version (blue or green)
CURRENT_VERSION=$(kubectl get service ${SERVICE} -n bhukkad -o jsonpath='{.spec.selector.version}' 2>/dev/null || echo "blue")

if [ "$CURRENT_VERSION" = "blue" ]; then
    NEW_VERSION="green"
    OLD_VERSION="blue"
else
    NEW_VERSION="blue"
    OLD_VERSION="green"
fi

echo "Current version: ${OLD_VERSION}"
echo "Deploying new version: ${NEW_VERSION}"

# Update the new deployment image
kubectl set image deployment/${SERVICE}-${NEW_VERSION} ${SERVICE}=registry.bhukkad.com/bhukkad/${SERVICE}:${VERSION} -n bhukkad

# Scale up new version
echo -e "${YELLOW}Scaling up ${NEW_VERSION} version...${NC}"
kubectl scale deployment/${SERVICE}-${NEW_VERSION} --replicas=3 -n bhukkad

# Wait for rollout
echo -e "${YELLOW}Waiting for rollout to complete...${NC}"
kubectl rollout status deployment/${SERVICE}-${NEW_VERSION} -n bhukkad --timeout=300s

# Wait for pods to be ready
echo -e "${YELLOW}Waiting for pods to be ready...${NC}"
kubectl wait --for=condition=ready pod -l app=${SERVICE},version=${NEW_VERSION} -n bhukkad --timeout=300s

# Run smoke tests
echo -e "${YELLOW}Running smoke tests...${NC}"
SMOKE_TEST_POD=$(kubectl run smoke-test-${SERVICE}-$(date +%s) --rm -i --restart=Never --image=curlimages/curl:latest -- curl -f http://${SERVICE}.bhukkad.svc.cluster.local:8080/health)

if [ $? -eq 0 ]; then
    echo -e "${GREEN}Smoke tests passed!${NC}"
else
    echo -e "${RED}Smoke tests failed! Rolling back...${NC}"
    kubectl patch service ${SERVICE} -n bhukkad -p "{\"spec\":{\"selector\":{\"version\":\"${OLD_VERSION}\"}}}"
    exit 1
fi

# Switch traffic
echo -e "${YELLOW}Switching traffic to ${NEW_VERSION}...${NC}"
kubectl patch service ${SERVICE} -n bhukkad -p "{\"spec\":{\"selector\":{\"version\":\"${NEW_VERSION}\"}}}"

# Verify
sleep 5
HEALTH_CHECK=$(curl -f -s http://${SERVICE}.bhukkad.svc.cluster.local:8080/health || echo "FAILED")
if [ "$HEALTH_CHECK" != "FAILED" ]; then
    echo -e "${GREEN}Health check passed!${NC}"
else
    echo -e "${RED}Health check failed! Rolling back...${NC}"
    kubectl patch service ${SERVICE} -n bhukkad -p "{\"spec\":{\"selector\":{\"version\":\"${OLD_VERSION}\"}}}"
    exit 1
fi

# Scale down old version
echo -e "${YELLOW}Scaling down ${OLD_VERSION} version...${NC}"
kubectl scale deployment/${SERVICE}-${OLD_VERSION} --replicas=0 -n bhukkad

echo -e "${GREEN}Blue-green deployment completed successfully!${NC}"
echo "Active version: ${NEW_VERSION}"
echo "Version: ${VERSION}"
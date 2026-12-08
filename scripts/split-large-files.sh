#!/bin/bash
# File Size Compliance Script - Splits files >130 lines into domain-organized modules

set -euo pipefail

PROJECT_ROOT="/Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server"
MAX_LINES=130
OUTPUT_DIR="/tmp/split-files"

echo "=== File Size Compliance Check ==="
echo "Scanning for files > ${MAX_LINES} lines..."

# Find all Go files > 130 lines (excluding generated code, vendor, .kilo, k8s, scripts, docs)
find . -name "*.go" \
  -not -path "./gen/*" \
  -not -path "./vendor/*" \
  -not -path "./.kilo/*" \
  -not -path "./k8s/*" \
  -not -path "./scripts/*" \
  -not -path "./docs/*" \
  -not -path "./tests/*" | while read f; do
  lines=$(wc -l < "$f")
  if [ "$lines" -gt 130 ]; then
    echo "$lines $f"
  fi
done | sort -rn > /tmp/large_files.txt

echo ""
echo "=== Large Files Found ==="
cat /tmp/large_files.txt

echo ""
echo "=== Total count: $(wc -l < /tmp/large_files.txt) files ==="

# Show top 30
echo ""
echo "=== Top 30 largest files ==="
head -30 /tmp/large_files.txt

# Generate splitting plan
cat > /tmp/split_plan.md << 'EOF'
# File Splitting Plan

## Strategy
For each file >130 lines, split by domain responsibility:
- Handlers: Split by domain entity (order, payment, user, etc.)
- Services: Split by domain aggregate (order, payment, inventory, etc.)
- Repositories: Split by entity (order, payment, user, etc.)
- Create barrel files for clean imports

## Files to Split (Priority Order)

EOF

cat /tmp/large_files.txt | while read line; do
  lines=$(echo $line | awk '{print $1}')
  file=$(echo $line | awk '{print $2}')
  echo "### $file ($lines lines)" >> /tmp/split_plan.md
  echo "" >> /tmp/split_plan.md
  
  # Determine split strategy based on file path
  if [[ $file == *"handler"* ]]; then
    echo "Strategy: Split by domain entity (e.g., order_handler.go, payment_handler.go)" >> /tmp/split_plan.md
  elif [[ $file == *"service"* ]]; then
    echo "Strategy: Split by domain aggregate (e.g., order_service.go, payment_service.go)" >> /tmp/split_plan.md
  elif [[ $file == *"repository"* ]]; then
    echo "Strategy: Split by entity (e.g., order_repository.go, payment_repository.go)" >> /tmp/split_plan.md
  elif [[ $file == *"controller"* ]]; then
    echo "Strategy: Split by domain (e.g., order_controller.go, payment_controller.go)" >> /tmp/split_plan.md
  elif [[ $file == *"main.go" ]]; then
    echo "Strategy: Move route registration to router, keep main.go minimal" >> /tmp/split_plan.md
  elif [[ $file == *"proto"* ]]; then
    echo "Note: Protobuf generated file - do not modify" >> /tmp/split_plan.md
  else
    echo "Strategy: Split by functional domain" >> /tmp/split_plan.md
  fi
  echo "" >> /tmp/split_plan.md
done < /tmp/large_files.txt

cat /tmp/split_plan.md
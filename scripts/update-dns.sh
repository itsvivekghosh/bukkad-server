#!/bin/bash
# Update DNS records to point to Go services
# This script updates DNS A records for each service

set -e

echo "=== Updating DNS Records for Go Services ==="

# DNS configuration (replace with your DNS provider details)
DNS_API_URL="${DNS_API_URL:-https://api.dns-provider.com/v1}"
DNS_API_KEY="${DNS_API_KEY:-your-api-key}"
DNS_ZONE="${DNS_ZONE:-bhukkad.com}"

# Go service IPs (replace with actual production IPs)
declare -A GO_IPS=(
    ["identity"]="10.0.1.10"
    ["catalog"]="10.0.1.11"
    ["commerce"]="10.0.1.12"
    ["engagement"]="10.0.1.13"
    ["admin"]="10.0.1.14"
    ["gateway"]="10.0.1.15"
)

for service in "${!GO_IPS[@]}"; do
    ip="${GO_IPS[$service]}"
    fqdn="${service}.${DNS_ZONE}"

    echo "Updating DNS: $fqdn -> $ip"

    # Update A record via DNS API
    curl -s -X PUT "${DNS_API_URL}/zones/${DNS_ZONE}/records/${fqdn}" \
        -H "Authorization: Bearer ${DNS_API_KEY}" \
        -H "Content-Type: application/json" \
        -d "{\"type\":\"A\",\"name\":\"${service}\",\"content\":\"${ip}\",\"ttl\":300}" \
        || echo "Failed to update $fqdn (may need manual update)"

    echo "$fqdn updated to $ip"
done

echo "DNS records updated. TTL: 300s (5 min propagation)"
echo "=== DNS Update Complete ==="
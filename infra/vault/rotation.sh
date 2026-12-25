#!/bin/bash
# Rotate JWT signing keys every 30 days via Vault PKI.
# Schedule: 0 0 1 * * (first day of every month)

set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-https://vault-lb:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-$(cat /root/.vault-token 2>/dev/null || echo "")}"

if [[ -z "$VAULT_TOKEN" ]]; then
  echo "ERROR: VAULT_TOKEN not set and /root/.vault-token not found" >&2
  exit 1
fi

echo "Rotating JWT signing keys via Vault PKI..."

# Generate new RSA key pair for JWT signing
vault write -format=json pki/roles/bhukkad-jwt \
  allowed_domains="bhukkad.com" \
  allow_bare_domains=true \
  ttl="24h" \
  max_ttl="720h" \
  > /dev/null

# Export new public key for service verification
vault read -field=public_key pki/cert/bhukkad-jwt > /etc/bhukkad/jwt_public_key.pem

echo "JWT key rotation complete. Public key written to /etc/bhukkad/jwt_public_key.pem"

# Restart services to pick up new key (if running in k8s)
if command -v kubectl &> /dev/null; then
  echo "Restarting services to pick up new JWT key..."
  kubectl rollout restart deployment/gateway
  kubectl rollout restart deployment/commerce
  kubectl rollout restart deployment/identity
  kubectl rollout restart deployment/auth
  echo "Rollout restarts initiated."
fi

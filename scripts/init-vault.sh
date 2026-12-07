#!/bin/bash
# Vault Initialization and Configuration Script for Bhukkad Platform

set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-http://vault:8200}"
VAULT_TOKEN="${VAULT_TOKEN:-}"

# Wait for Vault to be ready
echo "Waiting for Vault at $VAULT_ADDR..."
until curl -sf "$VAULT_ADDR/v1/sys/health" > /dev/null; do
  echo "Waiting for Vault..."
  sleep 2
done

# Initialize Vault if not already initialized
if [ -z "$VAULT_TOKEN" ]; then
  echo "Initializing Vault..."
  INIT_OUTPUT=$(vault operator init -key-shares=5 -key-threshold=3 -format=json)
  VAULT_TOKEN=$(echo "$INIT_OUTPUT" | jq -r '.root_token')
  UNSEAL_KEYS=$(echo "$INIT_OUTPUT" | jq -r '.unseal_keys_b64[]')
  
  echo "Vault initialized. Root token: $VAULT_TOKEN"
  echo "Unseal keys:"
  echo "$UNSEAL_KEYS" | while read key; do
    echo "  $key"
  done
  
  # Save unseal keys to file (secure in production!)
  echo "$UNSEAL_KEYS" > /vault/unseal_keys.txt
  echo "$VAULT_TOKEN" > /vault/root_token.txt
  
  # Unseal Vault
  for key in $UNSEAL_KEYS; do
    vault operator unseal "$key"
  done
else
  # Unseal with existing keys if Vault is sealed
  SEALED=$(curl -s "$VAULT_ADDR/v1/sys/seal-status" | jq -r '.sealed')
  if [ "$SEALED" = "true" ]; then
    echo "Vault is sealed, unsealing..."
    while read -r key; do
      vault operator unseal "$key"
    done < /vault/unseal_keys.txt
  fi
fi

export VAULT_TOKEN

# Enable KV v2 secrets engine
vault secrets enable -path=secret kv-v2

# Enable database secrets engine
vault secrets enable -path=database database

# Configure database connection for Postgres
vault write database/config/bhukkad-postgres \
  plugin_name=postgresql-database-plugin \
  connection_url="postgresql://{{username}}:{{password}}@postgres:5432/bhukkad?sslmode=require" \
  allowed_roles="bhukkad-role" \
  username="vault" \
  password="vault-password"

# Create role for applications
vault write database/roles/bhukkad-role \
  db_name=bhukkad-postgres \
  creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\";" \
  default_ttl="1h" \
  max_ttl="24h"

# Create policies for services
cat > /tmp/admin-policy.hcl << 'EOF'
path "secret/data/admin/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
path "auth/token/lookup-self" {
  capabilities = ["read"]
}
path "auth/token/renew-self" {
  capabilities = ["update"]
}
EOF

cat > /tmp/auth-policy.hcl << 'EOF'
path "secret/data/auth/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
path "auth/token/lookup-self" {
  capabilities = ["read"]
}
path "auth/token/renew-self" {
  capabilities = ["update"]
}
EOF

cat > /tmp/catalog-policy.hcl << 'EOF'
path "secret/data/catalog/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
EOF

cat > /tmp/commerce-policy.hcl << 'EOF'
path "secret/data/commerce/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
path "secret/data/payments/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
EOF

cat > /tmp/engagement-policy.hcl << 'EOF'
path "secret/data/engagement/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
EOF

cat > /tmp/notification-policy.hcl << 'EOF'
path "secret/data/notification/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
EOF

cat > /tmp/identity-policy.hcl << 'EOF'
path "secret/data/identity/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
EOF

cat > /tmp/tenant-policy.hcl << 'EOF'
path "secret/data/tenant/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
EOF

cat > /tmp/notification-policy.hcl << 'EOF'
path "secret/data/notification/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
path "database/creds/bhukkad-role" {
  capabilities = ["read"]
}
EOF

vault policy write admin-policy /tmp/admin-policy.hcl
vault policy write auth-policy /tmp/auth-policy.hcl
vault policy write catalog-policy /tmp/catalog-policy.hcl
vault policy write commerce-policy /tmp/commerce-policy.hcl
vault policy write engagement-policy /tmp/engagement-policy.hcl
vault policy write identity-policy /tmp/identity-policy.hcl
vault policy write tenant-policy /tmp/tenant-policy.hcl
vault policy write notification-policy /tmp/notification-policy.hcl

# Create AppRole auth methods for each service
vault auth enable approle

vault write auth/approle/role/admin \
  token_policies="admin-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/auth \
  token_policies="auth-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/catalog \
  token_policies="catalog-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/commerce \
  token_policies="commerce-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/engagement \
  token_policies="engagement-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/identity \
  token_policies="identity-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/tenant \
  token_policies="tenant-policy" \
  token_ttl=1h \
  token_max_ttl=4h

vault write auth/approle/role/notification \
  token_policies="notification-policy" \
  token_ttl=1h \
  token_max_ttl=4h

# Store initial secrets
vault kv put secret/admin/jwt \
  secret="$(openssl rand -base64 64)" \
  issuer="bhukkad-admin" \
  audience="bhukkad-api"

vault kv put secret/auth/jwt \
  secret="$(openssl rand -base64 64)" \
  issuer="bhukkad-auth" \
  audience="bhukkad-api"

vault kv put secret/auth/redis \
  host="redis" \
  port="6379" \
  password="" \
  db="0"

vault kv put secret/catalog/database \
  host="postgres" \
  port="5432" \
  username="catalog" \
  password="catalog-pass" \
  database="bhukkad" \
  sslmode="require"

vault kv put secret/commerce/database \
  host="postgres" \
  port="5432" \
  username="commerce" \
  password="commerce-pass" \
  database="bhukkad" \
  sslmode="require"

vault kv put secret/payments/stripe \
  secret_key="sk_test_..." \
  publishable_key="pk_test_..." \
  webhook_secret="whsec_..."

vault kv put secret/engagement/redis \
  host="redis" \
  port="6379" \
  password="" \
  db="0"

vault kv put secret/notification/sendgrid \
  api_key="SG...." \
  from_email="notifications@bhukkad.com" \
  from_name="Bhukkad"

vault kv put secret/notification/twilio \
  account_sid="AC..." \
  auth_token="..." \
  from_number="+15551234567"

vault kv put secret/notification/fcm \
  server_key="..." \
  sender_id="..."

# Enable audit logging
vault audit enable file file_path=/var/log/vault/audit.log

echo "Vault configuration complete!"
echo "Root token: $VAULT_TOKEN"
echo "Services can now authenticate using AppRole with role_id and secret_id"
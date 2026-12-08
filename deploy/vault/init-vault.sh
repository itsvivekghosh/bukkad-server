#!/usr/bin/env bash
set -euo pipefail

VAULT_ADDR="${VAULT_ADDR:-https://vault:8200}"
VAULT_CACERT="${VAULT_CACERT:-/vault/tls/ca.crt}"
VAULT_CLIENT_CERT="${VAULT_CLIENT_CERT:-/vault/tls/vault.crt}"
VAULT_CLIENT_KEY="${VAULT_CLIENT_KEY:-/vault/tls/vault.key}"

export VAULT_ADDR VAULT_CACERT VAULT_CLIENT_CERT VAULT_CLIENT_KEY

log() {
  echo "[$(date '+%Y-%m-%d %H:%M:%S')] $*"
}

wait_for_vault() {
  log "Waiting for Vault to be ready..."
  local retries=30
  local delay=2
  for i in $(seq 1 $retries); do
    if vault status >/dev/null 2>&1; then
      log "Vault is ready"
      return 0
    fi
    log "Vault not ready, attempt $i/$retries"
    sleep $delay
  done
  log "ERROR: Vault did not become ready in time"
  exit 1
}

init_vault() {
  log "Checking if Vault is already initialized..."
  if vault status -format=json | jq -e '.initialized' >/dev/null 2>&1; then
    log "Vault is already initialized"
    return 0
  fi

  log "Initializing Vault..."
  local init_output
  init_output=$(vault operator init -key-shares=5 -key-threshold=3 -format=json)
  
  echo "$init_output" | jq -r '.unseal_keys_b64[]' > /vault/keys/unseal-keys.txt
  echo "$init_output" | jq -r '.root_token' > /vault/keys/root-token.txt
  
  chmod 600 /vault/keys/unseal-keys.txt /vault/keys/root-token.txt
  
  log "Vault initialized. Root token and unseal keys saved to /vault/keys/"
}

unseal_vault() {
  log "Unsealing Vault..."
  local unseal_keys
  mapfile -t unseal_keys < /vault/keys/unseal-keys.txt
  
  for key in "${unseal_keys[@]:0:3}"; do
    vault operator unseal "$key" >/dev/null
  done
  
  log "Vault unsealed"
}

login_root() {
  local root_token
  root_token=$(cat /vault/keys/root-token.txt)
  vault login "$root_token" >/dev/null
  log "Logged in as root"
}

enable_audit() {
  log "Enabling audit device..."
  vault audit enable file file_path=/vault/logs/vault-audit.log format=json mode=0640 2>/dev/null || true
  log "Audit device enabled"
}

enable_kv_v2() {
  log "Enabling KV v2 secrets engine at 'secret/'..."
  vault secrets enable -path=secret -version=2 kv 2>/dev/null || true
  log "KV v2 enabled"
}

enable_transit() {
  log "Enabling Transit secrets engine..."
  vault secrets enable -path=transit transit 2>/dev/null || true
  
  log "Creating encryption keys..."
  vault write -f transit/keys/auth-service 2>/dev/null || true
  vault write -f transit/keys/catalog-service 2>/dev/null || true
  vault write -f transit/keys/commerce-service 2>/dev/null || true
  vault write -f transit/keys/admin-service 2>/dev/null || true
  vault write -f transit/keys/engagement-service 2>/dev/null || true
  vault write -f transit/keys/tenant-service 2>/dev/null || true
  vault write -f transit/keys/notification-service 2>/dev/null || true
  vault write -f transit/keys/gateway-service 2>/dev/null || true
  vault write -f transit/keys/shared 2>/dev/null || true
  
  log "Transit engine and keys created"
}

enable_database() {
  log "Enabling Database secrets engine..."
  vault secrets enable -path=database database 2>/dev/null || true
  
  log "Configuring PostgreSQL connection..."
  vault write database/config/postgresql \
    plugin_name=postgresql-database-plugin \
    allowed_roles="auth,catalog,commerce,admin,engagement,tenant,notification,gateway" \
    connection_url="postgresql://{{username}}:{{password}}@postgresql:5432/bhukkad?sslmode=disable" \
    username="vault_admin" \
    password="${VAULT_DB_ADMIN_PASSWORD:-vault_admin_password}" \
    verify_connection=true
  
  log "Creating database roles..."
  vault write database/roles/auth \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/catalog \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/commerce \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/admin \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/engagement \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/tenant \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/notification \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  vault write database/roles/gateway \
    db_name=postgresql \
    creation_statements="CREATE ROLE \"{{name}}\" WITH LOGIN PASSWORD '{{password}}' VALID UNTIL '{{expiration}}'; GRANT SELECT ON ALL TABLES IN SCHEMA public TO \"{{name}}\"; GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO \"{{name}}\";" \
    default_ttl="1h" \
    max_ttl="24h"
  
  log "Database engine configured"
}

enable_pki() {
  log "Enabling PKI secrets engine..."
  vault secrets enable -path=pki pki 2>/dev/null || true
  
  log "Configuring PKI root CA..."
  vault write pki/config/urls \
    issuing_certificates="${VAULT_ADDR}/v1/pki/ca" \
    crl_distribution_points="${VAULT_ADDR}/v1/pki/crl"
  
  vault write pki/root/generate/internal \
    common_name="bhukkad.internal" \
    ttl=87600h \
    key_type=ec \
    key_bits=256 \
    ou="Bhukkad Platform"
  
  vault write pki/roles/services \
    allowed_domains="bhukkad.internal,svc.cluster.local" \
    allow_subdomains=true \
    max_ttl="720h" \
    default_ttl="24h" \
    key_type=ec \
    key_bits=256 \
    ou="Bhukkad Platform" \
    generate_lease=true
  
  log "PKI engine configured"
}

enable_approle() {
  log "Enabling AppRole auth method..."
  vault auth enable -path=approle approle 2>/dev/null || true
  
  log "Creating AppRole roles for services..."
  
  vault write auth/approle/role/auth-service \
    token_policies="auth-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/catalog-service \
    token_policies="catalog-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/commerce-service \
    token_policies="commerce-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/admin-service \
    token_policies="admin-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/engagement-service \
    token_policies="engagement-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/tenant-service \
    token_policies="tenant-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/notification-service \
    token_policies="notification-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/gateway-service \
    token_policies="gateway-service" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  vault write auth/approle/role/vault-agent \
    token_policies="vault-agent" \
    token_ttl="1h" \
    token_max_ttl="4h" \
    secret_id_ttl="24h" \
    secret_id_num_uses=0 \
    bind_secret_id=true
  
  log "AppRole roles created"
}

enable_kubernetes_auth() {
  log "Enabling Kubernetes auth method..."
  vault auth enable -path=kubernetes kubernetes 2>/dev/null || true
  
  log "Configuring Kubernetes auth..."
  vault write auth/kubernetes/config \
    kubernetes_host="https://kubernetes.default.svc:443" \
    kubernetes_ca_cert=@/var/run/secrets/kubernetes.io/serviceaccount/ca.crt \
    issuer="https://kubernetes.default.svc.cluster.local"
  
  log "Creating Kubernetes auth roles..."
  vault write auth/kubernetes/role/auth-service \
    bound_service_account_names=auth \
    bound_service_account_namespaces=bhukkad \
    policies=auth-service \
    ttl=1h
  
  vault write auth/kubernetes/role/catalog-service \
    bound_service_account_names=catalog \
    bound_service_account_namespaces=bhukkad \
    policies=catalog-service \
    ttl=1h
  
  vault write auth/kubernetes/role/commerce-service \
    bound_service_account_names=commerce \
    bound_service_account_namespaces=bhukkad \
    policies=commerce-service \
    ttl=1h
  
  vault write auth/kubernetes/role/admin-service \
    bound_service_account_names=admin \
    bound_service_account_namespaces=bhukkad \
    policies=admin-service \
    ttl=1h
  
  vault write auth/kubernetes/role/engagement-service \
    bound_service_account_names=engagement \
    bound_service_account_namespaces=bhukkad \
    policies=engagement-service \
    ttl=1h
  
  vault write auth/kubernetes/role/tenant-service \
    bound_service_account_names=tenant \
    bound_service_account_namespaces=bhukkad \
    policies=tenant-service \
    ttl=1h
  
  vault write auth/kubernetes/role/notification-service \
    bound_service_account_names=notification \
    bound_service_account_namespaces=bhukkad \
    policies=notification-service \
    ttl=1h
  
  vault write auth/kubernetes/role/gateway-service \
    bound_service_account_names=gateway \
    bound_service_account_namespaces=bhukkad \
    policies=gateway-service \
    ttl=1h
  
  log "Kubernetes auth roles created"
}

write_policies() {
  log "Writing policies from policies.hcl..."
  
  local policy_file="/vault/config/policies.hcl"
  if [[ ! -f "$policy_file" ]]; then
    log "ERROR: policies.hcl not found at $policy_file"
    exit 1
  fi
  
  while IFS= read -r line; do
    if [[ "$line" =~ ^path[[:space:]]+\"([^\"]+)\" ]]; then
      continue
    fi
  done < "$policy_file"
  
  vault policy write auth-service - <<'EOF'
path "secret/data/auth/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/auth/*" {
  capabilities = ["read", "list"]
}
path "database/creds/auth" {
  capabilities = ["read"]
}
path "auth/totp/*" {
  capabilities = ["read", "write", "update", "delete", "list"]
}
path "transit/encrypt/*" {
  capabilities = ["read", "write", "update"]
}
path "transit/decrypt/*" {
  capabilities = ["read"]
}
path "transit/verify/*" {
  capabilities = ["read", "write", "update"]
}
path "transit/sign/*" {
  capabilities = ["read", "write", "update"]
}
EOF

  vault policy write catalog-service - <<'EOF'
path "secret/data/catalog/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/catalog/*" {
  capabilities = ["read", "list"]
}
path "database/creds/catalog" {
  capabilities = ["read"]
}
EOF

  vault policy write commerce-service - <<'EOF'
path "secret/data/commerce/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/commerce/*" {
  capabilities = ["read", "list"]
}
path "database/creds/commerce" {
  capabilities = ["read"]
}
path "transit/encrypt/*" {
  capabilities = ["read", "write", "update"]
}
path "transit/decrypt/*" {
  capabilities = ["read", "write", "update"]
}
path "transit/rewrap/*" {
  capabilities = ["read", "write", "update"]
}
EOF

  vault policy write admin-service - <<'EOF'
path "secret/data/admin/*" {
  capabilities = ["read", "list", "write", "update", "delete"]
}
path "secret/metadata/admin/*" {
  capabilities = ["read", "list"]
}
path "secret/data/*" {
  capabilities = ["list"]
}
path "secret/metadata/*" {
  capabilities = ["list"]
}
path "database/creds/admin" {
  capabilities = ["read"]
}
path "auth/token/lookup-self" {
  capabilities = ["read"]
}
path "auth/token/renew-self" {
  capabilities = ["update"]
}
path "auth/token/revoke-self" {
  capabilities = ["update"]
}
EOF

  vault policy write engagement-service - <<'EOF'
path "secret/data/engagement/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/engagement/*" {
  capabilities = ["read", "list"]
}
path "database/creds/engagement" {
  capabilities = ["read"]
}
EOF

  vault policy write tenant-service - <<'EOF'
path "secret/data/tenant/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/tenant/*" {
  capabilities = ["read", "list"]
}
path "database/creds/tenant" {
  capabilities = ["read"]
}
EOF

  vault policy write notification-service - <<'EOF'
path "secret/data/notification/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/notification/*" {
  capabilities = ["read", "list"]
}
path "database/creds/notification" {
  capabilities = ["read"]
}
EOF

  vault policy write gateway-service - <<'EOF'
path "secret/data/gateway/*" {
  capabilities = ["read", "list"]
}
path "secret/metadata/gateway/*" {
  capabilities = ["read", "list"]
}
path "secret/data/*" {
  capabilities = ["list"]
}
path "secret/metadata/*" {
  capabilities = ["list"]
}
path "transit/verify/*" {
  capabilities = ["read", "write", "update"]
}
path "pki/issue/*" {
  capabilities = ["read", "write", "update"]
}
path "pki/cert/*" {
  capabilities = ["read", "list"]
}
EOF

  vault policy write vault-agent - <<'EOF'
path "auth/token/renew-self" {
  capabilities = ["update"]
}
path "auth/token/lookup-self" {
  capabilities = ["read"]
}
path "auth/token/revoke-self" {
  capabilities = ["update"]
}
EOF

  log "All policies written"
}

create_initial_secrets() {
  log "Creating initial secrets..."
  
  vault kv put secret/auth/config \
    jwt_secret="$(openssl rand -base64 32)" \
    jwt_expiry="15m" \
    refresh_expiry="7d" \
    bcrypt_cost=12
  
  vault kv put secret/auth/totp \
    issuer="Bhukkad" \
    digits=6 \
    period=30
  
  vault kv put secret/shared/postgresql \
    host="postgresql" \
    port=5432 \
    database="bhukkad" \
    sslmode="disable"
  
  vault kv put secret/shared/redis \
    host="redis-cluster" \
    port=6379 \
    db=0
  
  vault kv put secret/shared/kafka \
    brokers="kafka:9092" \
    topic_prefix="bhukkad"
  
  vault kv put secret/shared/minio \
    endpoint="minio:9000" \
    access_key="minioadmin" \
    secret_key="minioadmin" \
    bucket="bhukkad" \
    use_ssl=false
  
  vault kv put secret/shared/elasticsearch \
    hosts="http://elasticsearch:9200" \
    username="elastic" \
    password="changeme"
  
  vault kv put secret/catalog/config \
    search_index="catalog" \
    cache_ttl="5m"
  
  vault kv put secret/commerce/config \
    payment_gateway="stripe" \
    webhook_secret="$(openssl rand -base64 32)"
  
  vault kv put secret/admin/config \
    audit_retention_days=90 \
    rate_limit_requests=1000 \
    rate_limit_window="1m"
  
  vault kv put secret/engagement/config \
    events_topic="engagement.events" \
    batch_size=100 \
    flush_interval="5s"
  
  vault kv put secret/tenant/config \
    default_quota_gb=10 \
    max_custom_domains=5
  
  vault kv put secret/notification/config \
    email_provider="sendgrid" \
    sms_provider="twilio" \
    push_provider="firebase" \
    template_cache_ttl="1h"
  
  vault kv put secret/gateway/config \
    rate_limit_requests=1000 \
    rate_limit_window="1m" \
    cors_origins="https://app.bhukkad.com,https://admin.bhukkad.com" \
    tls_cert_path="/etc/ssl/certs/gateway.crt" \
    tls_key_path="/etc/ssl/private/gateway.key"
  
  log "Initial secrets created"
}

generate_approle_credentials() {
  log "Generating AppRole credentials..."
  
  mkdir -p /vault/approle-credentials
  
  for service in auth-service catalog-service commerce-service admin-service engagement-service tenant-service notification-service gateway-service vault-agent; do
    role_id=$(vault read -field=role_id auth/approle/role/$service/role-id)
    secret_id=$(vault write -f -field=secret_id auth/approle/role/$service/secret-id)
    
    cat > "/vault/approle-credentials/$service.json" <<EOF
{
  "role_id": "$role_id",
  "secret_id": "$secret_id"
}
EOF
    chmod 600 "/vault/approle-credentials/$service.json"
  done
  
  log "AppRole credentials saved to /vault/approle-credentials/"
}

main() {
  log "Starting Vault initialization..."
  
  wait_for_vault
  init_vault
  unseal_vault
  login_root
  enable_audit
  enable_kv_v2
  enable_transit
  enable_database
  enable_pki
  enable_approle
  enable_kubernetes_auth
  write_policies
  create_initial_secrets
  generate_approle_credentials
  
  log "Vault initialization complete!"
  log "Root token: $(cat /vault/keys/root-token.txt)"
  log "Unseal keys saved to: /vault/keys/unseal-keys.txt"
  log "AppRole credentials saved to: /vault/approle-credentials/"
}

main "$@"
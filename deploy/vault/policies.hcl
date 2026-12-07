# Vault policies for all services
# Apply with: vault policy write <policy-name> deploy/vault/policies.hcl

# =============================================================================
# auth-service policy
# =============================================================================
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

# =============================================================================
# catalog-service policy
# =============================================================================
path "secret/data/catalog/*" {
  capabilities = ["read", "list"]
}

path "secret/metadata/catalog/*" {
  capabilities = ["read", "list"]
}

path "database/creds/catalog" {
  capabilities = ["read"]
}

# =============================================================================
# commerce-service policy
# =============================================================================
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

# =============================================================================
# admin-service policy
# =============================================================================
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

# =============================================================================
# engagement-service policy
# =============================================================================
path "secret/data/engagement/*" {
  capabilities = ["read", "list"]
}

path "secret/metadata/engagement/*" {
  capabilities = ["read", "list"]
}

path "database/creds/engagement" {
  capabilities = ["read"]
}

# =============================================================================
# tenant-service policy
# =============================================================================
path "secret/data/tenant/*" {
  capabilities = ["read", "list"]
}

path "secret/metadata/tenant/*" {
  capabilities = ["read", "list"]
}

path "database/creds/tenant" {
  capabilities = ["read"]
}

# =============================================================================
# notification-service policy
# =============================================================================
path "secret/data/notification/*" {
  capabilities = ["read", "list"]
}

path "secret/metadata/notification/*" {
  capabilities = ["read", "list"]
}

path "database/creds/notification" {
  capabilities = ["read"]
}

# =============================================================================
# gateway-service policy
# =============================================================================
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

# =============================================================================
# Shared/common policies
# =============================================================================
path "secret/data/shared/*" {
  capabilities = ["read", "list"]
}

path "secret/metadata/shared/*" {
  capabilities = ["read", "list"]
}

# =============================================================================
# Vault Agent policy (for sidecar)
# =============================================================================
path "auth/token/renew-self" {
  capabilities = ["update"]
}

path "auth/token/lookup-self" {
  capabilities = ["read"]
}

path "auth/token/revoke-self" {
  capabilities = ["update"]
}
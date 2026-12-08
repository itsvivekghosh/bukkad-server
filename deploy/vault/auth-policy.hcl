# Vault policy for the auth service.
#
# Grants the auth service read-only access to its own secrets and to shared
# secrets under the KV-v2 `secret` mount. Apply with:
#
#   vault policy write auth-policy deploy/vault/auth-policy.hcl
#
# The auth service authenticates with AppRole (role_id/secret_id) and is
# mapped to this policy via its Vault role (see deploy/vault/README.md).

path "secret/data/auth/*" {
  capabilities = ["read"]
}

path "secret/metadata/auth/*" {
  capabilities = ["read"]
}

path "secret/data/shared/*" {
  capabilities = ["read"]
}

path "secret/metadata/shared/*" {
  capabilities = ["read"]
}
# HashiCorp Vault — HA Raft cluster (3 nodes) for prod-scale secret management.
# Storage: raft with auto-rejoin via retry_join.
# Listener: TLS enabled with certs mounted at /vault/tls.
# Auto-unseal: not configured here; seal via AWS KMS/GCP KMS in production.

storage "raft" {
  path    = "/vault/data"
  node_id = "vault-1"
  retry_join {
    leader_api_addr = "https://vault-1:8201"
    leader_ca_cert_file = "/vault/tls/ca.crt"
    leader_client_cert_file = "/vault/tls/vault.crt"
    leader_client_key_file = "/vault/tls/vault.key"
  }
}

listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_cert_file = "/vault/tls/vault.crt"
  tls_key_file  = "/vault/tls/vault.key"
  tls_client_ca_file = "/vault/tls/ca.crt"
}

api_addr     = "https://vault-1:8200"
cluster_addr = "https://vault-1:8201"
ui = true
disable_mlock = true

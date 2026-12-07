storage "raft" {
  path    = "/vault/data"
  node_id = "vault-1"
}

listener "tcp" {
  address       = "0.0.0.0:8200"
  cluster_address = "0.0.0.0:8201"
  tls_cert_file = "/vault/tls/vault.crt"
  tls_key_file  = "/vault/tls/vault.key"
  tls_min_version = "tls12"
  tls_cipher_suites = [
    "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
    "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
  ]
}

api_addr = "https://vault:8200"
cluster_addr = "https://vault:8201"

ui = true

disable_mlock = true

seal "shamir" {
  shares    = 5
  threshold = 3
}

telemetry {
  prometheus_retention_time = "30s"
  disable_hostname = true
}

audit "file" {
  path = "/vault/logs/vault-audit.log"
  mode = "0640"
  format = "json"
}

plugin_directory = "/vault/plugins"
# HashiCorp Vault — single-node Raft storage for the prod compose topology.
# Production: expand to 3-5 Raft peers + auto-unseal (KMS/HSM) + TLS listener.
# Internal network only: listener is plain HTTP on the private compose network;
# do not publish 8200 outside the cluster network in production.

storage "raft" {
  path = "/vault/data"
}

listener "tcp" {
  address     = "0.0.0.0:8200"
  tls_disable = 1
}

api_addr     = "http://vault:8200"
cluster_addr = "http://vault:8201"
disable_mlock = true

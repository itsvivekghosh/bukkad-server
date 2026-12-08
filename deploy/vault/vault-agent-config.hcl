# Vault Agent sidecar configuration template
# This is a template - each service should copy and customize as needed
# Usage: vault agent -config=vault-agent-config.hcl

pid_file = "/tmp/vault-agent.pid"

auto_auth {
  method "approle" {
    mount_path = "auth/approle"
    config = {
      role_id_file_path = "/vault/secrets/role_id"
      secret_id_file_path = "/vault/secrets/secret_id"
      remove_secret_id_file_after_reading = false
    }
  }

  sink "file" {
    config = {
      path = "/vault/token/vault-token"
      mode = 0440
    }
  }
}

cache {
  use_auto_auth_token = true
}

listener "tcp" {
  address = "127.0.0.1:8200"
  tls_disable = true
}

vault {
  address = "https://vault:8200"
  tls_skip_verify = false
  tls_ca_cert = "/vault/tls/ca.crt"
  tls_client_cert = "/vault/tls/vault-agent.crt"
  tls_client_key = "/vault/tls/vault-agent.key"
  retry {
    num_tries = 5
  }
}

template {
  source = "/vault/templates/auth-config.tpl"
  destination = "/vault/secrets/auth-config.yaml"
  command = "pkill -SIGHUP auth-service || true"
}

template {
  source = "/vault/templates/database-config.tpl"
  destination = "/vault/secrets/database-config.yaml"
  command = "pkill -SIGHUP auth-service || true"
}

template {
  source = "/vault/templates/shared-config.tpl"
  destination = "/vault/secrets/shared-config.yaml"
  command = "pkill -SIGHUP auth-service || true"
}
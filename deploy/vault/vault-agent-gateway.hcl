# Vault Agent configuration for gateway-service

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
  retry {
    num_tries = 5
  }
}

template {
  source = "/vault/templates/gateway-config.tpl"
  destination = "/vault/secrets/gateway-config.yaml"
  command = "pkill -SIGHUP gateway-service || true"
}

template {
  source = "/vault/templates/database-config-gateway.tpl"
  destination = "/vault/secrets/database-config.yaml"
  command = "pkill -SIGHUP gateway-service || true"
}

template {
  source = "/vault/templates/shared-config.tpl"
  destination = "/vault/secrets/shared-config.yaml"
  command = "pkill -SIGHUP gateway-service || true"
}

template {
  source = "/vault/templates/pki-config.tpl"
  destination = "/vault/secrets/pki-config.yaml"
  command = "pkill -SIGHUP gateway-service || true"
}

template {
  source = "/vault/templates/transit-config-gateway.tpl"
  destination = "/vault/secrets/transit-config.yaml"
  command = "pkill -SIGHUP gateway-service || true"
}
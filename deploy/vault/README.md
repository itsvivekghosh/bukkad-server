# Vault Secret Management for Bhukkad Platform

This directory contains all Vault configuration, policies, initialization scripts, and Vault Agent sidecar configurations for the Bhukkad microservices platform.

## Directory Structure

```
deploy/vault/
├── vault-config.hcl              # Vault server configuration with TLS
├── policies.hcl                  # All service policies
├── init-vault.sh                 # Vault initialization script
├── vault-agent-config.hcl        # Generic Vault Agent template
├── vault-agent-auth.hcl          # Auth service Vault Agent config
├── vault-agent-catalog.hcl       # Catalog service Vault Agent config
├── vault-agent-commerce.hcl      # Commerce service Vault Agent config
├── vault-agent-admin.hcl         # Admin service Vault Agent config
├── vault-agent-engagement.hcl    # Engagement service Vault Agent config
├── vault-agent-tenant.hcl        # Tenant service Vault Agent config
├── vault-agent-notification.hcl  # Notification service Vault Agent config
├── vault-agent-gateway.hcl       # Gateway service Vault Agent config
├── auth-policy.hcl               # Legacy auth service policy
├── templates/                    # Vault Agent templates
│   ├── auth-config.tpl
│   ├── catalog-config.tpl
│   ├── commerce-config.tpl
│   ├── admin-config.tpl
│   ├── engagement-config.tpl
│   ├── tenant-config.tpl
│   ├── notification-config.tpl
│   ├── gateway-config.tpl
│   ├── database-config.tpl
│   ├── database-config-catalog.tpl
│   ├── database-config-commerce.tpl
│   ├── database-config-admin.tpl
│   ├── database-config-engagement.tpl
│   ├── database-config-tenant.tpl
│   ├── database-config-notification.tpl
│   ├── database-config-gateway.tpl
│   ├── shared-config.tpl
│   ├── transit-config.tpl
│   ├── transit-config-commerce.tpl
│   ├── transit-config-gateway.tpl
│   └── pki-config.tpl
└── README.md                     # This file
```

## Quick Start

### 1. Start Vault Server

```bash
# Using Docker Compose (recommended for local development)
docker-compose -f deploy/vault/docker-compose.yml up -d

# Or run Vault directly
vault server -config=deploy/vault/vault-config.hcl
```

### 2. Initialize Vault

```bash
# Make script executable
chmod +x deploy/vault/init-vault.sh

# Run initialization (requires VAULT_ADDR and TLS certs)
VAULT_ADDR=https://vault:8200 \
VAULT_CACERT=/path/to/ca.crt \
VAULT_CLIENT_CERT=/path/to/vault.crt \
VAULT_CLIENT_KEY=/path/to/vault.key \
deploy/vault/init-vault.sh
```

### 3. Verify Initialization

```bash
# Check Vault status
vault status

# List enabled secrets engines
vault secrets list

# List auth methods
vault auth list

# List policies
vault policy list
```

## Vault Configuration

### Server Configuration (`vault-config.hcl`)

Key features:
- **Raft storage** for HA clustering
- **TLS encryption** for all communication
- **Shamir seal** with 5 shares, 3 threshold
- **Audit logging** to file in JSON format
- **Prometheus metrics** endpoint
- **UI enabled** for web interface

### TLS Certificates

Place certificates in `/vault/tls/`:
- `ca.crt` - CA certificate
- `vault.crt` - Vault server certificate
- `vault.key` - Vault server private key
- `vault-agent.crt` - Vault Agent client certificate
- `vault-agent.key` - Vault Agent client private key

Generate with:
```bash
# Create CA
openssl req -x509 -newkey rsa:4096 -keyout ca.key -out ca.crt -days 365 -nodes -subj "/CN=Bhukkad CA"

# Create server cert
openssl req -newkey rsa:4096 -keyout vault.key -out vault.csr -nodes -subj "/CN=vault"
openssl x509 -req -in vault.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out vault.crt -days 365 -sha256

# Create agent cert
openssl req -newkey rsa:4096 -keyout vault-agent.key -out vault-agent.csr -nodes -subj "/CN=vault-agent"
openssl x509 -req -in vault-agent.csr -CA ca.crt -CAkey ca.key -CAcreateserial -out vault-agent.crt -days 365 -sha256
```

## Secrets Engines

### KV v2 (`secret/`)
Versioned key-value store for static secrets.

Paths:
- `secret/data/auth/*` - Auth service secrets
- `secret/data/catalog/*` - Catalog service secrets
- `secret/data/commerce/*` - Commerce service secrets
- `secret/data/admin/*` - Admin service secrets
- `secret/data/engagement/*` - Engagement service secrets
- `secret/data/tenant/*` - Tenant service secrets
- `secret/data/notification/*` - Notification service secrets
- `secret/data/gateway/*` - Gateway service secrets
- `secret/data/shared/*` - Shared infrastructure secrets

### Transit (`transit/`)
Encryption as a service.

Keys created:
- `auth-service` - Auth service encryption
- `catalog-service` - Catalog service encryption
- `commerce-service` - Commerce service encryption
- `admin-service` - Admin service encryption
- `engagement-service` - Engagement service encryption
- `tenant-service` - Tenant service encryption
- `notification-service` - Notification service encryption
- `gateway-service` - Gateway service encryption
- `shared` - Shared encryption key

Operations: encrypt, decrypt, rewrap, sign, verify

### Database (`database/`)
Dynamic PostgreSQL credentials.

Roles:
- `auth` - Auth service DB role (read/write)
- `catalog` - Catalog service DB role (read/write)
- `commerce` - Commerce service DB role (read/write)
- `admin` - Admin service DB role (full access)
- `engagement` - Engagement service DB role (read/write)
- `tenant` - Tenant service DB role (read/write)
- `notification` - Notification service DB role (read/write)
- `gateway` - Gateway service DB role (read-only)

TTL: 1 hour default, 24 hours max

### PKI (`pki/`)
Certificate management for mTLS.

- Root CA: `bhukkad.internal` (10 year TTL)
- Role: `services` (allows subdomains, 30 day max TTL)
- Issues certificates for: `*.bhukkad.internal`, `*.svc.cluster.local`

## Authentication Methods

### AppRole (`auth/approle/`)
Service-to-service authentication.

Each service has a role:
- `auth-service`
- `catalog-service`
- `commerce-service`
- `admin-service`
- `engagement-service`
- `tenant-service`
- `notification-service`
- `gateway-service`
- `vault-agent` (for sidecar)

Token TTL: 1 hour, Max TTL: 4 hours
Secret ID TTL: 24 hours, Unlimited uses

### Kubernetes (`auth/kubernetes/`)
Pod-based authentication for Kubernetes deployments.

Roles bound to service accounts in `bhukkad` namespace:
- `auth-service` → `auth` SA
- `catalog-service` → `catalog` SA
- `commerce-service` → `commerce` SA
- `admin-service` → `admin` SA
- `engagement-service` → `engagement` SA
- `tenant-service` → `tenant` SA
- `notification-service` → `notification` SA
- `gateway-service` → `gateway` SA

## Policies

Each service has a dedicated policy following least privilege principle.

### Policy Summary

| Service | Secrets Access | Database | Transit | PKI | Other |
|---------|---------------|----------|---------|-----|-------|
| auth-service | `secret/data/auth/*`, `secret/data/shared/*` | `database/creds/auth` | encrypt/decrypt/sign/verify | - | totp |
| catalog-service | `secret/data/catalog/*`, `secret/data/shared/*` | `database/creds/catalog` | - | - | - |
| commerce-service | `secret/data/commerce/*`, `secret/data/shared/*` | `database/creds/commerce` | encrypt/decrypt/rewrap | - | - |
| admin-service | `secret/data/admin/*`, `secret/data/*` (list) | `database/creds/admin` | - | - | token self-management |
| engagement-service | `secret/data/engagement/*`, `secret/data/shared/*` | `database/creds/engagement` | - | - | - |
| tenant-service | `secret/data/tenant/*`, `secret/data/shared/*` | `database/creds/tenant` | - | - | - |
| notification-service | `secret/data/notification/*`, `secret/data/shared/*` | `database/creds/notification` | - | - | - |
| gateway-service | `secret/data/gateway/*`, `secret/data/*` (list) | `database/creds/gateway` | verify | issue/cert | - |

### Applying Policies

```bash
# Apply all policies from policies.hcl
vault policy write auth-service - < deploy/vault/policies.hcl
# ... repeat for each service

# Or use the init script which applies them automatically
```

## Vault Agent Sidecar

Each service runs a Vault Agent sidecar that:
1. Authenticates via AppRole
2. Renews tokens automatically
3. Renders secrets to files via templates
4. Sends SIGHUP to service on secret changes

### Deployment (Kubernetes)

```yaml
# Example Deployment with Vault Agent sidecar
apiVersion: apps/v1
kind: Deployment
metadata:
  name: auth-service
spec:
  template:
    metadata:
      annotations:
        vault.hashicorp.com/agent-inject: "true"
        vault.hashicorp.com/role: "auth-service"
        vault.hashicorp.com/agent-inject-secret-auth: "secret/data/auth/config"
        vault.hashicorp.com/agent-inject-template-auth: |
          {{- with secret "secret/data/auth/config" -}}
          JWT_SECRET={{ .Data.data.jwt_secret }}
          {{- end }}
    spec:
      serviceAccountName: auth
      containers:
      - name: auth-service
        image: bhukkad/auth-service:latest
        volumeMounts:
        - name: vault-secrets
          mountPath: /vault/secrets
          readOnly: true
      volumes:
      - name: vault-secrets
        emptyDir: {}
```

### Deployment (Docker Compose)

```yaml
services:
  auth-service:
    image: bhukkad/auth-service:latest
    volumes:
      - ./deploy/vault/vault-agent-auth.hcl:/vault/config/vault-agent.hcl:ro
      - ./deploy/vault/templates:/vault/templates:ro
      - vault-secrets:/vault/secrets
      - vault-token:/vault/token
      - ./deploy/tls:/vault/tls:ro
    environment:
      - VAULT_ROLE_ID_FILE=/vault/secrets/role_id
      - VAULT_SECRET_ID_FILE=/vault/secrets/secret_id
    depends_on:
      - vault-agent

  vault-agent:
    image: hashicorp/vault:latest
    command: agent -config=/vault/config/vault-agent.hcl
    volumes:
      - ./deploy/vault/vault-agent-auth.hcl:/vault/config/vault-agent.hcl:ro
      - ./deploy/vault/templates:/vault/templates:ro
      - vault-secrets:/vault/secrets
      - vault-token:/vault/token
      - ./deploy/tls:/vault/tls:ro
    depends_on:
      - vault

volumes:
  vault-secrets:
  vault-token:
```

## Secret Management

### Writing Secrets

```bash
# Write a secret
vault kv put secret/auth/config \
  jwt_secret="$(openssl rand -base64 32)" \
  jwt_expiry="15m" \
  refresh_expiry="7d"

# Read a secret
vault kv get secret/auth/config

# List secrets
vault kv list secret/auth/

# Delete a secret
vault kv delete secret/auth/old-config

# Destroy a version
vault kv destroy -versions=1 secret/auth/config

# Metadata
vault kv metadata get secret/auth/config
```

### Database Credentials

```bash
# Generate dynamic credentials
vault read database/creds/auth

# Renew lease
vault lease renew database/creds/auth/<lease_id>

# Revoke lease
vault lease revoke database/creds/auth/<lease_id>
```

### Transit Encryption

```bash
# Encrypt
vault write transit/encrypt/auth-service plaintext=$(echo -n "sensitive data" | base64)

# Decrypt
vault write transit/decrypt/auth-service ciphertext=vault:v1:...

# Sign
vault write transit/sign/auth-service input=$(echo -n "data" | base64)

# Verify
vault write transit/verify/auth-service input=$(echo -n "data" | base64) signature=...
```

### PKI Certificates

```bash
# Issue certificate
vault write pki/issue/services common_name="api.bhukkad.internal" ttl="24h"

# Revoke certificate
vault write pki/revoke serial_number=...

# Generate CRL
vault write pki/crl/expiry expiry="72h"
```

## Audit Logging

Audit device writes to `/vault/logs/vault-audit.log` in JSON format.

```bash
# View recent audit logs
tail -f /vault/logs/vault-audit.log | jq .

# Filter by path
tail -f /vault/logs/vault-audit.log | jq 'select(.request.path | contains("secret/data/auth"))'
```

## Backup and Disaster Recovery

### Backup

```bash
# Backup raft storage
vault operator raft snapshot save vault-backup.snap

# Backup policies
vault policy list | xargs -I{} vault policy read {} > policies-backup.hcl

# Backup secrets (metadata only)
vault kv list -format=json secret/ | jq -r '.[]' | xargs -I{} vault kv metadata get secret/{} > secrets-metadata.json
```

### Restore

```bash
# Restore raft snapshot
vault operator raft snapshot restore vault-backup.snap

# Reapply policies
vault policy write auth-service policies-backup.hcl
# ...
```

## Monitoring

### Health Checks

```bash
# Vault health
vault status

# Seal status
vault status -format=json | jq '.sealed'

# Leadership (HA)
vault status -format=json | jq '.leader_cluster_address'
```

### Prometheus Metrics

Available at `http://vault:8200/v1/sys/metrics?format=prometheus`

Key metrics:
- `vault_core_handle_request` - Request latency
- `vault_core_leader` - Leadership status
- `vault_core_seal_status` - Seal status
- `vault_audit_request_total` - Audit request count
- `vault_token_lookup` - Token lookup count

## Security Best Practices

1. **Never commit secrets** - Use environment variables or Kubernetes secrets for role_id/secret_id
2. **Rotate secrets regularly** - Use `secret_id_ttl` and `secret_id_num_uses` for AppRole
3. **Use Kubernetes auth in production** - Eliminates static secret_id
4. **Enable audit logging** - Track all access
5. **Use TLS everywhere** - Encrypt all communication
6. **Limit policy scope** - Least privilege per service
7. **Monitor seal status** - Alert on unsealed state changes
8. **Backup regularly** - Test restore procedures
9. **Use short TTLs** - Minimize blast radius of compromised tokens
10. **Separate environments** - Dev/Staging/Prod Vault clusters

## Troubleshooting

### Vault Won't Start

```bash
# Check logs
docker logs vault

# Check config syntax
vault server -config=vault-config.hcl -dev
```

### Permission Denied

```bash
# Check token capabilities
vault token capabilities <token> secret/data/auth/config

# Check policy
vault policy read auth-service
```

### Seal Issues

```bash
# Check seal status
vault status

# Unseal manually
vault operator unseal <key1>
vault operator unseal <key2>
vault operator unseal <key3>
```

### Template Not Rendering

```bash
# Check Vault Agent logs
docker logs vault-agent

# Test template manually
vault agent -config=vault-agent.hcl -log-level=debug
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `VAULT_ADDR` | Vault server address | `https://vault:8200` |
| `VAULT_CACERT` | CA certificate path | `/vault/tls/ca.crt` |
| `VAULT_CLIENT_CERT` | Client certificate path | `/vault/tls/vault.crt` |
| `VAULT_CLIENT_KEY` | Client key path | `/vault/tls/vault.key` |
| `VAULT_DB_ADMIN_PASSWORD` | PostgreSQL admin password | Required |
| `VAULT_ROLE_ID` | AppRole role_id | From file |
| `VAULT_SECRET_ID` | AppRole secret_id | From file |

## Files Created Summary

| File | Purpose |
|------|---------|
| `vault-config.hcl` | Vault server configuration with TLS, Raft storage, audit logging |
| `policies.hcl` | All 8 service policies + Vault Agent policy |
| `init-vault.sh` | Complete initialization script (unseal, engines, auth, policies, secrets) |
| `vault-agent-config.hcl` | Generic Vault Agent template |
| `vault-agent-*.hcl` | Service-specific Vault Agent configs (8 files) |
| `templates/*.tpl` | Go templates for secret rendering (19 files) |
| `auth-policy.hcl` | Legacy auth policy (kept for compatibility) |
| `README.md` | This documentation |

## Verification Checklist

After deployment, verify:

- [ ] Vault server starts and is unsealed
- [ ] All 4 secrets engines enabled (KV v2, Transit, Database, PKI)
- [ ] All 8 service policies applied
- [ ] Both auth methods enabled (AppRole, Kubernetes)
- [ ] All 9 AppRole roles created
- [ ] All 8 Kubernetes auth roles created
- [ ] Initial secrets written to KV v2
- [ ] Transit keys created for all services
- [ ] Database roles configured with correct TTL
- [ ] PKI root CA and roles configured
- [ ] Audit device writing to log file
- [ ] Vault Agent sidecars can authenticate and render templates
- [ ] Services can read secrets from rendered files
- [ ] Dynamic database credentials work
- [ ] Transit encrypt/decrypt operations work
- [ ] PKI certificate issuance works
- [ ] Backup/restore procedure tested
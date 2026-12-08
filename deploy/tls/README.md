# Bhukkad TLS/mTLS Certificate Management

This directory contains scripts and configuration for generating TLS certificates for all Bhukkad services with mutual TLS (mTLS) support.

## Overview

The certificate infrastructure provides:
- **Root CA** - Self-signed CA for development, replaceable with corporate PKI for production
- **Server certificates** - For each service (gRPC, HTTP, PostgreSQL, Redis, Kafka, PgBouncer)
- **Client certificates** - For service-to-service mTLS authentication
- **PKCS#12 bundles** - For Java/Go services requiring keystore format

## Quick Start

```bash
cd deploy/tls

# Generate certificates for development (365 days validity)
./generate-certs.sh

# Generate with custom validity (e.g., 90 days for production-like testing)
./generate-certs.sh ./certs 90

# Generate to custom directory
./generate-certs.sh /path/to/certs 365
```

## Directory Structure

After generation, the following structure is created:

```
certs/
├── ca.pem                    # Root CA certificate (public)
├── ca-key.pem                # Root CA private key (KEEP SECURE!)
├── ca.srl                    # CA serial number file
├── auth/
│   ├── auth.pem              # Server certificate
│   ├── auth-key.pem          # Private key
│   ├── auth-combined.pem     # Cert + key combined
│   └── auth.p12              # PKCS#12 keystore (password: bhukkad123)
├── tenant/
├── catalog/
├── commerce/
├── admin/
├── engagement/
├── notification/
├── gateway/
├── postgres/
├── redis/
├── kafka/
├── pgbouncer/
├── vault/
└── client/
    ├── client.pem            # Client certificate for mTLS
    ├── client-key.pem        # Client private key
    ├── client-combined.pem   # Cert + key combined
    └── client.p12            # PKCS#12 keystore
```

## Services and Certificate Requirements

| Service | Protocol | Certificate Type | SANs |
|---------|----------|------------------|------|
| Gateway | HTTPS/gRPC | Server + Client | gateway, api.bhukkad.local, api.bhukkad.in |
| Auth | gRPC/HTTP | Server + Client | auth.bhukkad.svc.cluster.local |
| Tenant | gRPC/HTTP | Server + Client | tenant.bhukkad.svc.cluster.local |
| Catalog | gRPC/HTTP | Server + Client | catalog.bhukkad.svc.cluster.local |
| Commerce | gRPC/HTTP | Server + Client | commerce.bhukkad.svc.cluster.local |
| Admin | gRPC/HTTP | Server + Client | admin.bhukkad.svc.cluster.local |
| Engagement | gRPC/HTTP | Server + Client | engagement.bhukkad.svc.cluster.local |
| Notification | gRPC/HTTP | Server + Client | notification.bhukkad.svc.cluster.local |
| PostgreSQL | PostgreSQL TLS | Server + Client | postgres.bhukkad.svc.cluster.local |
| PgBouncer | PostgreSQL TLS | Server + Client | pgbouncer.bhukkad.svc.cluster.local |
| Redis | Redis TLS | Server + Client | redis.bhukkad.svc.cluster.local |
| Kafka | Kafka TLS | Server + Client | kafka-0..5.kafka.bhukkad.svc.cluster.local |
| Vault | HTTPS | Server + Client | vault.bhukkad.svc.cluster.local |

## Configuration Files

### openssl.cnf
OpenSSL configuration with:
- CA policy definitions
- Certificate extensions (v3_ca, server_cert, client_cert)
- Service-specific SAN configurations
- CRL and OCSP configuration

### generate-certs.sh
Main generation script with:
- Root CA generation (4096-bit RSA)
- Service certificate generation (2048-bit RSA)
- Automatic SAN assignment per service
- PKCS#12 bundle creation
- Configurable validity period

## mTLS Configuration

### Server-side (Service Configuration)

Each service needs:
```yaml
# Example: Spring Boot application.yml
server:
  ssl:
    enabled: true
    key-store: classpath:keystore.p12
    key-store-password: bhukkad123
    key-store-type: PKCS12
    trust-store: classpath:truststore.p12
    trust-store-password: bhukkad123
    trust-store-type: PKCS12
    client-auth: need  # or 'want' for optional mTLS
```

```go
// Example: Go gRPC server
creds, _ := credentials.NewServerTLSFromFile("certs/auth/auth.pem", "certs/auth/auth-key.pem")
clientCAs, _ := ioutil.ReadFile("certs/ca.pem")
certPool := x509.NewCertPool()
certPool.AppendCertsFromPEM(clientCAs)
config := &tls.Config{
    Certificates: []tls.Certificate{creds},
    ClientAuth:   tls.RequireAndVerifyClientCert,
    ClientCAs:    certPool,
}
```

### Client-side (Service-to-Service)

```yaml
# Example: Spring Boot WebClient
http:
  client:
    ssl:
      key-store: classpath:keystore.p12
      key-store-password: bhukkad123
      trust-store: classpath:truststore.p12
      trust-store-password: bhukkad123
```

```go
// Example: Go gRPC client
creds, _ := credentials.NewClientTLSFromFile("certs/ca.pem", "auth.bhukkad.svc.cluster.local")
conn, _ := grpc.Dial("auth:9090", grpc.WithTransportCredentials(creds))
```

## Kubernetes Deployment

### Create TLS Secrets

```bash
# Server certificates
kubectl create secret tls auth-tls \
  --cert=certs/auth/auth.pem \
  --key=certs/auth/auth-key.pem \
  -n bhukkad

# CA bundle for mTLS verification
kubectl create configmap ca-bundle \
  --from-file=ca.pem=certs/ca.pem \
  -n bhukkad
```

### Mount in Pods

```yaml
volumes:
  - name: tls-certs
    secret:
      secretName: auth-tls
  - name: ca-bundle
    configMap:
      name: ca-bundle

containers:
  - name: auth-service
    volumeMounts:
      - name: tls-certs
        mountPath: /etc/tls
        readOnly: true
      - name: ca-bundle
        mountPath: /etc/ca
        readOnly: true
```

## Production Considerations

### ⚠️ DEVELOPMENT ONLY WARNING

**These certificates are self-signed and NOT suitable for production use.**

For production, you MUST:

1. **Replace the Root CA** with a trusted CA:
   - Corporate PKI (Microsoft AD CS, HashiCorp Vault PKI, etc.)
   - Public CA (Let's Encrypt, DigiCert, GlobalSign)
   - Cloud provider CA (AWS ACM, Google Certificate Manager, Azure Key Vault)

2. **Use cert-manager** in Kubernetes for automatic certificate lifecycle:
   ```yaml
   apiVersion: cert-manager.io/v1
   kind: ClusterIssuer
   metadata:
     name: letsencrypt-prod
   spec:
     acme:
       server: https://acme-v02.api.letsencrypt.org/directory
       email: platform@bhukkad.in
       privateKeySecretRef:
         name: letsencrypt-prod-key
       solvers:
       - http01:
           ingress:
             class: nginx
   ```

3. **Implement proper key management**:
   - Store private keys in HashiCorp Vault, AWS Secrets Manager, or Kubernetes Secrets
   - Never commit private keys to git
   - Use hardware security modules (HSMs) for CA keys

4. **Configure certificate rotation**:
   - Use short validity periods (90 days max)
   - Automate renewal with cert-manager or custom operators
   - Monitor expiration with alerts (30/14/7 days before expiry)

5. **Enable revocation checking**:
   - Deploy CRL distribution points
   - Configure OCSP responders
   - Implement OCSP stapling

6. **Separate trust domains**:
   - Different CAs for dev/staging/production
   - Separate CAs for internal vs external traffic
   - Consider separate CAs per service mesh zone

## Certificate Validation

### Verify Certificate Chain

```bash
# Verify server certificate against CA
openssl verify -CAfile certs/ca.pem certs/auth/auth.pem

# Check certificate details
openssl x509 -in certs/auth/auth.pem -text -noout

# Verify PKCS#12
openssl pkcs12 -in certs/auth/auth.p12 -info -passin pass:bhukkad123
```

### Test mTLS Connection

```bash
# Test with OpenSSL
openssl s_client -connect auth:9090 \
  -CAfile certs/ca.pem \
  -cert certs/client/client.pem \
  -key certs/client/client-key.pem

# Test with curl (HTTP)
curl --cacert certs/ca.pem \
  --cert certs/client/client.pem \
  --key certs/client/client-key.pem \
  https://auth.bhukkad.svc.cluster.local:8443/health
```

## Troubleshooting

### Common Issues

| Issue | Solution |
|-------|----------|
| `certificate verify failed` | Ensure CA cert is in trust store |
| `hostname mismatch` | Check SANs include service DNS names |
| `certificate expired` | Regenerate with `./generate-certs.sh` |
| `key mismatch` | Verify cert and key match: `openssl x509 -noout -modulus -in cert.pem \| openssl md5` and same for key |

### Regenerating Certificates

```bash
# Clean and regenerate
rm -rf certs/
./generate-certs.sh
```

## Security Best Practices

1. **Private Key Protection**
   - File permissions: `chmod 600 *-key.pem *-combined.pem *.p12`
   - Encrypt PKCS#12 with strong passwords
   - Use different passwords per environment

2. **Certificate Lifecycle**
   - Monitor expiration dates
   - Automate rotation
   - Maintain certificate inventory

3. **Network Security**
   - Enforce mTLS on all service-to-service communication
   - Use network policies to restrict traffic
   - Implement zero-trust architecture

4. **Audit and Compliance**
   - Log certificate issuance and revocation
   - Regular security scans
   - Compliance reporting (SOC2, PCI-DSS, etc.)

## References

- [RFC 5280 - PKIX Certificate Profile](https://tools.ietf.org/html/rfc5280)
- [RFC 7525 - TLS Best Practices](https://tools.ietf.org/html/rfc7525)
- [cert-manager Documentation](https://cert-manager.io/docs/)
- [HashiCorp Vault PKI](https://www.vaultproject.io/docs/secrets/pki)
- [Kubernetes TLS Secrets](https://kubernetes.io/docs/concepts/configuration/secret/#tls-secrets)
#!/usr/bin/env bash
#
# generate-certs.sh
#
# ============================================================================
# FOR LOCAL DEVELOPMENT ONLY.  DO NOT USE THESE CERTIFICATES IN ANY
# STAGING OR PRODUCTION ENVIRONMENT.
#
# These are self-signed certificates. They are NOT signed by a trusted CA and
# will produce browser/client trust errors. Use a managed CA (AWS ACM,
# cert-manager + Let's Encrypt, or your corporate PKI) for anything beyond
# local development.
# ============================================================================
#
# Generates a complete mTLS certificate chain for all Bhukkad services:
#   - Root CA (ca.pem, ca-key.pem)
#   - Server certificates for each service (PostgreSQL, Redis, Kafka, gRPC, HTTP)
#   - Client certificates for mTLS authentication
#
# Usage:
#   ./generate-certs.sh [output_dir] [validity_days]
#
# Defaults: output_dir = ./certs, validity_days = 365
#
# Production Notes:
#   1. Replace self-signed CA with your corporate PKI or managed CA (Let's Encrypt, AWS ACM, etc.)
#   2. Use cert-manager in Kubernetes for automatic certificate rotation
#   3. Store private keys in Vault or Kubernetes Secrets, never in git
#   4. Use shorter validity periods (90 days) with automated rotation
#   5. Implement certificate revocation checking (CRL/OCSP)
#   6. Use separate CAs for different trust domains if needed
#   7. Enable certificate transparency logging for public endpoints
# ============================================================================

set -euo pipefail

OUT_DIR="${1:-./certs}"
DAYS="${2:-365}"

# Service names for certificate generation
SERVICES=(
    "postgres"
    "redis"
    "kafka"
    "auth"
    "tenant"
    "catalog"
    "commerce"
    "admin"
    "notification"
    "gateway"
    "pgbouncer"
    "vault"
    "client"  # Generic client cert for service-to-service mTLS
)

mkdir -p "${OUT_DIR}"

echo "============================================================================="
echo "Generating Bhukkad mTLS Certificate Chain (valid ${DAYS} days)"
echo "Output directory: ${OUT_DIR}"
echo "============================================================================="
echo

# -----------------------------------------------------------------------------
# 1. Generate Root CA
# -----------------------------------------------------------------------------
echo "[1/4] Generating Root CA..."
CA_KEY="${OUT_DIR}/ca-key.pem"
CA_CERT="${OUT_DIR}/ca.pem"
CA_CSR="${OUT_DIR}/ca.csr"

openssl genrsa -out "${CA_KEY}" 4096
chmod 600 "${CA_KEY}"

openssl req -new -x509 -key "${CA_KEY}" -out "${CA_CERT}" -days "${DAYS}" \
    -subj "/C=IN/ST=KA/L=Bengaluru/O=Bhukkad/OU=Platform/CN=Bhukkad Root CA" \
    -addext "basicConstraints=critical,CA:TRUE,pathlen:1" \
    -addext "keyUsage=critical,keyCertSign,cRLSign" \
    -addext "subjectKeyIdentifier=hash" \
    -addext "authorityKeyIdentifier=keyid:always"

echo "  CA cert: ${CA_CERT}"
echo "  CA key : ${CA_KEY} (KEEP SECURE!)"
echo

# -----------------------------------------------------------------------------
# 2. Generate Server Certificates for each service
# -----------------------------------------------------------------------------
echo "[2/4] Generating server certificates for services..."

for SERVICE in "${SERVICES[@]}"; do
    SERVICE_DIR="${OUT_DIR}/${SERVICE}"
    mkdir -p "${SERVICE_DIR}"

    KEY="${SERVICE_DIR}/${SERVICE}-key.pem"
    CERT="${SERVICE_DIR}/${SERVICE}.pem"
    CSR="${SERVICE_DIR}/${SERVICE}.csr"
    EXT="${SERVICE_DIR}/${SERVICE}.ext"

    # Generate private key
    openssl genrsa -out "${KEY}" 2048
    chmod 600 "${KEY}"

    # Determine SANs based on service
    case "${SERVICE}" in
        postgres)
            SANS="DNS:postgres,DNS:postgres.bhukkad.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
            ;;
        redis)
            SANS="DNS:redis,DNS:redis.bhukkad.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
            ;;
        kafka)
            SANS="DNS:kafka,DNS:kafka.bhukkad.svc.cluster.local,DNS:kafka-0.kafka.bhukkad.svc.cluster.local,DNS:kafka-1.kafka.bhukkad.svc.cluster.local,DNS:kafka-2.kafka.bhukkad.svc.cluster.local,DNS:kafka-3.kafka.bhukkad.svc.cluster.local,DNS:kafka-4.kafka.bhukkad.svc.cluster.local,DNS:kafka-5.kafka.bhukkad.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
            ;;
        pgbouncer)
            SANS="DNS:pgbouncer,DNS:pgbouncer.bhukkad.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
            ;;
        vault)
            SANS="DNS:vault,DNS:vault.bhukkad.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
            ;;
        gateway)
            SANS="DNS:gateway,DNS:gateway.bhukkad.svc.cluster.local,DNS:api.bhukkad.local,DNS:api.bhukkad.in,DNS:localhost,IP:127.0.0.1"
            ;;
        client)
            SANS="DNS:client"
            ;;
        *)
            SANS="DNS:${SERVICE},DNS:${SERVICE}.bhukkad.svc.cluster.local,DNS:localhost,IP:127.0.0.1"
            ;;
    esac

    # Create CSR
    SERVICE_UPPER=$(echo "${SERVICE}" | tr '[:lower:]' '[:upper:]')
    openssl req -new -key "${KEY}" -out "${CSR}" \
        -subj "/C=IN/ST=KA/L=Bengaluru/O=Bhukkad/OU=${SERVICE_UPPER}/CN=${SERVICE}.bhukkad.svc.cluster.local" \
        -addext "subjectAltName=${SANS}"

    # Create extension file
    cat > "${EXT}" <<EOF
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=serverAuth,clientAuth
subjectAltName=${SANS}
EOF

    # Sign with CA
    openssl x509 -req -in "${CSR}" -CA "${CA_CERT}" -CAkey "${CA_KEY}" \
        -CAcreateserial -out "${CERT}" -days "${DAYS}" \
        -extfile "${EXT}" -sha256

    # Create combined PEM for services that need it (cert + key)
    cat "${CERT}" "${KEY}" > "${SERVICE_DIR}/${SERVICE}-combined.pem"
    chmod 600 "${SERVICE_DIR}/${SERVICE}-combined.pem"

    # Cleanup
    rm -f "${CSR}" "${EXT}"

    echo "  ${SERVICE}: ${CERT} + ${KEY}"
done

echo

# -----------------------------------------------------------------------------
# 3. Generate Client Certificate (for mTLS client auth)
# -----------------------------------------------------------------------------
echo "[3/4] Generating client certificate for mTLS..."

CLIENT_DIR="${OUT_DIR}/client"
CLIENT_KEY="${CLIENT_DIR}/client-key.pem"
CLIENT_CERT="${CLIENT_DIR}/client.pem"
CLIENT_CSR="${CLIENT_DIR}/client.csr"
CLIENT_EXT="${CLIENT_DIR}/client.ext"

# Generate client private key (separate from server certs)
openssl genrsa -out "${CLIENT_KEY}" 2048
chmod 600 "${CLIENT_KEY}"

# Create CSR for client
openssl req -new -key "${CLIENT_KEY}" -out "${CLIENT_CSR}" \
    -subj "/C=IN/ST=KA/L=Bengaluru/O=Bhukkad/OU=CLIENT/CN=client" \
    -addext "subjectAltName=DNS:client"

# Create extension file with clientAuth EKU
cat > "${CLIENT_EXT}" <<EOF
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage=critical,digitalSignature,keyEncipherment
extendedKeyUsage=clientAuth
subjectAltName=DNS:client
EOF

# Sign with CA
openssl x509 -req -in "${CLIENT_CSR}" -CA "${CA_CERT}" -CAkey "${CA_KEY}" \
    -CAcreateserial -out "${CLIENT_CERT}" -days "${DAYS}" \
    -extfile "${CLIENT_EXT}" -sha256

cat "${CLIENT_CERT}" "${CLIENT_KEY}" > "${CLIENT_DIR}/client-combined.pem"
chmod 600 "${CLIENT_DIR}/client-combined.pem"

rm -f "${CLIENT_CSR}" "${CLIENT_EXT}"

echo "  client: ${CLIENT_CERT} + ${CLIENT_KEY}"
echo

# -----------------------------------------------------------------------------
# 4. Generate PKCS#12 bundles for Java/Go services that need them
# -----------------------------------------------------------------------------
echo "[4/4] Generating PKCS#12 bundles..."

for SERVICE in "${SERVICES[@]}"; do
    SERVICE_DIR="${OUT_DIR}/${SERVICE}"
    if [[ -f "${SERVICE_DIR}/${SERVICE}.pem" && -f "${SERVICE_DIR}/${SERVICE}-key.pem" ]]; then
        openssl pkcs12 -export \
            -in "${SERVICE_DIR}/${SERVICE}.pem" \
            -inkey "${SERVICE_DIR}/${SERVICE}-key.pem" \
            -certfile "${CA_CERT}" \
            -out "${SERVICE_DIR}/${SERVICE}.p12" \
            -passout pass:bhukkad123 \
            -name "${SERVICE}"
        echo "  ${SERVICE}: ${SERVICE_DIR}/${SERVICE}.p12 (password: bhukkad123)"
    fi
done

# Client PKCS#12
openssl pkcs12 -export \
    -in "${CLIENT_DIR}/client.pem" \
    -inkey "${CLIENT_DIR}/client-key.pem" \
    -certfile "${CA_CERT}" \
    -out "${CLIENT_DIR}/client.p12" \
    -passout pass:bhukkad123 \
    -name "client"
echo "  client: ${CLIENT_DIR}/client.p12 (password: bhukkad123)"

echo
echo "============================================================================="
echo "Certificate generation complete!"
echo "============================================================================="
echo
echo "Directory structure:"
find "${OUT_DIR}" -type f -name "*.pem" -o -name "*.p12" | sort
echo
echo "IMPORTANT SECURITY NOTES:"
echo "  1. Private keys (*-key.pem, *-combined.pem, *.p12) are sensitive!"
echo "  2. Never commit private keys to git - add certs/ to .gitignore"
echo "  3. For production, use a proper CA (cert-manager, AWS ACM, HashiCorp Vault PKI)"
echo "  4. Rotate certificates every 90 days with automated tooling"
echo "  5. Store CA private key offline in HSM or Vault"
echo "  6. Use different CAs for different environments (dev/staging/prod)"
echo
echo "Kubernetes Usage:"
echo "  kubectl create secret tls postgres-tls \\"
echo "    --cert=certs/postgres/postgres.pem \\"
echo "    --key=certs/postgres/postgres-key.pem -n bhukkad"
echo
echo "  # For mTLS, also create CA bundle:"
echo "  kubectl create configmap ca-bundle \\"
echo "    --from-file=ca.pem=certs/ca.pem -n bhukkad"
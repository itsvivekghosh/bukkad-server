#!/bin/bash
# TLS Certificate Generation Script for Bhukkad Platform
# Generates self-signed certificates for development and production-ready certs for production

set -euo pipefail

CERT_DIR="${1:-./certs}"
DOMAIN="${2:-bhukkad.com}"
DAYS="${3:-365}"

mkdir -p "$CERT_DIR"

echo "Generating certificates for $DOMAIN in $CERT_DIR..."

# Generate CA
echo "Generating CA..."
openssl req -x509 -newkey rsa:4096 -keyout "$CERT_DIR/ca.key" -out "$CERT_DIR/ca.crt" \
  -days "$DAYS" -nodes -subj "/CN=Bhukkad CA/O=Bhukkad Platform"

# Generate server certificate
echo "Generating server certificate for *.$DOMAIN..."
openssl req -newkey rsa:4096 -keyout "$CERT_DIR/server.key" -out "$CERT_DIR/server.csr" \
  -nodes -subj "/CN=*.$DOMAIN/O=Bhukkad Platform"

openssl x509 -req -in "$CERT_DIR/server.csr" -CA "$CERT_DIR/ca.crt" -CAkey "$CERT_DIR/ca.key" \
  -CAcreateserial -out "$CERT_DIR/server.crt" -days "$DAYS" -sha256 \
  -extfile <(cat <<EOF
[req]
distinguished_name = req_distinguished_name
req_extensions = v3_req
[req_distinguished_name]
[v3_req]
subjectAltName = @alt_names
[alt_names]
DNS.1 = *.$DOMAIN
DNS.2 = $DOMAIN
DNS.3 = api.$DOMAIN
DNS.4 = admin.$DOMAIN
DNS.5 = auth.$DOMAIN
DNS.6 = *.bhukkad.com
EOF
)

# Generate client certificate for mTLS
echo "Generating client certificate for mTLS..."
openssl req -newkey rsa:4096 -keyout "$CERT_DIR/client.key" -out "$CERT_DIR/client.csr" \
  -nodes -subj "/CN=client.bhukkad.com/O=Bhukkad Platform"

openssl x509 -req -in "$CERT_DIR/client.csr" -CA "$CERT_DIR/ca.crt" -CAkey "$CERT_DIR/ca.key" \
  -CAcreateserial -out "$CERT_DIR/client.crt" -days "$DAYS" -sha256 \
  -extfile <(cat <<EOF
[req]
distinguished_name = req_distinguished_name
req_extensions = v3_req
[req_distinguished_name]
[v3_req]
extendedKeyUsage = clientAuth
subjectAltName = @alt_names
[alt_names]
DNS.1 = client.bhukkad.com
EOF
)

# Verify certificates
echo "Verifying certificates..."
openssl verify -CAfile "$CERT_DIR/ca.crt" "$CERT_DIR/server.crt"
openssl verify -CAfile "$CERT_DIR/ca.crt" "$CERT_DIR/client.crt"

echo "Certificates generated successfully in $CERT_DIR"
echo "  CA: $CERT_DIR/ca.crt"
echo "  Server: $CERT_DIR/server.crt (key: $CERT_DIR/server.key)"
echo "  Client: $CERT_DIR/client.crt (key: $CERT_DIR/client.key)"
echo "  CA Key: $CERT_DIR/ca.key"

# Create Kubernetes TLS secrets
echo "Creating Kubernetes TLS secrets..."
kubectl create secret tls bhukkad-tls \
  --cert="$CERT_DIR/server.crt" \
  --key="$CERT_DIR/server.key" \
  --namespace=bhukkad-platform \
  --dry-run=client -o yaml > "$CERT_DIR/bhukkad-tls.yaml"

kubectl create secret tls bhukkad-client-tls \
  --cert="$CERT_DIR/client.crt" \
  --key="$CERT_DIR/client.key" \
  --namespace=bhukkad-platform \
  --dry-run=client -o yaml > "$CERT_DIR/bhukkad-client-tls.yaml"

kubectl create secret generic bhukkad-ca \
  --from-file=ca.crt="$CERT_DIR/ca.crt" \
  --namespace=bhukkad-platform \
  --dry-run=client -o yaml > "$CERT_DIR/bhukkad-ca.yaml"

echo "Kubernetes manifests generated in $CERT_DIR/"
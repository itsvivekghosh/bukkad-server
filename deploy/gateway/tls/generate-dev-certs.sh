#!/usr/bin/env bash
#
# generate-dev-certs.sh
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
# Generates a self-signed TLS certificate/key pair (cert.pem, key.pem) valid
# for local Kong gateway testing.
#
# Usage:
#   ./generate-dev-certs.sh [output_dir] [validity_days]
#
# Defaults: output_dir = current directory, validity_days = 365
#
set -euo pipefail

OUT_DIR="${1:-.}"
DAYS="${2:-365}"
HOSTS_DEFAULT="localhost,app.bhukkad.local"

CERT="${OUT_DIR}/cert.pem"
KEY="${OUT_DIR}/key.pem"
CSR="${OUT_DIR}/dev.csr"
EXT="${OUT_DIR}/dev.ext"

if ! command -v openssl >/dev/null 2>&1; then
  echo "ERROR: openssl is required but was not found on PATH." >&2
  exit 1
fi

mkdir -p "${OUT_DIR}"

echo "Generating self-signed DEV certificate (valid ${DAYS} days)..."
echo "  cert: ${CERT}"
echo "  key : ${KEY}"
echo

# Generate private key (RSA 2048) and self-signed cert with SANs in one step.
openssl req -x509 -nodes -newkey rsa:2048 \
  -keyout "${KEY}" \
  -out "${CERT}" \
  -days "${DAYS}" \
  -subj "/C=IN/ST=KA/L=Bengaluru/O=Bhukkad Dev/OU=Local Dev/CN=${HOSTS_DEFAULT%%,*}" \
  -addext "subjectAltName=DNS:${HOSTS_DEFAULT},DNS:app.bhukkad.in" \
  -addext "basicConstraints=critical,CA:FALSE" \
  -addext "keyUsage=critical,digitalSignature,keyEncipherment" \
  -addext "extendedKeyUsage=serverAuth"

chmod 600 "${KEY}"
chmod 644 "${CERT}"

# Clean up any stray artifacts (defensive; -addext path does not create these).
rm -f "${CSR}" "${EXT}"

echo
echo "Done. Verify with:"
echo "  openssl x509 -in ${CERT} -noout -text | grep -A1 'Subject Alternative Name'"
echo
echo "REMINDER: These certs are for LOCAL DEV ONLY and are self-signed."
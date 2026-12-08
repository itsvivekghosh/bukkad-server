# TLS Termination for the API Gateway (Kong)

This directory documents how to terminate TLS in front of the Bhukkad API
gateway. Two supported topologies are described below. Choose the one that
matches your environment.

- **Kubernetes (Kong Ingress Controller / Kong Gateway)** — terminate TLS at
  Kong using a Kubernetes `Secret` of type `kubernetes.io/tls`.
- **AWS ALB in front of Kong** — terminate TLS at the ALB and forward plain
  HTTP to Kong on the internal service port.

Both require a certificate/key pair named `cert.pem` and `key.pem`.

> TLS 1.3 is the minimum accepted protocol version. TLS 1.0/1.1 must be
> disabled. Prefer the `TLS_AES_128_GCM_SHA256` / `TLS_AES_256_GCM_SHA384`
> cipher suites offered by OpenSSL 1.1.1+ and ALB/Security Policy
> `ELBSecurityPolicy-TLS13-1-2-2021-06`.

---

## 1. Provision the certificate

For real environments use a managed CA (e.g. AWS ACM, cert-manager with
Let's Encrypt, or your corporate PKI). For **local development only**, use the
self-signed helper in this directory:

```sh
./generate-dev-certs.sh
```

This produces `cert.pem` and `key.pem` in the current directory. These are
self-signed and MUST NOT be used in staging or production.

---

## 2. Kubernetes: store the cert as a TLS Secret

Create the secret in the same namespace as Kong (e.g. `bhukkad`):

```sh
kubectl create secret tls bhukkad-gateway-tls \
  --cert=cert.pem \
  --key=key.pem \
  -n bhukkad
```

Verify:

```sh
kubectl get secret bhukkad-gateway-tls -n bhukkad -o jsonpath='{.type}'
# -> kubernetes.io/tls
```

### 2a. Kong Ingress Controller (recommended)

Reference the secret from the Kong `tls` section (either via the
`KongProxy`/`KongIngress` TLS secret or an Ingress `tls:` block):

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: bhukkad-gateway
  namespace: bhukkad
  annotations:
    konghq.com/protocols: https
spec:
  ingressClassName: kong
  tls:
    - hosts:
        - app.bhukkad.in
      secretName: bhukkad-gateway-tls
  rules:
    - host: app.bhukkad.in
      http:
        paths:
          - path: /api/v1
            pathType: Prefix
            backend:
              service:
                name: kong-proxy
                port:
                  number: 443
```

### 2b. Kong Gateway (declarative / DB-less)

Mount the secret as a volume and point Kong at it. Example `values.yaml`
snippet for the Kong Helm chart:

```yaml
tls:
  enabled: true
  servicePort: 8443
  containerPort: 8443
  secretName: bhukkad-gateway-tls
```

Or mount manually and set the Kong environment variables:

```yaml
env:
  KONG_SSL_CERT: /etc/kong/tls/cert.pem
  KONG_SSL_CERT_KEY: /etc/kong/tls/key.pem
  KONG_SSL_PROTOCOLS: TLSv1.2 TLSv1.3
  KONG_SSL_CIPHER_SUITE: modern
volumeMounts:
  - name: tls
    mountPath: /etc/kong/tls
    readOnly: true
volumes:
  - name: tls
    secret:
      secretName: bhukkad-gateway-tls
```

---

## 3. AWS ALB: terminate TLS 1.3 at the load balancer

When an ALB fronts Kong, the ALB terminates TLS and forwards HTTP to Kong's
internal listener (e.g. `http://kong-proxy:8000`).

1. Import/issue the certificate in ACM (region must match the ALB).
2. Create an HTTPS listener (443) with a TLS 1.3 security policy:

   ```sh
   aws elbv2 create-listener \
     --load-balancer-arn "$ALB_ARN" \
     --protocol HTTPS --port 443 \
     --certificates CertificateArn="$CERT_ARN" \
     --ssl-policy ELBSecurityPolicy-TLS13-1-2-2021-06
   ```

3. Forward to the Kong target group on the plain-HTTP port.
4. Enforce HTTP→HTTPS redirect with a redirect rule on port 80.

The ALB security policy `ELBSecurityPolicy-TLS13-1-2-2021-06` enforces TLS 1.3
(and permits TLS 1.2). Adjust to `...-TLS13-1-2-Res-2021-06` if you must
restrict renegotiation.

---

## 4. Verification

```sh
# Confirm negotiated protocol and cipher (expect TLSv1.3)
openssl s_client -connect app.bhukkad.in:443 -servername app.bhukkad.in </dev/null 2>/dev/null \
  | grep -E "Protocol|Cipher"

# Confirm TLS 1.0/1.1 are refused
openssl s_client -connect app.bhukkad.in:443 -tls1 </dev/null 2>&1 | grep -i "handshake failure"
```

---

## Files

- `generate-dev-certs.sh` — **LOCAL DEV ONLY** self-signed cert generator.
- `README.md` — this document.
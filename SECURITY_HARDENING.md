# Security Hardening Checklist — BHUKKAD Go Fiber Services

## ✅ Already Implemented

### Authentication & Authorization
- [x] JWT HMAC (HS256) token validation on all protected routes
- [x] JWT RSA (RS256) support via JWT_PUBLIC_KEY
- [x] Role-based access control (RBAC) via `authz` package
- [x] Resource ownership checks via `ResourceOwnershipPolicy`
- [x] Account lockout after N failed login attempts (Lua script)
- [x] Refresh token rotation and revocation
- [x] TOTP 2FA enrollment and verification

### Input Validation
- [x] Request body validation via Fiber's built-in validation
- [x] SQL injection prevention via parameterized queries
- [x] XSS prevention via proper output encoding

### Transport Security
- [x] CORS configuration with origin validation
- [x] Secure cookie flags (HttpOnly, Secure, SameSite)
- [x] Transport header hygiene (strip untrusted headers)

### Rate Limiting
- [x] Redis-backed sliding window rate limiting (gateway)
- [x] Login lockout via Lua script (identity)
- [x] Request size limits (413 Request Entity Too Large)

### Secrets Management
- [x] JWT_SECRET from environment variable
- [x] Database credentials from environment
- [x] No hardcoded secrets in code
- [x] AWS Secrets Manager integration (platform-lib)

### Monitoring & Auditing
- [x] Immutable audit log (`audit_events` table)
- [x] Fraud detection and scoring
- [x] Prometheus metrics on all services
- [x] Structured logging with request IDs

## 🔒 Production Recommendations

### Network Security
- [ ] TLS termination at load balancer / API gateway
- [ ] Network policies (Kubernetes) or security groups (AWS)
- [ ] Private subnets for databases and Redis
- [ ] WAF (Web Application Firewall) in front of gateway

### Secrets Management
- [ ] Use AWS Secrets Manager / HashiCorp Vault for production secrets
- [ ] Rotate JWT secrets every 90 days
- [ ] Use separate secrets per environment (dev/staging/prod)

### Database Security
- [ ] Enable SSL/TLS for PostgreSQL connections
- [ ] Use least-privilege DB users per service
- [ ] Enable pgAudit for compliance
- [ ] Regular security patching

### Container Security
- [ ] Run containers as non-root user
- [ ] Use distroless or minimal base images
- [ ] Scan images for vulnerabilities (Trivy/Snyk)
- [ ] Enable Docker Content Trust

### API Security
- [ ] API versioning with deprecation headers
- [ ] Request schema validation (OpenAPI)
- [ ] Response field filtering (prevent data leakage)
- [ ] API key rotation for service-to-service auth
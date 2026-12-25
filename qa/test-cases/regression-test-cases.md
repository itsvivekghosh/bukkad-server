# Bhukkad Backend API — Regression Test Cases

**Date:** 2026-12-24

---

## Regression Tests for Fixed Bugs

| Bug ID | Severity | Test Case | Test Scenario | Expected Result | Automated |
|---|---|---|---|---|---|
| DOCKER-001 | P0 | Docker postgres startup | `docker compose up -d postgres` | postgres healthy | Manual |
| DOCKER-002 | P0 | All services startup | `docker compose up -d` | All 4 services stay running | Manual |
| DOCKER-006 | P0 | Identity stays running | Identity container stays up 5+ min | No crash | Manual |
| IDENTITY-001 | P2 | Profile returns correct id | GET /api/v1/customers/me/profile | `"id":"<uuid>"` (not 0) | Go test |
| IDENTITY-002 | P1 | Refresh token works | Login → refresh → new access token | HTTP 200 with new token | Go test |
| AUTH-001 | P2 | /api/v1/auth/* routes | POST /api/v1/auth/login | 401/201 (not 404) | Go test |
| AUTH-002 | P3 | Encryption key endpoint | GET /auth/encryption-key | 200 with public key | Go test |

---

## Regression Tests for Open Bugs (To Be Created After Fixes)

| Issue ID | Severity | Test Case Needed |
|---|---|---|
| COMMERCE-003 | P0 | Verify carts and orders tables exist after migration |
| COMMERCE-001 | P2 | Cart create with customer_id + restaurant_id → 201 |
| COMMERCE-002 | P2 | UUID-to-int64 customer ID mapping works |
| GATEWAY-001 | P2 | Gateway proxies to catalog → 200 |

---

## Test Execution Commands

```bash
# Identity service tests (all fixed bugs covered)
cd /Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server
JWT_PRIVATE_KEY="$(cat /tmp/jwt_private.pem)" go test ./services/identity/...

# Auth service tests
JWT_PRIVATE_KEY="$(cat /tmp/jwt_private.pem)" go test ./services/auth/...

# E2E offline tests
cd tests/e2e && GOWORK=off go test ./...

# E2E live tests (requires running services)
cd tests/e2e && BHUKKAD_E2E_LIVE=1 GOWORK=off go test -run TestLive -v
```

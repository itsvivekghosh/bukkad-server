# Bhukkad Backend API — Regression Pending

**Date:** 2026-12-24

---

## Regression Tests Required After Fixes

| Bug ID | Fix | Regression Tests Required |
|---|---|---|
| DOCKER-001 | Postgres tmpfs/min_wal_size | All services start, database connections work |
| DOCKER-002 | JWT_PRIVATE_KEY in compose | All 4 services start and stay running |
| DOCKER-006 | Identity crash in Docker | Identity stays up 5+ min, all identity endpoints pass |
| IDENTITY-001 | Profile id: 0 | GET /customers/me/profile returns correct id |
| IDENTITY-002 | Refresh token invalid | Login → refresh → new access token (200) |
| AUTH-001 | /api/v1/auth/* routes | POST /api/v1/auth/login/register works (not 404) |
| AUTH-002 | /auth/encryption-key 404 | GET /auth/encryption-key returns 200 |

## Automated Regression Tests to Create

| Test File | Description |
|---|---|
| tests/api/auth/register.test.js | Valid, duplicate, invalid email, weak password |
| tests/api/auth/login.test.js | Valid, invalid creds, missing fields |
| tests/api/auth/refresh.test.js | Valid refresh, expired, missing token |
| tests/api/customers/profile.test.js | Auth, no auth, invalid token |
| tests/api/auth/encryption-key.test.js | GET returns key data |
| tests/integration/docker-startup.test.sh | All services start and stay healthy |
| tests/e2e/customer-order.test.js | Full order journey |

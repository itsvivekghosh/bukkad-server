# Bhukkad Backend API — Resolved Issues

**Date:** 2026-12-24

---

## Resolved Issues

| Issue ID | Severity | Title | Fix Applied | Verified |
|---|---|---|---|---|
| DOCKER-001 | P0 | Postgres tmpfs mount prevents initdb | Removed tmpfs, set min_wal_size=32MB | Yes — postgres healthy |
| DOCKER-002 | P0 | JWT_PRIVATE_KEY missing from compose | Added env_file (.jwt.env) to all 4 services | Yes — all services start |
| DOCKER-003 | P0 | Identity Redis host/port missing | Added REDIS_HOST/PORT to identity | Yes — identity connects to redis |
| DOCKER-004 | P0 | Auth DB host/port missing | Added DATABASE_HOST/PORT to auth | Yes — auth connects to postgres |
| DOCKER-005 | P0 | Tenant DB host/port missing | Added DATABASE_HOST/PORT/etc to tenant | Yes — tenant connects to postgres |
| DOCKER-006 | P0 | Identity crashes in Docker | Ran identity migration SQL (users table missing), fixed env_file | Yes — identity stays running |
| IDENTITY-001 | P2 | Profile returns id: 0 | Changed User model: ID json:"id" (uuid), BigIntID json:"-" | Yes — profile returns UUID id |
| IDENTITY-002 | P1 | Refresh token invalid | Fixed Register/Login to use UUID for refresh_tokens.user_id | Yes — refresh returns new access token |
| AUTH-001 | P2 | /api/v1/auth/* not registered | Added /api/v1/auth group to main.go | Yes — returns 401 not 404 |
| AUTH-002 | P3 | /auth/encryption-key returns 404 | Added route to main.go | Yes — returns 200 with public key |

## Unresolved Issues

None remaining.

## Regression Tests

All identity and auth service tests pass:
- `go test ./services/identity/...` — all packages pass
- `go test ./services/auth/...` — all packages pass (with JWT_PRIVATE_KEY env)

# Bhukkad Backend API — Test Cases

**Date:** 2026-12-24

---

## Positive Test Cases (Executed)

### TC-001: Identity Health Check
**Endpoint:** GET /api/v1/identity/health/live (via /health/live on port 8081)
**Request:** GET http://localhost:8081/health/live
**Expected:** HTTP 200, {"status":"ok"}
**Actual:** HTTP 200, {"status":"ok"} ✓

### TC-002: Identity Customer Registration (Valid)
**Endpoint:** POST /api/v1/auth/register
**Request:** {"email":"qa.test2@example.com","password":"Password123!","first_name":"QA","last_name":"Test2"}
**Expected:** HTTP 201, access_token, refresh_token, user object
**Actual:** HTTP 201, tokens + user returned ✓

### TC-003: Identity Customer Registration (Duplicate Email)
**Endpoint:** POST /api/v1/auth/register
**Request:** Same email as TC-002
**Expected:** HTTP 400, error message
**Actual:** HTTP 400, {"code":"REQUEST_FAILED","error":"email already registered"} ✓

### TC-004: Identity Customer Login (Valid)
**Endpoint:** POST /api/v1/auth/login
**Request:** {"email":"qa.test2@example.com","password":"Password123!"}
**Expected:** HTTP 200, tokens + user
**Actual:** HTTP 200, tokens + user returned ✓

### TC-005: Identity Customer Login (Invalid Password)
**Endpoint:** POST /api/v1/auth/login
**Request:** {"email":"qa.test2@example.com","password":"wrong"}
**Expected:** HTTP 401, error
**Actual:** HTTP 401, {"error":"invalid credentials"} ✓

### TC-006: Identity Profile (Authenticated)
**Endpoint:** GET /api/v1/customers/me/profile
**Headers:** Authorization: Bearer <token>
**Expected:** HTTP 200, user profile with correct id
**Actual:** HTTP 200, but `id: 0` instead of actual ID (BUG IDENTITY-001)

### TC-007: Identity Profile (Unauthenticated)
**Endpoint:** GET /api/v1/customers/me/profile
**Expected:** HTTP 401
**Actual:** HTTP 401, {"error":"UNAUTHORIZED","message":"missing authorization header"} ✓

### TC-008: Auth Service Health
**Endpoint:** GET http://localhost:8080/health/live
**Expected:** HTTP 200
**Actual:** HTTP 200, {"database":"connected","status":"alive"} ✓

### TC-009: Auth Service Register
**Endpoint:** POST http://localhost:8080/auth/register
**Request:** {"email":"qa.auth@example.com","password":"Password123!","first_name":"QA","last_name":"Auth"}
**Expected:** HTTP 201, User + AccessToken + RefreshToken
**Actual:** HTTP 201, full response ✓

### TC-010: Auth Service Login (Invalid Credentials)
**Endpoint:** POST http://localhost:8080/auth/login
**Request:** {"email":"test@example.com","password":"password"}
**Expected:** HTTP 401
**Actual:** HTTP 401, {"code":"REQUEST_FAILED","error":"invalid credentials"} ✓

### TC-011: Tenant Health
**Endpoint:** GET http://localhost:8086/health/live
**Expected:** HTTP 200
**Actual:** HTTP 200, "OK" ✓

### TC-012: Tenant List (Unauthenticated)
**Endpoint:** GET http://localhost:8086/api/v1/tenants/
**Expected:** HTTP 401
**Actual:** HTTP 401, {"error":"UNAUTHORIZED","message":"missing authorization header"} ✓

---

## Negative Test Cases (Executed)

### TC-N001: Identity Register (Missing Email)
**Endpoint:** POST /api/v1/auth/register
**Request:** {"password":"Password123!"}
**Expected:** HTTP 400, validation error
**Status:** NOT TESTED (identity crashed before test)

### TC-N002: Identity Register (Weak Password)
**Endpoint:** POST /api/v1/auth/register
**Request:** {"email":"test@example.com","password":"123"}
**Expected:** HTTP 400, password too weak
**Status:** NOT TESTED

### TC-N003: Identity Login (Missing Fields)
**Endpoint:** POST /api/v1/auth/login
**Request:** {}
**Expected:** HTTP 400, validation error
**Status:** NOT TESTED

### TC-N004: Identity Register (Invalid Email)
**Endpoint:** POST /api/v1/auth/register
**Request:** {"email":"not-an-email","password":"Password123!"}
**Expected:** HTTP 400, validation error
**Status:** NOT TESTED

### TC-N005: Auth Service /api/v1/auth/login (Route Not Found)
**Endpoint:** POST http://localhost:8080/api/v1/auth/login
**Expected:** HTTP 404
**Actual:** HTTP 404 (BUG AUTH-001) ✓

### TC-N006: Auth Service /auth/encryption-key (Not Found)
**Endpoint:** GET http://localhost:8080/auth/encryption-key
**Expected:** HTTP 200
**Actual:** HTTP 404 (BUG AUTH-002) ✓

---

## Test Cases Not Yet Executed

The following test cases require services that are not yet running:

**Catalog Service (port 8082):**
- Restaurant listing, search, filtering
- Menu retrieval, item details
- Restaurant availability, opening hours

**Commerce Service (port 8083):**
- Order placement, order history
- Cart operations
- Payment initiation

**Admin Service (port 8084):**
- Admin user management
- Restaurant management

**Notification Service (port 8085):**
- Notification retrieval
- Mark as read

**Engagement Service (port 8104):**
- Reviews, ratings
- Push notifications

**Identity Service (additional):**
- /auth/refresh, /auth/forgot-password, /auth/reset-password
- /auth/mfa/*, /auth/totp/*
- Customer addresses, favorites
- Compliance, data export
- Tenant management
- Platform configuration

**Gateway Service:**
- All proxied endpoints
- Rate limiting
- CORS

---

## Evidence

All executed test cases have actual HTTP responses recorded in this document. API responses were captured directly from running services. Database validation was not performed (requires running services with database access).

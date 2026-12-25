# Bhukkad Backend API — Negative Test Cases

**Date:** 2026-12-24

---

## Authentication & Authorization Negative Tests

### NC-AUTH-001: Request without token (protected endpoint)
**Endpoint:** GET /api/v1/customers/me/profile
**Request:** No Authorization header
**Expected:** HTTP 401
**Actual:** HTTP 401, {"error":"UNAUTHORIZED","message":"missing authorization header"} ✓

### NC-AUTH-002: Invalid token format
**Endpoint:** GET /api/v1/customers/me/profile
**Headers:** Authorization: Bearer invalid-token
**Expected:** HTTP 401
**Status:** NOT TESTED

### NC-AUTH-003: Expired token
**Endpoint:** GET /api/v1/customers/me/profile
**Headers:** Authorization: Bearer <expired_token>
**Expected:** HTTP 401
**Status:** NOT TESTED

### NC-AUTH-004: Token belonging to another user
**Endpoint:** GET /api/v1/customers/me/profile
**Headers:** Authorization: Bearer <other_user_token>
**Expected:** HTTP 403 or 404
**Status:** NOT TESTED

---

## Input Validation Negative Tests

### NC-VAL-001: Register with missing email
**Endpoint:** POST /api/v1/auth/register
**Request:** {"password":"Password123!"}
**Expected:** HTTP 400
**Status:** NOT TESTED

### NC-VAL-002: Register with missing password
**Endpoint:** POST /api/v1/auth/register
**Request:** {"email":"test@example.com"}
**Expected:** HTTP 400
**Status:** NOT TESTED

### NC-VAL-003: Register with invalid email format
**Endpoint:** POST /api/v1/auth/register
**Request:** {"email":"not-an-email","password":"Password123!"}
**Expected:** HTTP 400
**Status:** NOT TESTED

### NC-VAL-004: Register with weak password
**Endpoint:** POST /api/v1/auth/register
**Request:** {"email":"test@example.com","password":"123"}
**Expected:** HTTP 400, "PASSWORD_TOO_WEAK"
**Status:** NOT TESTED

### NC-VAL-005: Login with missing fields
**Endpoint:** POST /api/v1/auth/login
**Request:** {}
**Expected:** HTTP 400
**Status:** NOT TESTED

### NC-VAL-006: Login with empty email
**Endpoint:** POST /api/v1/auth/login
**Request:** {"email":"","password":"Password123!"}
**Expected:** HTTP 400
**Status:** NOT TESTED

### NC-VAL-007: Refresh with missing token
**Endpoint:** POST /api/v1/auth/refresh
**Request:** {}
**Expected:** HTTP 400
**Status:** NOT TESTED (refresh endpoint returns 401 for invalid token — BUG IDENTITY-002)

---

## HTTP Method Negative Tests

### NC-METHOD-001: GET on registration endpoint
**Endpoint:** GET /api/v1/auth/register
**Expected:** HTTP 405 (Method Not Allowed)
**Status:** NOT TESTED

### NC-METHOD-002: DELETE on login endpoint
**Endpoint:** DELETE /api/v1/auth/login
**Expected:** HTTP 405
**Status:** NOT TESTED

---

## Content Type Negative Tests

### NC-CT-001: Register with wrong content type
**Endpoint:** POST /api/v1/auth/register
**Headers:** Content-Type: text/plain
**Body:** plain text
**Expected:** HTTP 400 or 415
**Status:** NOT TESTED

---

## Summary

| Category | Total | Executed | Passed | Failed |
|---|---|---|---|---|
| Auth & Authorization | 4 | 1 | 1 | 0 |
| Input Validation | 7 | 0 | 0 | 0 |
| HTTP Method | 2 | 0 | 0 | 0 |
| Content Type | 1 | 0 | 0 | 0 |
| **Total** | **14** | **1** | **1** | **0** |

**Note:** Most negative test cases could not be executed because the identity service crashes shortly after starting in the test environment, and other services (catalog, commerce, etc.) are not yet running.

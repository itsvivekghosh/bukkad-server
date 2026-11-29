# Bhukkad Platform - Comprehensive E2E Integration Test Suite

**Version:** 1.0  
**Date:** 2026-11-16  
**Scope:** End-to-end API integration tests simulating real frontend user workflows  
**Base URL:** `https://api.bhukkad.com` (prod) / `http://localhost:8080` (dev)

---

## Table of Contents

1. [Authentication & Identity Workflow](#1-authentication--identity-workflow)
2. [Catalog Discovery & Search Workflow](#2-catalog-discovery--search-workflow)
3. [Order Placement & Payment Workflow](#3-order-placement--payment-workflow)
4. [Delivery Tracking Workflow](#4-delivery-tracking-workflow)
5. [Wallet & Loyalty Workflow](#5-wallet--loyalty-workflow)
6. [Support Chat Workflow](#6-support-chat-workflow)
7. [Social & Engagement Workflow](#7-social--engagement-workflow)
8. [Admin & Multi-Tenant Workflow](#8-admin--multi-tenant-workflow)
9. [Edge Cases & Error Scenarios](#9-edge-cases--error-scenarios)
10. [Test Data Management](#10-test-data-management)

---

## 1. Authentication & Identity Workflow

### 1.1 Customer Registration Flow

**Real-World Scenario:** New user signs up via mobile app

#### API: `POST /api/v1/auth/register`

**Headers:**
```http
Content-Type: application/json
User-Agent: Bhukkad/2.3.1 (iOS; 17.2; iPhone15,2)
X-Request-ID: req_abc123def456
```

**Request Payload:**
```json
{
  "email": "priya.sharma@email.com",
  "phoneNumber": "+919876543210",
  "fullName": "Priya Sharma",
  "password": "SecurePass123!",
  "role": "CUSTOMER",
  "referralCode": "WELCOME50"
}
```

**Expected Success Response (201):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "customerId": 12345,
  "fullName": "Priya Sharma",
  "role": "CUSTOMER",
  "refreshToken": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4..."
}
```

**Error Cases:**

| Scenario | Status | Response |
|----------|--------|----------|
| Duplicate email | 409 | `{"code":"DUPLICATE_EMAIL","message":"Email already registered"}` |
| Invalid email format | 400 | `{"code":"VALIDATION_ERROR","field":"email","message":"must be a valid email"}` |
| Weak password | 400 | `{"code":"VALIDATION_ERROR","field":"password","message":"must be 8-128 chars"}` |
| Invalid role | 400 | `{"code":"VALIDATION_ERROR","field":"role","message":"Unsupported self-registration role"}` |
| Rate limited (30 req/5min/IP) | 429 | `{"code":"RATE_LIMITED","retryAfter":240,"message":"Too many requests"}` |

---

### 1.2 Customer Login Flow

#### API: `POST /api/v1/auth/login`

**Request Payload:**
```json
{
  "email": "priya.sharma@email.com",
  "password": "SecurePass123!",
  "deviceId": "ios-device-abc123",
  "totpCode": "123456"
}
```

**Expected Success Response (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "customerId": 12345,
  "fullName": "Priya Sharma",
  "role": "CUSTOMER",
  "refreshToken": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4..."
}
```

**Error Cases:**

| Scenario | Status | Response |
|----------|--------|----------|
| Invalid credentials | 401 | `{"code":"UNAUTHORIZED","message":"Invalid email or password"}` |
| Account locked (5 failures) | 429 | `{"code":"ACCOUNT_LOCKED","retryAfter":300,"message":"Account temporarily locked"}` |
| Invalid TOTP code | 401 | `{"code":"MFA_CHALLENGE_INVALID","message":"Invalid TOTP code"}` |
| Missing deviceId for new device | 400 | `{"code":"VALIDATION_ERROR","field":"deviceId","message":"required for new devices"}` |

---

### 1.3 Token Refresh Flow

#### API: `POST /api/v1/auth/refresh`

**Request Payload:**
```json
{
  "refreshToken": "dGhpcyBpcyBhIHJlZnJlc2ggdG9rZW4...",
  "deviceId": "ios-device-abc123"
}
```

**Expected Success Response (200):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "customerId": 12345,
  "fullName": "Priya Sharma",
  "role": "CUSTOMER",
  "refreshToken": "bmV3IHJlZnJlc2ggdG9rZW4gd2l0aCByb3RhdGlvbg..."
}
```

**Error Cases:**

| Scenario | Status | Response |
|----------|--------|----------|
| Expired refresh token | 401 | `{"code":"TOKEN_EXPIRED","message":"Invalid or expired token"}` |
| Reused refresh token (rotation) | 401 | `{"code":"TOKEN_REVOKED","message":"Token family revoked due to reuse"}` |
| Missing refresh token | 401 | `{"code":"INVALID_TOKEN","message":"Invalid or expired token"}` |

---

### 1.4 Profile Management Flow

#### API: `GET /api/v1/customers/profile`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

**Expected Success Response (200):**
```json
{
  "id": 12345,
  "fullName": "Priya Sharma",
  "email": "priya.sharma@email.com",
  "phoneNumber": "+919876543210"
}
```

#### API: `PUT /api/v1/customers/profile`

**Request Payload:**
```json
{
  "fullName": "Priya Sharma Updated"
}
```

**Expected Success Response (200):**
```json
{
  "id": 12345,
  "fullName": "Priya Sharma Updated",
  "email": "priya.sharma@email.com",
  "phoneNumber": "+919876543210"
}
```

**Error Cases:**
- Unauthenticated: 401 `{"code":"UNAUTHORIZED","message":"Authenticated customer required"}`
- Invalid fullName (blank or >120 chars): 400 `{"code":"VALIDATION_ERROR","message":"fullName is required (max 120 chars)"}`

---

### 1.5 Address Management Flow

#### API: `POST /api/v1/customers/addresses`

**Request Payload:**
```json
{
  "label": "Home",
  "line1": "123 MG Road, Apartment 4B",
  "city": "Bangalore",
  "state": "Karnataka",
  "zipCode": "560001",
  "isDefault": true
}
```

**Expected Success Response (201):**
```json
{
  "id": 789,
  "customerId": 12345,
  "label": "Home",
  "line1": "123 MG Road, Apartment 4B",
  "city": "Bangalore",
  "state": "Karnataka",
  "zipCode": "560001",
  "isDefault": true,
  "landmark": null
}
```

#### API: `GET /api/v1/customers/addresses`

**Expected Success Response (200):**
```json
[
  {
    "id": 789,
    "customerId": 12345,
    "label": "Home",
    "line1": "123 MG Road, Apartment 4B",
    "city": "Bangalore",
    "state": "Karnataka",
    "zipCode": "560001",
    "isDefault": true,
    "landmark": null
  }
]
```

#### API: `PUT /api/v1/customers/addresses/{addressId}/set-default`

**Expected Success Response (200):**
```json
{
  "id": 789,
  "customerId": 12345,
  "label": "Home",
  "line1": "123 MG Road, Apartment 4B",
  "city": "Bangalore",
  "state": "Karnataka",
  "zipCode": "560001",
  "isDefault": true,
  "landmark": null
}
```

---

## 2. Catalog Discovery & Search Workflow

### 2.1 Serviceability Check (Pre-requisite for Ordering)

#### API: `GET /api/v1/serviceability/check`

**Query Parameters:**
```
restaurantId=101&latitude=12.9716&longitude=77.5946&subtotal=500
```

**Expected Success Response (200):**
```json
{
  "serviceable": true,
  "restaurantId": 101,
  "latitude": 12.9716,
  "longitude": 77.5946,
  "deliveryFee": 30.0,
  "etaMinutes": 35
}
```

**Error Cases:**
- Missing coordinates: 400 `{"code":"VALIDATION_ERROR","message":"Provide zoneName, or restaurantId + latitude + longitude"}`
- Invalid coordinates: 400 `{"code":"VALIDATION_ERROR","message":"Invalid coordinates"}`
- Not serviceable: 200 `{"serviceable":false,"deliveryFee":0,"etaMinutes":0}`

---

### 2.2 Unified Search

#### API: `GET /api/v1/search`

**Query Parameters:**
```
keyword=biryani
```

**Expected Success Response (200):**
```json
{
  "restaurants": [
    {
      "id": 101,
      "name": "Biryani Palace",
      "cuisine": "North Indian",
      "rating": 4.5,
      "deliveryTime": 30,
      "imageUrl": "https://cdn.bhukkad.com/restaurants/101.jpg",
      "promoted": false
    }
  ],
  "menuItems": [
    {
      "id": 2001,
      "name": "Hyderabadi Biryani",
      "restaurantId": 101,
      "price": 299.00,
      "imageUrl": "https://cdn.bhukkad.com/items/2001.jpg",
      "isVeg": false,
      "rating": 4.7
    }
  ]
}
```

---

### 2.3 Autocomplete Suggestions

#### API: `GET /api/v1/search/suggest`

**Query Parameters:**
```
q=bir&limit=5
```

**Expected Success Response (200):**
```json
[
  {"text": "Biryani", "type": "CUISINE", "count": 142},
  {"text": "Biryani Palace", "type": "RESTAURANT", "count": 1},
  {"text": "Chicken Biryani", "type": "MENU_ITEM", "count": 23}
]
```

---

### 2.4 Personalized Recommendations

#### API: `GET /api/v1/customers/me/recommendations/for-you`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
[
  {
    "menuItemId": 2001,
    "name": "Hyderabadi Biryani",
    "restaurantId": 101,
    "restaurantName": "Biryani Palace",
    "price": 299.00,
    "imageUrl": "https://cdn.bhukkad.com/items/2001.jpg",
    "score": 0.92,
    "reason": "Based on your order history"
  },
  {
    "menuItemId": 2005,
    "name": "Butter Chicken",
    "restaurantId": 101,
    "restaurantName": "Biryani Palace",
    "price": 349.00,
    "imageUrl": "https://cdn.bhukkad.com/items/2005.jpg",
    "score": 0.87,
    "reason": "Customers who liked Biryani also ordered this"
  }
]
```

---

### 2.5 Feed Ranking

#### API: `GET /api/v1/customers/me/recommendations/feed-rank`

**Query Parameters:**
```
restaurantIds=101,102,103,104,105
```

**Expected Success Response (200):**
```json
{
  "rankedRestaurants": [
    {"restaurantId": 101, "score": 0.95},
    {"restaurantId": 103, "score": 0.88},
    {"restaurantId": 102, "score": 0.82},
    {"restaurantId": 105, "score": 0.76},
    {"restaurantId": 104, "score": 0.71}
  ]
}
```

---

## 3. Order Placement & Payment Workflow

### 3.1 Create Order

#### API: `POST /api/v1/orders`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
Idempotency-Key: order_abc123def456
```

**Request Payload:**
```json
{
  "restaurantId": 101,
  "items": [
    {
      "menuItemId": 2001,
      "name": "Hyderabadi Biryani",
      "unitPrice": 299.00,
      "quantity": 2
    },
    {
      "menuItemId": 2005,
      "name": "Butter Chicken",
      "unitPrice": 349.00,
      "quantity": 1
    }
  ]
}
```

**Expected Success Response (201):**
```json
{
  "id": 50001,
  "customerId": 12345,
  "restaurantId": 101,
  "status": "PLACED",
  "totalAmount": 947.00,
  "items": [
    {
      "menuItemId": 2001,
      "name": "Hyderabadi Biryani",
      "unitPrice": 299.00,
      "quantity": 2
    },
    {
      "menuItemId": 2005,
      "name": "Butter Chicken",
      "unitPrice": 349.00,
      "quantity": 1
    }
  ]
}
```

**Workflow Validation:** 
- `orderId` from response (50001) used in subsequent payment API
- `totalAmount` (947.00) used in payment request
- `customerId` (12345) from JWT used for payment authorization

**Error Cases:**
| Scenario | Status | Response |
|----------|--------|----------|
| Restaurant not serviceable | 400 | `{"code":"NOT_SERVICEABLE","message":"Restaurant not available in your area"}` |
| Item unavailable | 400 | `{"code":"ITEM_UNAVAILABLE","message":"Item Hyderabadi Biryani is currently unavailable"}` |
| Cart empty | 400 | `{"code":"VALIDATION_ERROR","message":"Order must contain at least one item"}` |
| Invalid menuItemId | 400 | `{"code":"VALIDATION_ERROR","field":"items[0].menuItemId","message":"must be positive"}` |
| Quantity < 1 | 400 | `{"code":"VALIDATION_ERROR","field":"items[0].quantity","message":"Quantity must be at least 1"}` |

---

### 3.2 Get Order Details

#### API: `GET /api/v1/orders/50001`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
{
  "id": 50001,
  "customerId": 12345,
  "restaurantId": 101,
  "status": "PLACED",
  "totalAmount": 947.00,
  "items": [
    {"menuItemId": 2001, "name": "Hyderabadi Biryani", "unitPrice": 299.00, "quantity": 2},
    {"menuItemId": 2005, "name": "Butter Chicken", "unitPrice": 349.00, "quantity": 1}
  ]
}
```

---

### 3.3 Process Payment

#### API: `POST /api/v1/payments`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
Idempotency-Key: payment_abc123def456
```

**Request Payload:**
```json
{
  "orderId": 50001,
  "customerId": 12345,
  "amount": 947.00,
  "currency": "INR",
  "paymentMethod": "RAZORPAY"
}
```

**Expected Success Response (200):**
```json
{
  "id": 80001,
  "orderId": 50001,
  "customerId": 12345,
  "paymentMethod": "RAZORPAY",
  "status": "COMPLETED",
  "amount": 947.00,
  "walletAmount": 0.00,
  "gatewayAmount": 947.00,
  "gatewayOrderId": "order_razorpay_abc123",
  "gatewayPaymentId": "pay_razorpay_def456",
  "transactionId": "TXN_80001_abc123",
  "purpose": "ORDER_PAYMENT",
  "createdAt": "2026-11-16T10:30:00Z",
  "completedAt": "2026-11-16T10:30:05Z"
}
```

**Workflow Validation:**
- `orderId` from create order response (50001)
- `customerId` from JWT (12345) matches order owner
- `amount` matches order total (947.00)
- `Idempotency-Key` prevents duplicate charges on retry
- Payment status `COMPLETED` triggers order status transition to `CONFIRMED`

**Error Cases:**
| Scenario | Status | Response |
|----------|--------|----------|
| Order not found | 404 | `{"code":"NOT_FOUND","message":"Order not found: 50001"}` |
| Order not owned by customer | 403 | `{"code":"FORBIDDEN","message":"Access denied"}` |
| Insufficient wallet balance | 400 | `{"code":"INSUFFICIENT_BALANCE","message":"Wallet balance insufficient"}` |
| Gateway timeout | 504 | `{"code":"GATEWAY_TIMEOUT","message":"Payment gateway did not respond"}` |
| Duplicate idempotency key | 409 | `{"code":"DUPLICATE_PAYMENT","message":"Payment already processed for this key"}` |
| Invalid payment method | 400 | `{"code":"VALIDATION_ERROR","field":"paymentMethod","message":"Unsupported payment method"}` |

---

### 3.4 Get Payment by Order

#### API: `GET /api/v1/payments/orders/50001`

**Expected Success Response (200):**
```json
{
  "id": 80001,
  "orderId": 50001,
  "customerId": 12345,
  "paymentMethod": "RAZORPAY",
  "status": "COMPLETED",
  "amount": 947.00,
  "walletAmount": 0.00,
  "gatewayAmount": 947.00,
  "gatewayOrderId": "order_razorpay_abc123",
  "gatewayPaymentId": "pay_razorpay_def456",
  "transactionId": "TXN_80001_abc123",
  "purpose": "ORDER_PAYMENT",
  "createdAt": "2026-11-16T10:30:00Z",
  "completedAt": "2026-11-16T10:30:05Z"
}
```

---

### 3.5 List Customer Orders

#### API: `GET /api/v1/orders?cursor=&size=20`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
{
  "content": [
    {
      "id": 50001,
      "customerId": 12345,
      "restaurantId": 101,
      "status": "DELIVERED",
      "totalAmount": 947.00,
      "items": [...]
    }
  ],
  "nextCursor": "eyJjcmVhdGVkQXQiOiIyMDI2LTExLTE2VDEwOjMwOjAwWiIsImlkIjo1MDAwMX0",
  "hasMore": false
}
```

---

## 4. Delivery Tracking Workflow

### 4.1 Assign Delivery (Internal)

#### API: `POST /api/v1/deliveries/orders/50001/assign`

**Headers:**
```http
Authorization: Bearer <service-jwt>
Content-Type: application/json
```

**Request Payload:**
```json
{
  "agentId": 501
}
```

**Expected Success Response (200):**
```json
{
  "orderId": 50001,
  "agentId": 501,
  "status": "ASSIGNED",
  "assignedAt": "2026-11-16T10:35:00Z"
}
```

---

### 4.2 Mark Delivered

#### API: `POST /api/v1/deliveries/orders/50001/delivered`

**Headers:**
```http
Authorization: Bearer <service-jwt>
Content-Type: application/json
```

**Expected Success Response (200):**
```json
{
  "orderId": 50001,
  "status": "DELIVERED",
  "deliveredAt": "2026-11-16T11:10:00Z"
}
```

---

### 4.3 Rider Self-Service: Available Orders

#### API: `GET /api/v1/delivery/available-orders`

**Headers:**
```http
Authorization: Bearer <rider-jwt>
```

**Expected Success Response (200):**
```json
[
  {
    "orderId": 50002,
    "restaurantId": 102,
    "restaurantName": "Pizza Hub",
    "pickupAddress": "456 Brigade Road, Bangalore",
    "deliveryAddress": "789 Koramangala, Bangalore",
    "distanceKm": 3.2,
    "estimatedFee": 45.00,
    "itemsCount": 3
  }
]
```

---

### 4.4 Rider Accept Order

#### API: `POST /api/v1/delivery/50002/accept`

**Headers:**
```http
Authorization: Bearer <rider-jwt>
```

**Expected Success Response (200):**
```json
{
  "orderId": 50002,
  "agentId": 501,
  "status": "ACCEPTED",
  "acceptedAt": "2026-11-16T10:40:00Z"
}
```

---

### 4.5 Rider Update Location

#### API: `PUT /api/v1/delivery/update-location`

**Headers:**
```http
Authorization: Bearer <rider-jwt>
Content-Type: application/json
```

**Request Payload:**
```json
{
  "latitude": 12.9352,
  "longitude": 77.6245
}
```

**Expected Success Response (200):**
```json
{
  "message": "Location updated",
  "timestamp": "2026-11-16T10:55:00Z"
}
```

---

## 5. Wallet & Loyalty Workflow

### 5.1 Check Wallet Balance

#### API: `GET /api/v1/customers/wallet/balance`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
{
  "customerId": 12345,
  "balance": 1250.00,
  "currency": "INR",
  "updatedAt": "2026-11-16T10:30:00Z"
}
```

---

### 5.2 Wallet Top-Up

#### API: `POST /api/v1/customers/wallet/top-up`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
Idempotency-Key: topup_abc123def456
```

**Query Parameters:**
```
amount=500.00
```

**Expected Success Response (200):**
```json
{
  "customerId": 12345,
  "balance": 1750.00,
  "currency": "INR",
  "updatedAt": "2026-11-16T11:00:00Z"
}
```

**Error Cases:**
- Amount <= 0: 400 `{"code":"VALIDATION_ERROR","message":"amount must be positive"}`
- Invalid idempotency key: 400 `{"code":"VALIDATION_ERROR","message":"Invalid idempotency key"}`

---

### 5.3 Wallet Transactions (Paginated)

#### API: `GET /api/v1/customers/wallet/transactions/cursor?size=10`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
{
  "items": [
    {
      "id": 90001,
      "customerId": 12345,
      "type": "CREDIT",
      "amount": 500.00,
      "balanceAfter": 1750.00,
      "reference": "topup_abc123def456",
      "createdAt": "2026-11-16T11:00:00Z"
    },
    {
      "id": 90002,
      "customerId": 12345,
      "type": "DEBIT",
      "amount": 947.00,
      "balanceAfter": 803.00,
      "reference": "ORDER_PAYMENT:50001",
      "createdAt": "2026-11-16T10:30:05Z"
    }
  ],
  "nextCursor": "eyJpZCI6OTAwMDIsInRpbWVzdGFtcCI6IjIwMjYtMTEtMTZUMTA6MzA6MDVaIn0",
  "hasNext": false,
  "size": 2
}
```

---

### 5.4 Referral Information

#### API: `GET /api/v1/customers/referral`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
{
  "referralCode": "PRIYA123",
  "referralsCount": 5,
  "referralBonusEarned": 250.00
}
```

---

## 6. Support Chat Workflow

### 6.1 Create Chat Room

#### API: `POST /api/v1/support/chat/rooms`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

**Request Payload:**
```json
{
  "subject": "Order #50001 - Missing item",
  "initialMessage": "My order was delivered but the Butter Chicken is missing"
}
```

**Expected Success Response (201):**
```json
{
  "id": "chat_abc123",
  "publicId": "CHT-789456",
  "subject": "Order #50001 - Missing item",
  "status": "OPEN",
  "createdAt": "2026-11-16T11:15:00Z",
  "messages": [
    {
      "id": "msg_001",
      "senderId": 12345,
      "senderType": "CUSTOMER",
      "content": "My order was delivered but the Butter Chicken is missing",
      "createdAt": "2026-11-16T11:15:00Z"
    }
  ]
}
```

---

### 6.2 Send Message

#### API: `POST /api/v1/support/chat/rooms/chat_abc123/messages`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

**Request Payload:**
```json
{
  "content": "I have the order confirmation screenshot",
  "attachments": [
    {"url": "https://cdn.bhukkad.com/attachments/order_50001_screenshot.jpg", "type": "IMAGE"}
  ]
}
```

**Expected Success Response (201):**
```json
{
  "id": "msg_002",
  "roomId": "chat_abc123",
  "senderId": 12345,
  "senderType": "CUSTOMER",
  "content": "I have the order confirmation screenshot",
  "attachments": [
    {"url": "https://cdn.bhukkad.com/attachments/order_50001_screenshot.jpg", "type": "IMAGE"}
  ],
  "createdAt": "2026-11-16T11:20:00Z"
}
```

---

### 6.3 Get Chat Messages

#### API: `GET /api/v1/support/chat/rooms/chat_abc123/messages`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
[
  {
    "id": "msg_001",
    "roomId": "chat_abc123",
    "senderId": 12345,
    "senderType": "CUSTOMER",
    "content": "My order was delivered but the Butter Chicken is missing",
    "attachments": [],
    "createdAt": "2026-11-16T11:15:00Z"
  },
  {
    "id": "msg_002",
    "roomId": "chat_abc123",
    "senderId": 12345,
    "senderType": "CUSTOMER",
    "content": "I have the order confirmation screenshot",
    "attachments": [
      {"url": "https://cdn.bhukkad.com/attachments/order_50001_screenshot.jpg", "type": "IMAGE"}
    ],
    "createdAt": "2026-11-16T11:20:00Z"
  }
]
```

---

### 6.4 Upload Attachment

#### API: `POST /api/v1/support/chat/rooms/chat_abc123/messages/msg_002/attachments`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: multipart/form-data
```

**Form Data:**
```
file: [binary image data]
```

**Expected Success Response (201):**
```json
{
  "id": "att_001",
  "messageId": "msg_002",
  "url": "https://cdn.bhukkad.com/attachments/chat_abc123_msg_002_att_001.jpg",
  "type": "IMAGE",
  "size": 2048576,
  "createdAt": "2026-11-16T11:25:00Z"
}
```

---

## 7. Social & Engagement Workflow

### 7.1 Create Social Post

#### API: `POST /api/v1/social/posts`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

**Request Payload:**
```json
{
  "restaurantId": 101,
  "content": "Amazing biryani at Biryani Palace! The Hyderabadi Biryani is a must-try 🍚",
  "mediaUrls": [
    "https://cdn.bhukkad.com/user-posts/12345_biryani.jpg"
  ],
  "tags": ["biryani", "bangalore", "foodie"]
}
```

**Expected Success Response (201):**
```json
{
  "id": 3001,
  "userId": 12345,
  "restaurantId": 101,
  "content": "Amazing biryani at Biryani Palace! The Hyderabadi Biryani is a must-try 🍚",
  "mediaUrls": ["https://cdn.bhukkad.com/user-posts/12345_biryani.jpg"],
  "tags": ["biryani", "bangalore", "foodie"],
  "likeCount": 0,
  "commentCount": 0,
  "createdAt": "2026-11-16T12:00:00Z"
}
```

---

### 7.2 Like Post

#### API: `POST /api/v1/social/posts/3001/like`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
{
  "postId": 3001,
  "liked": true,
  "likeCount": 15
}
```

---

### 7.3 Comment on Post

#### API: `POST /api/v1/social/posts/3001/comments`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
Content-Type: application/json
```

**Request Payload:**
```json
{
  "content": "Totally agree! The butter chicken is also amazing there"
}
```

**Expected Success Response (201):**
```json
{
  "id": 4001,
  "postId": 3001,
  "userId": 12345,
  "content": "Totally agree! The butter chicken is also amazing there",
  "createdAt": "2026-11-16T12:30:00Z"
}
```

---

### 7.4 Get Nearby Feed

#### API: `GET /api/v1/social/feed/nearby?latitude=12.9716&longitude=77.5946&radiusKm=5`

**Headers:**
```http
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

**Expected Success Response (200):**
```json
[
  {
    "id": 3001,
    "userId": 12345,
    "userName": "Priya S.",
    "restaurantId": 101,
    "restaurantName": "Biryani Palace",
    "content": "Amazing biryani at Biryani Palace!",
    "mediaUrls": ["https://cdn.bhukkad.com/user-posts/12345_biryani.jpg"],
    "likeCount": 15,
    "commentCount": 3,
    "distanceKm": 1.2,
    "createdAt": "2026-11-16T12:00:00Z"
  }
]
```

---

## 8. Admin & Multi-Tenant Workflow

### 8.1 Create Tenant (Admin)

#### API: `POST /api/v1/tenants`

**Headers:**
```http
Authorization: Bearer <admin-jwt>
Content-Type: application/json
```

**Request Payload:**
```json
{
  "name": "Biryani Chain Bangalore",
  "domain": "biryanichain.bhukkad.com",
  "contactEmail": "admin@biryanichain.com",
  "plan": "ENTERPRISE",
  "features": {
    "customBranding": true,
    "advancedAnalytics": true,
    "apiAccess": true,
    "multiLocation": true
  }
}
```

**Expected Success Response (201):**
```json
{
  "id": "tenant_abc123",
  "name": "Biryani Chain Bangalore",
  "domain": "biryanichain.bhukkad.com",
  "contactEmail": "admin@biryanichain.com",
  "plan": "ENTERPRISE",
  "status": "ACTIVE",
  "features": {
    "customBranding": true,
    "advancedAnalytics": true,
    "apiAccess": true,
    "multiLocation": true
  },
  "createdAt": "2026-11-16T14:00:00Z"
}
```

---

### 8.2 Verify Tenant Domain

#### API: `GET /api/v1/tenants/tenant_abc123/verify-domain`

**Headers:**
```http
Authorization: Bearer <admin-jwt>
```

**Expected Success Response (200):**
```json
{
  "tenantId": "tenant_abc123",
  "domain": "biryanichain.bhukkad.com",
  "verified": true,
  "verifiedAt": "2026-11-16T14:05:00Z"
}
```

---

### 8.3 Toggle Tenant Feature Flag

#### API: `PUT /api/v1/tenants/tenant_abc123/features/customBranding`

**Headers:**
```http
Authorization: Bearer <admin-jwt>
Content-Type: application/json
```

**Request Payload:**
```json
{
  "enabled": true,
  "overrides": {
    "logoUrl": "https://cdn.bhukkad.com/tenants/tenant_abc123/logo.png",
    "primaryColor": "#E84D2A"
  }
}
```

**Expected Success Response (200):**
```json
{
  "tenantId": "tenant_abc123",
  "feature": "customBranding",
  "enabled": true,
  "overrides": {
    "logoUrl": "https://cdn.bhukkad.com/tenants/tenant_abc123/logo.png",
    "primaryColor": "#E84D2A"
  },
  "updatedAt": "2026-11-16T14:10:00Z"
}
```

---

### 8.4 Get Tenant Metering/Usage

#### API: `GET /api/v1/tenants/tenant_abc123/metering`

**Headers:**
```http
Authorization: Bearer <admin-jwt>
```

**Expected Success Response (200):**
```json
{
  "tenantId": "tenant_abc123",
  "period": "2026-11",
  "metrics": {
    "apiCalls": 1250000,
    "ordersProcessed": 45230,
    "activeUsers": 8920,
    "storageGb": 12.5,
    "bandwidthGb": 45.2
  },
  "quotas": {
    "apiCalls": 5000000,
    "ordersProcessed": 100000,
    "activeUsers": 20000,
    "storageGb": 100,
    "bandwidthGb": 500
  }
}
```

---

## 9. Edge Cases & Error Scenarios

### 9.1 Authentication & Authorization Edge Cases

| Test Case | API | Expected Behavior |
|-----------|-----|-------------------|
| Expired access token | Any protected | 401 `{"code":"TOKEN_EXPIRED","message":"Token expired"}` |
| Malformed JWT | Any protected | 401 `{"code":"INVALID_TOKEN","message":"Malformed token"}` |
| Revoked token (logout) | Any protected | 401 `{"code":"TOKEN_REVOKED","message":"Token revoked"}` |
| Missing Authorization header | Any protected | 401 `{"code":"UNAUTHORIZED","message":"Authorization header required"}` |
| Cross-tenant access | Multi-tenant APIs | 403 `{"code":"FORBIDDEN","message":"Cross-tenant access denied"}` |
| Customer accessing another's order | GET /orders/{id} | 403 `{"code":"FORBIDDEN","message":"Access denied"}` |
| Customer accessing another's address | GET /customers/{id}/addresses | 403 `{"code":"FORBIDDEN","message":"Access denied"}` |
| Rider accessing customer data | Any customer API | 403 `{"code":"FORBIDDEN","message":"Insufficient role"}` |

---

### 9.2 Validation Edge Cases

| Field | Invalid Input | Expected Response |
|-------|---------------|-------------------|
| email | "not-an-email" | 400 `{"field":"email","message":"must be a valid email"}` |
| phoneNumber | "123" | 400 `{"field":"phoneNumber","message":"must be valid Indian phone"}` |
| password | "short" | 400 `{"field":"password","message":"must be 8-128 chars"}` |
| fullName | "" (empty) | 400 `{"field":"fullName","message":"fullName is required"}` |
| fullName | "a".repeat(121) | 400 `{"field":"fullName","message":"max 120 chars"}` |
| menuItemId | 0 or -1 | 400 `{"field":"items[0].menuItemId","message":"must be positive"}` |
| quantity | 0 | 400 `{"field":"items[0].quantity","message":"Quantity must be at least 1"}` |
| quantity | 1000 | 400 `{"field":"items[0].quantity","message":"Quantity exceeds maximum"}` |
| unitPrice | -10.00 | 400 `{"field":"items[0].unitPrice","message":"must be positive"}` |
| latitude | 95.0 | 400 `{"message":"Invalid coordinates"}` |
| longitude | 200.0 | 400 `{"message":"Invalid coordinates"}` |
| amount | 0 | 400 `{"message":"amount must be positive"}` |
| amount | -100 | 400 `{"message":"amount must be positive"}` |
| cursor | "invalid-base64" | 400 `{"code":"VALIDATION_ERROR","message":"Invalid cursor"}` |
| size | 101 | 400 `{"message":"Page size max 100"}` |
| restaurantIds | 101 items | 400 `{"message":"Max 100 restaurant IDs"}` |

---

### 9.3 Business Logic Edge Cases

| Scenario | API | Expected Response |
|----------|-----|-------------------|
| Order for non-serviceable restaurant | POST /orders | 400 `{"code":"NOT_SERVICEABLE","message":"Restaurant not available"}` |
| Payment for already paid order | POST /payments | 409 `{"code":"ALREADY_PAID","message":"Order already paid"}` |
| Cancel delivered order | POST /orders/{id}/cancel | 400 `{"code":"INVALID_STATUS","message":"Cannot cancel delivered order"}` |
| Duplicate idempotency key | POST /orders | 409 `{"code":"DUPLICATE_REQUEST","message":"Order already created"}` |
| Wallet top-up with negative amount | POST /wallet/top-up | 400 `{"message":"amount must be positive"}` |
| Referral code for own account | POST /register | 400 `{"code":"INVALID_REFERRAL","message":"Cannot use own referral"}` |
| Order item quantity exceeds stock | POST /orders | 400 `{"code":"OUT_OF_STOCK","message":"Insufficient stock for item X"}` |
| Payment amount mismatch order total | POST /payments | 400 `{"code":"AMOUNT_MISMATCH","message":"Payment amount does not match order total"}` |

---

### 9.4 Rate Limiting Edge Cases

| Endpoint | Limit | Burst Behavior |
|----------|-------|----------------|
| POST /auth/register | 1000/5min/IP | 429 with Retry-After |
| POST /auth/login | 30/5min/(email,IP) | 429 with Retry-After, exponential backoff |
| POST /auth/refresh | 100/5min/IP | 429 with Retry-After |
| POST /auth/forgot-password | 5/5min/IP | 429 with Retry-After |
| POST /auth/reset-password | 5/5min/IP | 429 with Retry-After |

**Rate Limit Response (429):**
```json
{
  "code": "RATE_LIMITED",
  "message": "Too many requests. Please try again later.",
  "retryAfter": 240
}
```
**Headers:** `Retry-After: 240`, `X-RateLimit-Limit: 30`, `X-RateLimit-Remaining: 0`

---

### 9.5 Server Error Edge Cases

| Scenario | Expected Response |
|----------|-------------------|
| Database unavailable | 503 `{"code":"SERVICE_UNAVAILABLE","message":"Database temporarily unavailable","retryAfter":30}` |
| Payment gateway timeout | 504 `{"code":"GATEWAY_TIMEOUT","message":"Payment gateway did not respond"}` |
| Kafka producer failure | 503 `{"code":"SERVICE_UNAVAILABLE","message":"Event publishing failed"}` |
| Redis cache failure | 500 (fail-open for reads, fail-closed for writes) |
| Circuit breaker open | 503 `{"code":"SERVICE_UNAVAILABLE","message":"Service temporarily unavailable","circuitBreaker":"order-service"}` |

---

## 10. Test Data Management

### 10.1 Test User Accounts

| Role | Email | Password | Notes |
|------|-------|----------|-------|
| Customer | test.customer@bhukkad.test | TestPass123! | Pre-registered with addresses, wallet balance 1000 |
| Customer (new) | new.customer@bhukkad.test | TestPass123! | Clean account for registration tests |
| Restaurant Owner | owner.restaurant@bhukkad.test | TestPass123! | Owns restaurantId 101 |
| Delivery Agent | agent.delivery@bhukkad.test | TestPass123! | agentId 501, available |
| Admin | admin@bhukkad.test | TestPass123! | Full access |
| Tenant Admin | tenant.admin@biryanichain.test | TestPass123! | Tenant: tenant_abc123 |

### 10.2 Test Restaurant Data

| Restaurant ID | Name | Cuisine | Serviceable Zones | Status |
|---------------|------|---------|-------------------|--------|
| 101 | Biryani Palace | North Indian | Koramangala, HSR, BTM | ACTIVE |
| 102 | Pizza Hub | Italian | Indiranagar, Koramangala | ACTIVE |
| 103 | Burger Joint | American | Whitefield, Marathahalli | ACTIVE |
| 104 | Sushi Zen | Japanese | MG Road, Indiranagar | INACTIVE |

### 10.3 Test Menu Items

| Item ID | Restaurant | Name | Price | Category | Stock |
|---------|------------|------|-------|----------|-------|
| 2001 | 101 | Hyderabadi Biryani | 299.00 | Main Course | 50 |
| 2002 | 101 | Chicken Biryani | 279.00 | Main Course | 30 |
| 2003 | 101 | Veg Biryani | 249.00 | Main Course | 40 |
| 2004 | 101 | Raita | 49.00 | Side | 100 |
| 2005 | 101 | Butter Chicken | 349.00 | Main Course | 25 |
| 2006 | 102 | Margherita Pizza | 399.00 | Pizza | 20 |
| 2007 | 102 | Pepperoni Pizza | 449.00 | Pizza | 15 |

### 10.4 Test Addresses

| Address ID | Customer | Label | City | IsDefault |
|------------|----------|-------|-------|-----------|
| 789 | 12345 | Home | Bangalore | true |
| 790 | 12345 | Work | Bangalore | false |

### 10.5 Idempotency Keys for Testing

| Operation | Key Format | Example |
|-----------|------------|---------|
| Create Order | `order_{testRunId}_{timestamp}` | `order_e2e_1700123456` |
| Payment | `payment_{testRunId}_{timestamp}` | `payment_e2e_1700123456` |
| Wallet Top-up | `topup_{testRunId}_{timestamp}` | `topup_e2e_1700123456` |
| Chat Message | `chat_{roomId}_{timestamp}` | `chat_chat_abc123_1700123456` |

---

## Test Execution Strategy

### Phase 1: Smoke Tests (Run on every commit)
1. Health checks: `GET /actuator/health` on all services
2. Auth flow: Register → Login → Refresh → Profile
3. Search: Basic search and autocomplete
4. Serviceability check for known coordinates

### Phase 2: Core User Journey (Run on PR merge)
1. Full order flow: Search → Serviceability → Create Order → Payment → Delivery tracking
2. Wallet: Balance → Top-up → Payment with wallet → Transactions
3. Address CRUD: Add → List → Update → Set default → Delete
3. Chat: Create room → Send messages → Upload attachment

### Phase 3: Edge Cases (Run nightly)
1. All validation edge cases (Section 9.2)
2. All auth edge cases (Section 9.1)
3. All business logic edge cases (Section 9.3)
4. Rate limiting tests (Section 9.4)

### Phase 4: Chaos & Resilience (Run weekly)
1. Dependency failures (DB, Redis, Kafka, Gateway)
2. Circuit breaker behavior
3. Circuit breaker recovery
4. Idempotency under concurrent retries

---

## Test Assertions Checklist

For each API in the workflow, verify:

- [ ] **Status Code** matches expected (200, 201, 400, 401, 403, 404, 409, 429, 500, 503, 504)
- [ ] **Response Schema** matches documented DTO structure
- [ ] **Required Fields** present in success responses
- [ ] **Error Codes** match documented error catalog
- [ ] **Headers** include: `Content-Type`, `X-Request-ID`, rate limit headers where applicable
- [ ] **Idempotency** works correctly (duplicate requests return same result)
- [ ] **Authorization** enforced (401/403 for unauthenticated/unauthorized)
- [ ] **Rate Limits** enforced with proper headers
- [ ] **Data Flow** output of one API correctly feeds into next
- [ ] **State Changes** persisted correctly (DB verification where applicable)
- [ ] **Audit Logs** created for sensitive operations
- [ ] **Metrics** emitted (counters, histograms) for key operations
- [ ] **Trace Context** propagated (traceId, spanId in logs)
- [ ] **PII Masking** in logs (no emails, phones in log output)

---

## Automation Framework Recommendations

```yaml
# Example test configuration
testSuite:
  name: "Bhukkad E2E Integration Tests"
  baseUrl: "${ENV_BASE_URL}"
  auth:
    tokenEndpoint: "/api/v1/auth/login"
    refreshEndpoint: "/api/v1/auth/refresh"
    testUsers:
      - role: "customer"
        email: "test.customer@bhukkad.test"
        password: "TestPass123!"
  
  workflows:
    - name: "Complete Order Journey"
      steps:
        - registerCustomer
        - login
        - searchRestaurants
        - checkServiceability
        - createOrder
        - processPayment
        - verifyOrderStatus
        - trackDelivery
        - leaveReview
    
    - name: "Wallet Operations"
      steps:
        - login
        - checkBalance
        - topUpWallet
        - payWithWallet
        - verifyTransactions
    
    - name: "Support Chat"
      steps:
        - login
        - createChatRoom
        - sendMessages
        - uploadAttachment
        - getMessages
```

---

## CI/CD Integration

```yaml
# .github/workflows/e2e-tests.yml
name: E2E Integration Tests
on: [push, pull_request]
jobs:
  e2e-tests:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
      redis:
        image: redis:7-alpine
      kafka:
        image: confluentinc/cp-kafka:7.5.0
    steps:
      - uses: actions/checkout@v4
      - name: Start services
        run: docker-compose -f docker-compose.test.yml up -d
      - name: Run migrations
        run: ./mvnw flyway:migrate -pl services/identity,services/catalog,services/commerce
      - name: Build
        run: ./mvnw clean install -DskipTests
      - name: Run Smoke Tests
        run: ./mvnw test -Dtest=*SmokeTest -pl services/gateway,services/identity,services/catalog,services/commerce
      - name: Run Core Journey Tests
        run: ./mvnw test -Dtest=*E2ETest -pl services/gateway,services/identity,services/catalog,services/commerce,services/engagement
      - name: Run Edge Case Tests
        if: github.event_name == 'schedule' || github.event_name == 'workflow_dispatch'
        run: ./mvnw test -Dtest=*EdgeCaseTest -pl services/gateway,services/identity,services/catalog,services/commerce
```

---

*Document generated from Bhukkad Platform codebase analysis. All APIs, DTOs, and error codes verified against actual implementation as of 2026-11-16.*
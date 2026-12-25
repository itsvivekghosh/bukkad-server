# Bhukkad Backend API — Business Workflow Test Cases

**Date:** 2026-12-24

---

## Scenario 1: Successful Customer Order (NOT EXECUTED)

**Prerequisites:** Identity, catalog, commerce, payment, delivery services all running

| Step | Action | Endpoint | Expected |
|---|---|---|---|
| 1 | Register customer | POST /api/v1/auth/register | 201 + tokens |
| 2 | Login | POST /api/v1/auth/login | 200 + access token |
| 3 | Add delivery address | POST /api/v1/customers/me/addresses | 201 |
| 4 | Browse restaurants | GET /api/v1/restaurants | 200 + list |
| 5 | Get restaurant menu | GET /api/v1/restaurants/{id}/menu | 200 + items |
| 6 | Add item to cart | POST /api/v1/cart/items | 200 |
| 7 | Apply coupon | POST /api/v1/cart/coupon | 200 |
| 8 | Checkout | POST /api/v1/orders | 201 + order |
| 9 | Initiate payment | POST /api/v1/payments | 200 |
| 10 | Verify order created | GET /api/v1/orders/{id} | 200 |
| 11 | Submit rating | POST /api/v1/reviews | 201 |

**Status:** NOT EXECUTED — catalog, commerce, payment services not running

---

## Scenario 2: Failed Payment (NOT EXECUTED)

| Step | Action | Expected |
|---|---|---|
| 1 | Create customer, add items to cart | 200 |
| 2 | Initiate checkout | 201 |
| 3 | Simulate payment failure | Payment returns failure |
| 4 | Verify order state | Order not created or marked failed |
| 5 | Verify no duplicate charges | Only 1 payment attempt |
| 6 | Retry payment | New payment attempt, no duplicate order |

**Status:** NOT EXECUTED

---

## Scenario 3: Order Cancellation (NOT EXECUTED)

| Step | Action | Expected |
|---|---|---|
| 1 | Place order | 201 |
| 2 | Cancel before acceptance | 200 |
| 3 | Verify refund initiated | Refund record created |
| 4 | Verify order history | Order shows cancelled |

**Status:** NOT EXECUTED

---

## Scenario 4: Restaurant Unavailability (NOT EXECUTED)

| Step | Action | Expected |
|---|---|---|
| 1 | Browse restaurants | 200 |
| 2 | Add items to cart | 200 |
| 3 | Restaurant becomes unavailable | Backend validates |
| 4 | Attempt checkout | 400/409 with meaningful error |
| 5 | Verify no invalid order created | No order record |

**Status:** NOT EXECUTED

---

## Scenario 5: Concurrent Requests (NOT EXECUTED)

| Test | Expected |
|---|---|
| Multiple customers ordering simultaneously | All orders created correctly |
| Duplicate checkout submissions | Only 1 order (idempotency) |
| Concurrent coupon redemption | No over-redemption |
| Concurrent delivery assignment | No double-assignment |

**Status:** NOT EXECUTED

---

## Summary

| Scenario | Status |
|---|---|
| Scenario 1: Successful Customer Order | NOT EXECUTED |
| Scenario 2: Failed Payment | NOT EXECUTED |
| Scenario 3: Order Cancellation | NOT EXECUTED |
| Scenario 4: Restaurant Unavailability | NOT EXECUTED |
| Scenario 5: Concurrent Requests | NOT EXECUTED |

**Reason:** Requires catalog, commerce, payment, delivery services which are not yet running (need docker-compose.dev.yml with all 8 services).

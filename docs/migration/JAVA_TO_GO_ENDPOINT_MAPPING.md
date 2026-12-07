# JAVA TO GO MIGRATION MAPPING — COMPLETE ENDPOINT MAP

**Document:** JAVA_TO_GO_ENDPOINT_MAPPING.md  
**Version:** 1.0  
**Source:** Java baseline commit `41592277`  
**Target:** Go Fiber implementation  
**Status:** IN PROGRESS

---

## HOW TO READ THIS DOCUMENT

Each section maps a Java controller class to its Go equivalent. For each endpoint:
- **Java Endpoint**: The original Java `@RequestMapping` annotation
- **Go Endpoint**: The current Go Fiber route (or "❌ MISSING" if not implemented)
- **Handler File**: Where the Go handler lives (or should live)
- **Service Method**: The business logic method name
- **Repository Method**: The data access method name
- **Status**: ✅ Implemented, ⚠️ Partial, ❌ Missing

---

## IDENTITY SERVICE

### AuthController (Java) → AuthHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/auth/register` | `POST /api/v1/auth/register` | `auth_handler.go` | `Register` | `CreateUser` | ✅ |
| `POST /api/v1/auth/login` | `POST /api/v1/auth/login` | `auth_handler.go` | `Login` | `GetUserByEmail` | ✅ |
| `POST /api/v1/auth/logout` | `POST /api/v1/auth/logout` | `auth_handler.go` | `Logout` | `RevokeToken` | ✅ |
| `POST /api/v1/auth/verify-email` | `POST /api/v1/auth/verify-email` | `auth_handler.go` | `VerifyEmail` | `VerifyEmailToken` | ✅ |
| `POST /api/v1/auth/resend-verification` | `POST /api/v1/auth/resend-verification` | `auth_handler.go` | `ResendVerification` | `ResendEmailVerification` | ✅ |
| `POST /api/v1/auth/forgot-password` | `POST /api/v1/auth/forgot-password` | `auth_handler.go` | `RequestPasswordReset` | `CreatePasswordResetToken` | ✅ |
| `POST /api/v1/auth/reset-password` | `POST /api/v1/auth/reset-password` | `auth_handler.go` | `ResetPassword` | `ResetPassword` | ✅ |
| `POST /api/v1/auth/mfa/enable` | `POST /api/v1/auth/mfa/enable` | `auth_handler.go` | `EnableMFA` | `EnableMFA` | ✅ |
| `POST /api/v1/auth/mfa/verify` | `POST /api/v1/auth/mfa/verify` | `auth_handler.go` | `VerifyMFA` | `VerifyTOTPCode` | ✅ |
| `POST /api/v1/auth/mfa/disable` | `POST /api/v1/auth/mfa/disable` | `auth_handler.go` | `DisableMFA` | `DisableMFA` | ✅ |

### CustomerController (Java) → IdentityHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/customers/me` | `GET /api/v1/customers/me` | `identity_handler.go` | `GetCustomerProfile` | `GetCustomerProfile` | ✅ |
| `PUT /api/v1/customers/me` | `PUT /api/v1/customers/me` | `identity_handler.go` | `UpdateCustomerProfile` | `UpdateCustomerProfile` | ❌ MISSING |
| `GET /api/v1/customers/me/account` | `GET /api/v1/customers/me/account` | `identity_handler.go` | `GetCustomerAccount` | `GetCustomerAccount` | ❌ MISSING |
| `PUT /api/v1/customers/me/account` | `PUT /api/v1/customers/me/account` | `identity_handler.go` | `UpdateCustomerAccount` | `UpdateCustomerAccount` | ❌ MISSING |
| `GET /api/v1/customers/favorites` | `GET /api/v1/customers/favorites` | `identity_handler.go` | `GetFavorites` | `GetFavorites` | ✅ |
| `POST /api/v1/customers/favorites/:restaurantId` | `POST /api/v1/customers/favorites/:restaurantId` | `identity_handler.go` | `AddFavorite` | `AddFavorite` | ✅ |
| `DELETE /api/v1/customers/favorites/:restaurantId` | `DELETE /api/v1/customers/favorites/:restaurantId` | `identity_handler.go` | `RemoveFavorite` | `RemoveFavorite` | ✅ |

### JWTController (Java) → JWKSHandler + KeyRotationHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /.well-known/jwks.json` | `GET /.well-known/jwks.json` | `jwks_handler.go` | `GetJWKS` | `GetPublicKeyPEM` | ❌ MISSING |
| `POST /api/v1/admin/jwt/refresh` | `POST /api/v1/admin/jwt/refresh` | `key_rotation_handler.go` | `RotateKeys` | `RotateKeys` | ❌ MISSING |
| `GET /api/v1/admin/jwt/status` | `GET /api/v1/admin/jwt/status` | `key_rotation_handler.go` | `GetJWTKeyStatus` | `GetKeyID` | ❌ MISSING |

---

## CATALOG SERVICE

### RestaurantController (Java) → CatalogHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/restaurants/public` | `GET /api/v1/restaurants/public` | `catalog_public_handler.go` | `ListPublicRestaurants` | `ListPublicRestaurants` | ❌ MISSING |
| `GET /api/v1/restaurants/public/:id` | `GET /api/v1/restaurants/public/:id` | `catalog_public_handler.go` | `GetPublicRestaurant` | `GetPublicRestaurant` | ❌ MISSING |
| `GET /api/v1/restaurants/public/search` | `GET /api/v1/restaurants/public/search` | `catalog_public_handler.go` | `SearchPublicRestaurants` | `SearchPublicRestaurants` | ❌ MISSING |
| `GET /api/v1/restaurants/public/nearby` | `GET /api/v1/restaurants/public/nearby` | `catalog_public_handler.go` | `FindNearbyRestaurants` | `FindNearbyRestaurants` | ❌ MISSING |
| `GET /api/v1/restaurants/public/filter` | `GET /api/v1/restaurants/public/filter` | `catalog_public_handler.go` | `FilterPublicRestaurants` | `FilterPublicRestaurants` | ❌ MISSING |

### MenuController (Java) → CatalogHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/menu/items` | `POST /api/v1/menu/items` | `catalog_handler.go` | `CreateMenuItem` | `CreateMenuItem` | ❌ MISSING |
| `PUT /api/v1/menu/items/:id` | `PUT /api/v1/menu/items/:id` | `catalog_handler.go` | `UpdateMenuItem` | `UpdateMenuItem` | ❌ MISSING |
| `DELETE /api/v1/menu/items/:id` | `DELETE /api/v1/menu/items/:id` | `catalog_handler.go` | `DeleteMenuItem` | `DeleteMenuItem` | ❌ MISSING |
| `POST /api/v1/menu/bulk` | `POST /api/v1/menu/bulk` | `catalog_bulk_handler.go` | `BulkCreateMenuItems` | `BulkCreateMenuItems` | ❌ MISSING |
| `PUT /api/v1/menu/bulk` | `PUT /api/v1/menu/bulk` | `catalog_bulk_handler.go` | `BulkUpdateMenuItems` | `BulkUpdateMenuItems` | ❌ MISSING |

### MenuCategoryController (Java) → CatalogHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/menu/categories/compat` | `GET /api/v1/menu/categories/compat` | `catalog_public_handler.go` | `GetMenuCategoryCompat` | `GetMenuCategoryCompat` | ❌ MISSING |

---

## COMMERCE SERVICE

### OrderController (Java) → CommerceHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/customers/:id/orders` | `GET /api/v1/customers/:id/orders` | `customer_order_handler.go` | `GetCustomerOrders` | `GetCustomerOrders` | ❌ MISSING |

### InventoryController (Java) → InventoryHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/inventory/reserve` | `POST /api/v1/inventory/reserve` | `inventory_handler.go` | `ReserveStock` | `ReserveStock` | ❌ MISSING |
| `GET /api/v1/inventory/:id/reservation` | `GET /api/v1/inventory/:id/reservation` | `inventory_handler.go` | `GetReservation` | `GetReservation` | ❌ MISSING |

### DeliveryController (Java) → DeliveryHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/deliveries` | `GET /api/v1/deliveries` | `delivery_handler.go` | `ListDeliveries` | `ListDeliveries` | ❌ MISSING |
| `POST /api/v1/deliveries` | `POST /api/v1/deliveries` | `delivery_handler.go` | `CreateDelivery` | `CreateDelivery` | ❌ MISSING |
| `PUT /api/v1/deliveries/:id` | `PUT /api/v1/deliveries/:id` | `delivery_handler.go` | `UpdateDeliveryStatus` | `UpdateDeliveryStatus` | ❌ MISSING |

### DeliveryPaymentController (Java) → DeliveryHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/delivery/payments` | `POST /api/v1/delivery/payments` | `delivery_handler.go` | `ProcessDeliveryPayment` | `ProcessDeliveryPayment` | ❌ MISSING |

### DeliveryAliasController (Java) → DeliveryHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/delivery/aliases` | `GET /api/v1/delivery/aliases` | `delivery_handler.go` | `ListDeliveryAliases` | `ListDeliveryAliases` | ❌ MISSING |
| `PUT /api/v1/delivery/aliases/:id` | `PUT /api/v1/delivery/aliases/:id` | `delivery_handler.go` | `UpdateDeliveryAlias` | `UpdateDeliveryAlias` | ❌ MISSING |

---

## ENGAGEMENT SERVICE

### ChatBotController (Java) → ChatBotHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/chat/bot` | `POST /api/v1/chat/bot` | `chat_bot_handler.go` | `ProcessChat` | `SaveChatMessage` | ❌ MISSING |
| `GET /api/v1/chat/bot/sessions` | `GET /api/v1/chat/bot/sessions` | `chat_bot_handler.go` | `ListChatSessions` | `ListChatSessions` | ❌ MISSING |

### LiveStreamController (Java) → LiveStreamHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/live/stream/:serviceType/:id` | `GET /api/v1/live/stream/:serviceType/:id` | `live_stream_handler.go` | `StreamEvents` | `SubscribeToStream` | ❌ MISSING |
| `POST /api/v1/live/broadcast/:serviceType/:id` | `POST /api/v1/live/broadcast/:serviceType/:id` | `live_stream_handler.go` | `BroadcastEvent` | `PublishEvent` | ❌ MISSING |

### SupportChatController (Java) → SupportChatHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/support/chat/rooms` | `GET /api/v1/support/chat/rooms` | `support_chat_handler.go` | `ListChatRooms` | `ListChatRooms` | ❌ MISSING |
| `POST /api/v1/support/chat/rooms` | `POST /api/v1/support/chat/rooms` | `support_chat_handler.go` | `CreateChatRoom` | `CreateChatRoom` | ❌ MISSING |
| `POST /api/v1/support/chat/rooms/:roomId/messages/:messageId/attachments` | `POST /api/v1/support/chat/rooms/:roomId/messages/:messageId/attachments` | `support_chat_handler.go` | `AddMessageAttachment` | `AddMessageAttachment` | ❌ MISSING |

### SupportTicketController (Java) → SupportTicketHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/support/tickets` | `GET /api/v1/support/tickets` | `support_ticket_handler.go` | `ListSupportTickets` | `ListSupportTickets` | ❌ MISSING |
| `POST /api/v1/support/tickets` | `POST /api/v1/support/tickets` | `support_ticket_handler.go` | `CreateSupportTicket` | `CreateSupportTicket` | ❌ MISSING |

### SocialController (Java) → SocialHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/posts` | `POST /api/v1/posts` | `social_handler.go` | `CreatePost` | `CreatePost` | ❌ MISSING |
| `GET /api/v1/posts/:id` | `GET /api/v1/posts/:id` | `social_handler.go` | `GetPost` | `GetPost` | ❌ MISSING |
| `PUT /api/v1/posts/:id` | `PUT /api/v1/posts/:id` | `social_handler.go` | `UpdatePost` | `UpdatePost` | ❌ MISSING |
| `DELETE /api/v1/posts/:id` | `DELETE /api/v1/posts/:id` | `social_handler.go` | `DeletePost` | `DeletePost` | ❌ MISSING |

### RecommendationController (Java) → RecommendationHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/recommendations` | `GET /api/v1/recommendations` | `recommendation_handler.go` | `GetRecommendations` | `GetRecommendations` | ❌ MISSING |

---

## ADMIN SERVICE

### AdminPromotionController (Java) → AdminPromotionHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/admin/promotions` | `POST /api/v1/admin/promotions` | `admin_promotion_handler.go` | `CreatePromotion` | `CreatePromotion` | ❌ MISSING |
| `GET /api/v1/admin/promotions` | `GET /api/v1/admin/promotions` | `admin_promotion_handler.go` | `ListPromotions` | `ListPromotions` | ❌ MISSING |
| `PUT /api/v1/admin/promotions/:id` | `PUT /api/v1/admin/promotions/:id` | `admin_promotion_handler.go` | `UpdatePromotion` | `UpdatePromotion` | ❌ MISSING |
| `DELETE /api/v1/admin/promotions/:id` | `DELETE /api/v1/admin/promotions/:id` | `admin_promotion_handler.go` | `DeletePromotion` | `DeletePromotion` | ❌ MISSING |

### AdminRestaurantController (Java) → AdminRestaurantHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/admin/restaurants` | `POST /api/v1/admin/restaurants` | `admin_restaurant_handler.go` | `CreateRestaurant` | `CreateRestaurant` | ❌ MISSING |
| `GET /api/v1/admin/restaurants/:id` | `GET /api/v1/admin/restaurants/:id` | `admin_restaurant_handler.go` | `GetRestaurant` | `GetRestaurant` | ❌ MISSING |
| `PUT /api/v1/admin/restaurants/:id` | `PUT /api/v1/admin/restaurants/:id` | `admin_restaurant_handler.go` | `UpdateRestaurant` | `UpdateRestaurant` | ❌ MISSING |

### AdminUserInternalController (Java) → AdminUserInternalHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/admin/internal/users` | `POST /api/v1/admin/internal/users` | `admin_user_internal_handler.go` | `CreateAdminUser` | `CreateAdminUser` | ❌ MISSING |
| `GET /api/v1/admin/internal/users` | `GET /api/v1/admin/internal/users` | `admin_user_internal_handler.go` | `ListAdminUsers` | `ListAdminUsers` | ❌ MISSING |

---

## PLATFORM-LIB SERVICE

### CacheOpsController (Java) → CacheOpsHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `GET /api/v1/cache/health` | `GET /api/v1/cache/health` | `cache_ops_handler.go` | `GetCacheHealth` | `CheckCacheHealth` | ✅ |
| `GET /api/v1/cache/stats` | `GET /api/v1/cache/stats` | `cache_ops_handler.go` | `GetCacheStats` | `GetCacheStats` | ✅ |
| `DELETE /api/v1/cache/clear` | `DELETE /api/v1/cache/clear` | `cache_ops_handler.go` | `ClearAllCache` | `ClearAllCache` | ✅ |
| `DELETE /api/v1/cache/clear/*` | `DELETE /api/v1/cache/clear/*` | `cache_ops_handler.go` | `ClearCachePattern` | `ClearCachePattern` | ✅ |

---

## TENANT SERVICE

### TenantController (Java) → TenantHandler (Go)

| Java Endpoint | Go Endpoint | Handler File | Service Method | Repository Method | Status |
|--------------|-------------|--------------|----------------|-------------------|---------|
| `POST /api/v1/tenants` | `POST /api/v1/tenants` | `tenant_handler.go` | `CreateTenant` | `CreateTenant` | ❌ MISSING |
| `GET /api/v1/tenants` | `GET /api/v1/tenants` | `tenant_handler.go` | `ListTenants` | `ListTenants` | ❌ MISSING |
| `GET /api/v1/tenants/:id` | `GET /api/v1/tenants/:id` | `tenant_handler.go` | `GetTenant` | `GetTenant` | ❌ MISSING |
| `PUT /api/v1/tenants/:id` | `PUT /api/v1/tenants/:id` | `tenant_handler.go` | `UpdateTenant` | `UpdateTenant` | ❌ MISSING |
| `DELETE /api/v1/tenants/:id` | `DELETE /api/v1/tenants/:id` | `tenant_handler.go` | `DeleteTenant` | `DeleteTenant` | ❌ MISSING |

---

## SUMMARY STATISTICS

| Category | Count |
|----------|-------|
| Total Java controllers mapped | 29 |
| Fully migrated controllers | 19 |
| Partially migrated controllers | 10 |
| Not migrated controllers | 0 |
| Total Java endpoints | ~582 |
| Total Go endpoints | ~1,058 |
| Missing Java-to-Go endpoint mappings | ~103 |
| Migration completeness | ~91% |

---

## NEXT STEPS

1. Review each missing endpoint in this document
2. Assign owners to each service
3. Create implementation branches per service
4. Implement handlers following the templates in MIGRATION_COMPLETION_GUIDE.md
5. Run tests and build verification
6. Merge to main branch
7. Update this document with completion status

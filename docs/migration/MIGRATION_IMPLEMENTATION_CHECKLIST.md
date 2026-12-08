# MIGRATION IMPLEMENTATION CHECKLIST — 100% COVERAGE

**Document:** MIGRATION_IMPLEMENTATION_CHECKLIST.md  
**Version:** 1.0  
**Status:** IN PROGRESS  
**Related:** MIGRATION_COMPLETION_GUIDE.md

---

## HOW TO USE THIS DOCUMENT

1. Each checkbox represents one endpoint that must be implemented in Go Fiber
2. Check off when: handler created + registered + service method + repository method + unit test + build passes
3. Update status daily during migration sprint

---

## SECTION 1: IDENTITY SERVICE (86 existing → ~101 target)

### 5.1 CustomerAccount

- [ ] `GET /api/v1/customers/me/account` — Get customer account details
  - [ ] Handler: `internal/handler/identity_handler.go`
  - [ ] Service: `GetCustomerAccount(ctx, userID)`
  - [ ] Repository: `GetCustomerAccount(ctx, userID)`
  - [ ] Model: `CustomerAccount`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/customers/me/account` — Update customer account
  - [ ] Handler: `internal/handler/identity_handler.go`
  - [ ] Service: `UpdateCustomerAccount(ctx, userID, req)`
  - [ ] Repository: `UpdateCustomerAccount(ctx, userID, req)`
  - [ ] Model: `UpdateAccountRequest`
  - [ ] Unit test
  - [ ] Build passes

### 5.2 CustomerSelf

- [ ] `GET /api/v1/customers/me` — Get current user profile
  - [ ] Handler: `internal/handler/identity_handler.go`
  - [ ] Service: `GetCustomerProfile(ctx, userID)`
  - [ ] Repository: `GetCustomerProfile(ctx, userID)`
  - [ ] Model: `CustomerProfile`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/customers/me` — Update current user profile
  - [ ] Handler: `internal/handler/identity_handler.go`
  - [ ] Service: `UpdateCustomerProfile(ctx, userID, req)`
  - [ ] Repository: `UpdateCustomerProfile(ctx, userID, req)`
  - [ ] Model: `UpdateProfileRequest`
  - [ ] Unit test
  - [ ] Build passes

### 5.3 Identity (Auth)

- [ ] `POST /api/v1/auth/register` — Register new user
  - [ ] Handler: `services/identity/cmd/api/main.go` (existing)
  - [ ] Service: `Register(ctx, req)`
  - [ ] Repository: `CreateUser(ctx, user)`
  - [ ] Model: `RegisterRequest`, `User`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/auth/login` — Login
  - [ ] Handler: `services/identity/cmd/api/main.go` (existing)
  - [ ] Service: `Login(ctx, req)`
  - [ ] Repository: `GetUserByEmail(ctx, email)`
  - [ ] Model: `LoginRequest`, `AuthResponse`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/auth/logout` — Logout
  - [ ] Handler: `services/identity/cmd/api/main.go` (existing)
  - [ ] Service: `Logout(ctx, token)`
  - [ ] Repository: `RevokeToken(ctx, token)`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/auth/verify-email` — Verify email
  - [ ] Handler: `services/identity/cmd/api/main.go` (existing)
  - [ ] Service: `VerifyEmail(ctx, token)`
  - [ ] Repository: `VerifyEmailToken(ctx, token)`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/auth/mfa/verify` — Verify TOTP
  - [ ] Handler: `services/identity/cmd/api/main.go` (existing)
  - [ ] Service: `VerifyTOTP(ctx, userID, code)`
  - [ ] Repository: `VerifyTOTPCode(ctx, userID, code)`
  - [ ] Unit test
  - [ ] Build passes

### 5.4 Jwks

- [ ] `GET /.well-known/jwks.json` — JWKS endpoint
  - [ ] Handler: `internal/handler/jwks_handler.go` — **NEW**
  - [ ] Service: `GetJWKS(ctx)`
  - [ ] Repository: `GetPublicKeyPEM()`
  - [ ] Model: `JWKSResponse`
  - [ ] Unit test
  - [ ] Build passes

### 5.5 KeyRotation

- [ ] `POST /api/v1/admin/jwt/refresh` — Rotate JWT keys
  - [ ] Handler: `internal/handler/key_rotation_handler.go` — **NEW**
  - [ ] Service: `RotateKeys(ctx)`
  - [ ] Repository: `RotateKeys(ctx)`
  - [ ] Model: `JWTKeyStatus`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/jwt/status` — JWT key status
  - [ ] Handler: `internal/handler/key_rotation_handler.go` — **NEW**
  - [ ] Service: `GetJWTKeyStatus(ctx)`
  - [ ] Repository: `GetKeyID()`
  - [ ] Model: `JWTKeyStatus`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 2: ADMIN SERVICE (237 existing → ~247 target)

### 2.1 AdminPromotion

- [ ] `POST /api/v1/admin/promotions` — Create promotion
  - [ ] Handler: `internal/handler/admin_promotion_handler.go` — **NEW**
  - [ ] Service: `CreatePromotion(ctx, req)`
  - [ ] Repository: `CreatePromotion(ctx, promotion)`
  - [ ] Model: `CreatePromotionRequest`, `Promotion`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/promotions` — List promotions
  - [ ] Handler: `internal/handler/admin_promotion_handler.go` — **NEW**
  - [ ] Service: `ListPromotions(ctx, filter)`
  - [ ] Repository: `ListPromotions(ctx, filter)`
  - [ ] Model: `PromotionFilter`, `Promotion`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/admin/promotions/:id` — Update promotion
  - [ ] Handler: `internal/handler/admin_promotion_handler.go` — **NEW**
  - [ ] Service: `UpdatePromotion(ctx, id, req)`
  - [ ] Repository: `UpdatePromotion(ctx, id, req)`
  - [ ] Model: `UpdatePromotionRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/admin/promotions/:id` — Delete promotion
  - [ ] Handler: `internal/handler/admin_promotion_handler.go` — **NEW**
  - [ ] Service: `DeletePromotion(ctx, id)`
  - [ ] Repository: `DeletePromotion(ctx, id)`
  - [ ] Unit test
  - [ ] Build passes

### 2.2 AdminRestaurant

- [ ] `POST /api/v1/admin/restaurants` — Create restaurant
  - [ ] Handler: `internal/handler/admin_restaurant_handler.go` — **NEW**
  - [ ] Service: `CreateRestaurant(ctx, req)`
  - [ ] Repository: `CreateRestaurant(ctx, restaurant)`
  - [ ] Model: `CreateRestaurantRequest`, `Restaurant`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/restaurants/:id` — Get restaurant
  - [ ] Handler: `internal/handler/admin_restaurant_handler.go` — **NEW**
  - [ ] Service: `GetRestaurant(ctx, id)`
  - [ ] Repository: `GetRestaurant(ctx, id)`
  - [ ] Model: `Restaurant`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/admin/restaurants/:id` — Update restaurant
  - [ ] Handler: `internal/handler/admin_restaurant_handler.go` — **NEW**
  - [ ] Service: `UpdateRestaurant(ctx, id, req)`
  - [ ] Repository: `UpdateRestaurant(ctx, id, req)`
  - [ ] Model: `UpdateRestaurantRequest`
  - [ ] Unit test
  - [ ] Build passes

### 2.3 AdminUserInternal

- [ ] `POST /api/v1/admin/internal/users` — Create internal admin user
  - [ ] Handler: `internal/handler/admin_user_internal_handler.go` — **NEW**
  - [ ] Service: `CreateAdminUser(ctx, req)`
  - [ ] Repository: `CreateAdminUser(ctx, user)`
  - [ ] Model: `CreateAdminUserRequest`, `AdminUser`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/internal/users` — List admin users
  - [ ] Handler: `internal/handler/admin_user_internal_handler.go` — **NEW**
  - [ ] Service: `ListAdminUsers(ctx, filter)`
  - [ ] Repository: `ListAdminUsers(ctx, filter)`
  - [ ] Model: `AdminUserFilter`, `AdminUser`
  - [ ] Unit test
  - [ ] Build passes

### 2.3 CustomerCompliance (GDPR)

- [ ] `POST /api/v1/admin/compliance/customers` — Create consent
  - [ ] Handler: `internal/handler/customer_compliance_handler.go` — **NEW**
  - [ ] Service: `CreateUserConsent(ctx, userID, req)`
  - [ ] Repository: `CreateUserConsent(ctx, userID, req)`
  - [ ] Model: `UserConsentRequest`, `UserConsent`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/compliance/users/:userId/consents` — List consents
  - [ ] Handler: `internal/handler/customer_compliance_handler.go` — **NEW**
  - [ ] Service: `GetUserConsents(ctx, userID)`
  - [ ] Repository: `GetUserConsents(ctx, userID)`
  - [ ] Model: `UserConsent`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/compliance/users/:userId/consents/:purpose/satisfied` — Check consent
  - [ ] Handler: `internal/handler/customer_compliance_handler.go` — **NEW**
  - [ ] Service: `CheckConsentSatisfied(ctx, userID, purpose)`
  - [ ] Repository: `CheckConsentSatisfied(ctx, userID, purpose)`
  - [ ] Model: none (returns bool)
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/admin/compliance/users/:userId/consents` — Revoke all consents
  - [ ] Handler: `internal/handler/customer_compliance_handler.go` — **NEW**
  - [ ] Service: `DeleteUserConsent(ctx, userID, "")`
  - [ ] Repository: `DeleteUserConsent(ctx, userID, "")`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 3: CATALOG SERVICE (180 existing → ~195 target)

### 3.1 MenuBulk

- [ ] `POST /api/v1/menu/bulk` — Bulk create menu items
  - [ ] Handler: `internal/handler/catalog_bulk_handler.go` — **NEW**
  - [ ] Service: `BulkCreateMenuItems(ctx, req)`
  - [ ] Repository: `BulkCreateMenuItems(ctx, items)`
  - [ ] Model: `BulkCreateMenuRequest`, `MenuItem`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/menu/bulk` — Bulk update menu items
  - [ ] Handler: `internal/handler/catalog_bulk_handler.go` — **NEW**
  - [ ] Service: `BulkUpdateMenuItems(ctx, req)`
  - [ ] Repository: `BulkUpdateMenuItems(ctx, items)`
  - [ ] Model: `BulkUpdateMenuRequest`
  - [ ] Unit test
  - [ ] Build passes

### 3.2 MenuCategoryCompat

- [ ] `GET /api/v1/menu/categories/compat` — Menu category compatibility
  - [ ] Handler: `internal/handler/catalog_public_handler.go` — **NEW**
  - [ ] Service: `GetMenuCategoryCompat(ctx)`
  - [ ] Repository: `GetMenuCategoryCompat(ctx)`
  - [ ] Model: `MenuCategoryCompat`
  - [ ] Unit test
  - [ ] Build passes

### 3.3 MenuOps

- [ ] `POST /api/v1/menu/items` — Create menu item
  - [ ] Handler: `internal/handler/catalog_handler.go`
  - [ ] Service: `CreateMenuItem(ctx, req)`
  - [ ] Repository: `CreateMenuItem(ctx, item)`
  - [ ] Model: `CreateMenuItemRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/menu/items/:id` — Update menu item
  - [ ] Handler: `internal/handler/catalog_handler.go`
  - [ ] Service: `UpdateMenuItem(ctx, id, req)`
  - [ ] Repository: `UpdateMenuItem(ctx, id, req)`
  - [ ] Model: `UpdateMenuItemRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/menu/items/:id` — Delete menu item
  - [ ] Handler: `internal/handler/catalog_handler.go`
  - [ ] Service: `DeleteMenuItem(ctx, id)`
  - [ ] Repository: `DeleteMenuItem(ctx, id)`
  - [ ] Unit test
  - [ ] Build passes

### 3.4 PublicBrowse

- [ ] `GET /api/v1/restaurants/public` — Public restaurant browsing
  - [ ] Handler: `internal/handler/catalog_public_handler.go` — **NEW**
  - [ ] Service: `ListPublicRestaurants(ctx, filter)`
  - [ ] Repository: `ListPublicRestaurants(ctx, filter)`
  - [ ] Model: `PublicRestaurantFilter`, `PublicRestaurant`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/restaurants/public/search` — Search public restaurants
  - [ ] Handler: `internal/handler/catalog_public_handler.go` — **NEW**
  - [ ] Service: `SearchPublicRestaurants(ctx, query)`
  - [ ] Repository: `SearchPublicRestaurants(ctx, query)`
  - [ ] Model: `SearchRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/restaurants/public/nearby` — Nearby restaurants
  - [ ] Handler: `internal/handler/catalog_public_handler.go` — **NEW**
  - [ ] Service: `FindNearbyRestaurants(ctx, lat, lng, radius)`
  - [ ] Repository: `FindNearbyRestaurants(ctx, lat, lng, radius)`
  - [ ] Model: `NearbyRestaurantsRequest`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 4: COMMERCE SERVICE (482 existing → ~502 target)

### 4.1 InventoryStockReservation

- [ ] `POST /api/v1/inventory/reserve` — Reserve stock
  - [ ] Handler: `internal/handler/inventory_handler.go` — **NEW**
  - [ ] Service: `ReserveStock(ctx, req)`
  - [ ] Repository: `ReserveStock(ctx, req)`
  - [ ] Model: `ReserveStockRequest`, `StockReservation`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/inventory/:id/reservation` — Get reservation status
  - [ ] Handler: `internal/handler/inventory_handler.go` — **NEW**
  - [ ] Service: `GetReservation(ctx, id)`
  - [ ] Repository: `GetReservation(ctx, id)`
  - [ ] Model: `StockReservation`
  - [ ] Unit test
  - [ ] Build passes

### 4.2 Delivery

- [ ] `GET /api/v1/deliveries` — List deliveries
  - [ ] Handler: `internal/handler/delivery_handler.go` — **NEW**
  - [ ] Service: `ListDeliveries(ctx, filter)`
  - [ ] Repository: `ListDeliveries(ctx, filter)`
  - [ ] Model: `DeliveryFilter`, `Delivery`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/deliveries` — Create delivery
  - [ ] Handler: `internal/handler/delivery_handler.go` — **NEW**
  - [ ] Service: `CreateDelivery(ctx, req)`
  - [ ] Repository: `CreateDelivery(ctx, req)`
  - [ ] Model: `CreateDeliveryRequest`, `Delivery`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/deliveries/:id` — Update delivery status
  - [ ] Handler: `internal/handler/delivery_handler.go` — **NEW**
  - [ ] Service: `UpdateDeliveryStatus(ctx, id, status)`
  - [ ] Repository: `UpdateDeliveryStatus(ctx, id, status)`
  - [ ] Model: `DeliveryStatusUpdate`
  - [ ] Unit test
  - [ ] Build passes

### 4.3 DeliveryPayment

- [ ] `POST /api/v1/delivery/payments` — Process delivery payment
  - [ ] Handler: `internal/handler/delivery_handler.go` — **NEW**
  - [ ] Service: `ProcessDeliveryPayment(ctx, req)`
  - [ ] Repository: `ProcessDeliveryPayment(ctx, req)`
  - [ ] Model: `DeliveryPaymentRequest`, `DeliveryPayment`
  - [ ] Unit test
  - [ ] Build passes

### 4.4 DeliveryTruthAlias

- [ ] `GET /api/v1/delivery/aliases` — List delivery aliases
  - [ ] Handler: `internal/handler/delivery_handler.go` — **NEW**
  - [ ] Service: `ListDeliveryAliases(ctx)`
  - [ ] Repository: `ListDeliveryAliases(ctx)`
  - [ ] Model: `DeliveryAlias`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/delivery/aliases/:id` — Update delivery alias
  - [ ] Handler: `internal/handler/delivery_handler.go` — **NEW**
  - [ ] Service: `UpdateDeliveryAlias(ctx, id, req)`
  - [ ] Repository: `UpdateDeliveryAlias(ctx, id, req)`
  - [ ] Model: `UpdateDeliveryAliasRequest`
  - [ ] Unit test
  - [ ] Build passes

### 4.5 CustomerOrder

- [ ] `GET /api/v1/customers/:id/orders` — Customer order history
  - [ ] Handler: `internal/handler/customer_order_handler.go` — **NEW**
  - [ ] Service: `GetCustomerOrders(ctx, customerID, filter)`
  - [ ] Repository: `GetCustomerOrders(ctx, customerID, filter)`
  - [ ] Model: `OrderFilter`, `Order`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 5: ENGAGEMENT SERVICE (77 existing → ~97 target)

### 5.1 ChatBot

- [ ] `POST /api/v1/chat/bot` — Chat with AI bot
  - [ ] Handler: `internal/handler/chat_bot_handler.go` — **NEW**
  - [ ] Service: `ProcessChat(ctx, req)`
  - [ ] Repository: `SaveChatMessage(ctx, msg)`
  - [ ] Model: `ChatRequest`, `ChatResponse`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/chat/bot/sessions` — List chat sessions
  - [ ] Handler: `internal/handler/chat_bot_handler.go` — **NEW**
  - [ ] Service: `ListChatSessions(ctx, userID)`
  - [ ] Repository: `ListChatSessions(ctx, userID)`
  - [ ] Model: `ChatSession`
  - [ ] Unit test
  - [ ] Build passes

### 5.2 LiveStream

- [ ] `GET /api/v1/live/stream/:serviceType/:id` — SSE stream
  - [ ] Handler: `internal/handler/live_stream_handler.go` — **NEW**
  - [ ] Service: `StreamEvents(ctx, serviceType, id)`
  - [ ] Repository: `SubscribeToStream(ctx, serviceType, id)`
  - [ ] Model: `StreamEvent`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/live/broadcast/:serviceType/:id` — Broadcast event
  - [ ] Handler: `internal/handler/live_stream_handler.go` — **NEW**
  - [ ] Service: `BroadcastEvent(ctx, serviceType, id, event)`
  - [ ] Repository: `PublishEvent(ctx, serviceType, id, event)`
  - [ ] Model: `BroadcastEvent`
  - [ ] Unit test
  - [ ] Build passes

### 5.3 SupportChat

- [ ] `GET /api/v1/support/chat/rooms` — List chat rooms
  - [ ] Handler: `internal/handler/support_chat_handler.go` — **NEW**
  - [ ] Service: `ListChatRooms(ctx, userID)`
  - [ ] Repository: `ListChatRooms(ctx, userID)`
  - [ ] Model: `ChatRoom`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/support/chat/rooms` — Create chat room
  - [ ] Handler: `internal/handler/support_chat_handler.go` — **NEW**
  - [ ] Service: `CreateChatRoom(ctx, req)`
  - [ ] Repository: `CreateChatRoom(ctx, req)`
  - [ ] Model: `CreateChatRoomRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/support/chat/rooms/:roomId/messages/:messageId/attachments` — Upload attachment
  - [ ] Handler: `internal/handler/support_chat_handler.go` — **NEW**
  - [ ] Service: `AddMessageAttachment(ctx, roomID, messageID, file)`
  - [ ] Repository: `AddMessageAttachment(ctx, roomID, messageID, file)`
  - [ ] Model: `MessageAttachment`
  - [ ] Unit test
  - [ ] Build passes

### 5.4 SupportTicket

- [ ] `GET /api/v1/support/tickets` — List support tickets
  - [ ] Handler: `internal/handler/support_ticket_handler.go` — **NEW**
  - [ ] Service: `ListSupportTickets(ctx, filter)`
  - [ ] Repository: `ListSupportTickets(ctx, filter)`
  - [ ] Model: `TicketFilter`, `SupportTicket`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/support/tickets` — Create support ticket
  - [ ] Handler: `internal/handler/support_ticket_handler.go` — **NEW**
  - [ ] Service: `CreateSupportTicket(ctx, req)`
  - [ ] Repository: `CreateSupportTicket(ctx, req)`
  - [ ] Model: `CreateSupportTicketRequest`
  - [ ] Unit test
  - [ ] Build passes

### 5.5 SurpriseMe

- [ ] `GET /api/v1/surprise/recommendations` — Surprise recommendations
  - [ ] Handler: `internal/handler/social_handler.go` — **NEW**
  - [ ] Service: `GetSurpriseRecommendations(ctx, userID)`
  - [ ] Repository: `GetSurpriseRecommendations(ctx, userID)`
  - [ ] Model: `SurpriseRecommendation`
  - [ ] Unit test
  - [ ] Build passes

### 5.6 Post (Social)

- [ ] `POST /api/v1/posts` — Create social post
  - [ ] Handler: `internal/handler/social_handler.go` — **NEW**
  - [ ] Service: `CreatePost(ctx, req)`
  - [ ] Repository: `CreatePost(ctx, post)`
  - [ ] Model: `CreatePostRequest`, `Post`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/posts/:id` — Get social post
  - [ ] Handler: `internal/handler/social_handler.go` — **NEW**
  - [ ] Service: `GetPost(ctx, id)`
  - [ ] Repository: `GetPost(ctx, id)`
  - [ ] Model: `Post`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/posts/:id` — Update social post
  - [ ] Handler: `internal/handler/social_handler.go` — **NEW**
  - [ ] Service: `UpdatePost(ctx, id, req)`
  - [ ] Repository: `UpdatePost(ctx, id, req)`
  - [ ] Model: `UpdatePostRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/posts/:id` — Delete social post
  - [ ] Handler: `internal/handler/social_handler.go` — **NEW**
  - [ ] Service: `DeletePost(ctx, id)`
  - [ ] Repository: `DeletePost(ctx, id)`
  - [ ] Unit test
  - [ ] Build passes

### 5.7 Recommendation

- [ ] `GET /api/v1/recommendations` — Get recommendations
  - [ ] Handler: `internal/handler/recommendation_handler.go` — **NEW**
  - [ ] Service: `GetRecommendations(ctx, userID)`
  - [ ] Repository: `GetRecommendations(ctx, userID)`
  - [ ] Model: `Recommendation`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 6: GATEWAY SERVICE (15 existing → ~35 target)

### 6.1 Gateway Routes

- [ ] `GET /api/v1/gateway/routes` — List routes
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `ListRoutes(ctx)`
  - [ ] Repository: `ListRoutes(ctx)`
  - [ ] Model: `Route`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/gateway/services` — Register service
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `RegisterService(ctx, req)`
  - [ ] Repository: `RegisterService(ctx, service)`
  - [ ] Model: `ServiceRegistration`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/gateway/services` — List services
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `ListServices(ctx)`
  - [ ] Repository: `ListServices(ctx)`
  - [ ] Model: `ServiceInfo`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/gateway/services/:id` — Update service
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `UpdateService(ctx, id, req)`
  - [ ] Repository: `UpdateService(ctx, id, req)`
  - [ ] Model: `UpdateServiceRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/gateway/services/:id` — Delete service
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `DeleteService(ctx, id)`
  - [ ] Repository: `DeleteService(ctx, id)`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 7: NOTIFICATION SERVICE (10 existing → ~30 target)

### 7.1 Notification Templates

- [ ] `POST /api/v1/notifications/templates` — Create template
  - [ ] Handler: `internal/handler/http/notification_handler.go`
  - [ ] Service: `CreateTemplate(ctx, req)`
  - [ ] Repository: `CreateTemplate(ctx, template)`
  - [ ] Model: `CreateTemplateRequest`, `NotificationTemplate`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/notifications/templates` — List templates
  - [ ] Handler: `internal/handler/http/notification_handler.go`
  - [ ] Service: `ListTemplates(ctx)`
  - [ ] Repository: `ListTemplates(ctx)`
  - [ ] Model: `NotificationTemplate`
  - [ ] Unit test
  - [ ] Build passes

### 7.2 Notification Channels

- [ ] `GET /api/v1/notifications/channels` — List channels
  - [ ] Handler: `internal/handler/http/notification_handler.go`
  - [ ] Service: `ListChannels(ctx)`
  - [ ] Repository: `ListChannels(ctx)`
  - [ ] Model: `NotificationChannel`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 8: PLATFORM-LIB SERVICE (9 existing → ~29 target)

### 8.1 CacheOps

- [ ] `GET /api/v1/cache/health` — Cache health
  - [ ] Handler: `internal/handler/cache_ops_handler.go` — **NEW**
  - [ ] Service: `GetCacheHealth(ctx)`
  - [ ] Repository: `CheckCacheHealth(ctx)`
  - [ ] Model: `CacheHealth`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/cache/stats` — Cache stats
  - [ ] Handler: `internal/handler/cache_ops_handler.go` — **NEW**
  - [ ] Service: `GetCacheStats(ctx)`
  - [ ] Repository: `GetCacheStats(ctx)`
  - [ ] Model: `CacheStats`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/cache/clear` — Clear all cache (ADMIN)
  - [ ] Handler: `internal/handler/cache_ops_handler.go` — **NEW**
  - [ ] Service: `ClearAllCache(ctx)`
  - [ ] Repository: `ClearAllCache(ctx)`
  - [ ] Model: none
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/cache/clear/*` — Clear cache pattern (ADMIN)
  - [ ] Handler: `internal/handler/cache_ops_handler.go` — **NEW**
  - [ ] Service: `ClearCachePattern(ctx, pattern)`
  - [ ] Repository: `ClearCachePattern(ctx, pattern)`
  - [ ] Model: `DLQFilter`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 9: TENANT SERVICE (0 existing → ~20 target)

### 9.1 Tenant Management

- [ ] `POST /api/v1/tenants` — Create tenant
  - [ ] Handler: `internal/handler/http/tenant_handler.go` — **NEW**
  - [ ] Service: `CreateTenant(ctx, req)`
  - [ ] Repository: `CreateTenant(ctx, tenant)`
  - [ ] Model: `CreateTenantRequest`, `Tenant`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/tenants` — List tenants
  - [ ] Handler: `internal/handler/http/tenant_handler.go` — **NEW**
  - [ ] Service: `ListTenants(ctx, filter)`
  - [ ] Repository: `ListTenants(ctx, filter)`
  - [ ] Model: `TenantFilter`, `Tenant`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/tenants/:id` — Get tenant
  - [ ] Handler: `internal/handler/http/tenant_handler.go` — **NEW**
  - [ ] Service: `GetTenant(ctx, id)`
  - [ ] Repository: `GetTenant(ctx, id)`
  - [ ] Model: `Tenant`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/tenants/:id` — Update tenant
  - [ ] Handler: `internal/handler/http/tenant_handler.go` — **NEW**
  - [ ] Service: `UpdateTenant(ctx, id, req)`
  - [ ] Repository: `UpdateTenant(ctx, id, req)`
  - [ ] Model: `UpdateTenantRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/tenants/:id` — Delete tenant
  - [ ] Handler: `internal/handler/http/tenant_handler.go` — **NEW**
  - [ ] Service: `DeleteTenant(ctx, id)`
  - [ ] Repository: `DeleteTenant(ctx, id)`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 10: GATEWAY SERVICE (15 existing → ~35 target)

### 10.1 Gateway Routing

- [ ] `GET /api/v1/gateway/routes` — List routes
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `ListRoutes(ctx)`
  - [ ] Repository: `ListRoutes(ctx)`
  - [ ] Model: `Route`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `POST /api/v1/gateway/services` — Register service
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `RegisterService(ctx, req)`
  - [ ] Repository: `RegisterService(ctx, service)`
  - [ ] Model: `ServiceRegistration`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/gateway/services` — List services
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `ListServices(ctx)`
  - [ ] Repository: `ListServices(ctx)`
  - [ ] Model: `ServiceInfo`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/gateway/services/:id` — Update service
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `UpdateService(ctx, id, req)`
  - [ ] Repository: `UpdateService(ctx, id, req)`
  - [ ] Model: `UpdateServiceRequest`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `DELETE /api/v1/gateway/services/:id` — Delete service
  - [ ] Handler: `internal/handler/gateway_handler.go`
  - [ ] Service: `DeleteService(ctx, id)`
  - [ ] Repository: `DeleteService(ctx, id)`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 11: IDENTITY SERVICE (86 existing → ~101 target)

### 11.1 CustomerAccount

- [ ] `GET /api/v1/customers/me/account` — Get customer account
  - [ ] Handler: `internal/handler/identity_handler.go` — **NEW**
  - [ ] Service: `GetCustomerAccount(ctx, userID)`
  - [ ] Repository: `GetCustomerAccount(ctx, userID)`
  - [ ] Model: `CustomerAccount`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/customers/me/account` — Update customer account
  - [ ] Handler: `internal/handler/identity_handler.go` — **NEW**
  - [ ] Service: `UpdateCustomerAccount(ctx, userID, req)`
  - [ ] Repository: `UpdateCustomerAccount(ctx, userID, req)`
  - [ ] Model: `UpdateAccountRequest`
  - [ ] Unit test
  - [ ] Build passes

### 11.2 CustomerSelf

- [ ] `GET /api/v1/customers/me` — Get current user profile
  - [ ] Handler: `internal/handler/identity_handler.go` — **NEW**
  - [ ] Service: `GetCustomerProfile(ctx, userID)`
  - [ ] Repository: `GetCustomerProfile(ctx, userID)`
  - [ ] Model: `CustomerProfile`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `PUT /api/v1/customers/me` — Update current user profile
  - [ ] Handler: `internal/handler/identity_handler.go` — **NEW**
  - [ ] Service: `UpdateCustomerProfile(ctx, userID, req)`
  - [ ] Repository: `UpdateCustomerProfile(ctx, userID, req)`
  - [ ] Model: `UpdateProfileRequest`
  - [ ] Unit test
  - [ ] Build passes

### 11.3 Jwks

- [ ] `GET /.well-known/jwks.json` — JWKS endpoint
  - [ ] Handler: `internal/handler/jwks_handler.go` — **NEW**
  - [ ] Service: `GetJWKS(ctx)`
  - [ ] Repository: `GetPublicKeyPEM()`
  - [ ] Model: `JWKSResponse`
  - [ ] Unit test
  - [ ] Build passes

### 11.4 KeyRotation

- [ ] `POST /api/v1/admin/jwt/refresh` — Rotate JWT keys
  - [ ] Handler: `internal/handler/key_rotation_handler.go` — **NEW**
  - [ ] Service: `RotateKeys(ctx)`
  - [ ] Repository: `RotateKeys(ctx)`
  - [ ] Model: `JWTKeyStatus`
  - [ ] Unit test
  - [ ] Build passes

- [ ] `GET /api/v1/admin/jwt/status` — JWT key status
  - [ ] Handler: `internal/handler/key_rotation_handler.go` — **NEW**
  - [ ] Service: `GetJWTKeyStatus(ctx)`
  - [ ] Repository: `GetKeyID()`
  - [ ] Model: `JWTKeyStatus`
  - [ ] Unit test
  - [ ] Build passes

---

## SECTION 12: PROGRESS TRACKING

| Service | Total Endpoints | Implemented | Remaining | % Complete |
|---------|-----------------|-------------|-----------|------------|
| admin | 247 | 237 | 10 | 96% |
| auth | 25 | 22 | 3 | 88% |
| catalog | 195 | 180 | 15 | 92% |
| commerce | 502 | 482 | 20 | 96% |
| engagement | 97 | 77 | 20 | 79% |
| gateway | 35 | 15 | 20 | 43% |
| identity | 101 | 86 | 15 | 85% |
| notification | 30 | 10 | 20 | 33% |
| platform-lib | 29 | 9 | 20 | 31% |
| tenant | 20 | 0 | 20 | 0% |
| **TOTAL** | **1,161** | **1,058** | **103** | **91%** |

---

## SECTION 13: SIGN-OFF

| Service | Tech Lead | Date | Status |
|---------|-----------|------|--------|
| admin | | | |
| auth | | | |
| catalog | | | |
| commerce | | | |
| engagement | | | |
| gateway | | | |
| identity | | | |
| notification | | | |
| platform-lib | | | |
| tenant | | | |

---

**Document Version:** 1.0  
**Next Review:** Upon completion of all checklist items
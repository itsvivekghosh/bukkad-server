package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Router sets up all HTTP routes for the identity service.
type Router struct {
	app *fiber.App
}

// NewRouter creates a new identity service router with all routes.
func NewRouter(
	authHandler *AuthHandler,
	customerHandler *CustomerHandler,
	referralHandler *ReferralHandler,
	deviceTokenHandler *DeviceTokenHandler,
	apiKeyHandler *ApiKeyHandler,
	fraudAuditHandler *FraudAuditHandler,
	tenantMembershipHandler *TenantMembershipHandler,
	healthHandler *HealthHandler,
	adminUserHandler *AdminUserHandler,
	affiliateHandler *AffiliateHandler,
	complianceHandler *ComplianceHandler,
	customerAccountHandler *CustomerAccountHandler,
	customerSelfHandler *CustomerSelfHandler,
	jwksHandler *JwksHandler,
	keyRotationHandler *KeyRotationHandler,
	platformHandler *PlatformHandler,
	tenantHandler *TenantHandler,
	authMiddleware fiber.Handler,
	authzMiddleware ...fiber.Handler,
) *Router {
	app := fiber.New()

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// applyAuthz attaches optional JWT authorization middleware to a protected group.
	applyAuthz := func(g fiber.Router) {
		for _, mw := range authzMiddleware {
			g.Use(mw)
		}
	}

	// Health
	app.Get("/health", healthHandler.Health)

	// Auth routes
	auth := app.Group("/api/v1/auth")
	if authMiddleware != nil {
		auth.Use(authMiddleware)
	}
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
	auth.Post("/logout", authHandler.Logout)
	auth.Post("/verify-email", authHandler.VerifyEmail)
	auth.Post("/change-password", authHandler.ChangePassword)
	auth.Post("/forgot-password", authHandler.ForgotPassword)
	auth.Post("/reset-password", authHandler.ResetPassword)

	// TOTP routes
	totp := auth.Group("/totp")
	totp.Post("/enroll", authHandler.EnrollTOTP)
	totp.Post("/confirm", authHandler.ConfirmTOTP)
	totp.Get("/status", authHandler.TOTPStatus)

	// Referral routes
	referral := app.Group("/api/v1/referral")
	referral.Post("/validate", referralHandler.ValidateReferralCode)
	referral.Post("/stats", referralHandler.GetReferralStats)

	// Device token routes
	deviceTokens := app.Group("/api/v1/device-tokens")
	deviceTokens.Post("", deviceTokenHandler.RegisterDeviceToken)
	deviceTokens.Get("", deviceTokenHandler.GetDeviceTokens)
	deviceTokens.Delete("/:id", deviceTokenHandler.DeleteDeviceToken)
	deviceTokens.Post("/deactivate-all", deviceTokenHandler.DeactivateAllTokens)

	// Push notification routes
	push := app.Group("/api/v1/notifications")
	push.Post("/push", deviceTokenHandler.SendPushNotification)

	// API key routes
	apiKeys := app.Group("/api/v1/api-keys")
	apiKeys.Post("", apiKeyHandler.CreateApiKey)
	apiKeys.Get("", apiKeyHandler.GetApiKeys)
	apiKeys.Delete("/:id", apiKeyHandler.RevokeApiKey)
	apiKeys.Put("/:id", apiKeyHandler.UpdateApiKey)

	// Admin user routes
	adminUsers := app.Group("/api/v1/admin/users")
	applyAuthz(adminUsers)
	adminUsers.Post("/owner", adminUserHandler.RegisterOwner)
	adminUsers.Post("/agent", adminUserHandler.RegisterAgent)
	adminUsers.Get("/:id", adminUserHandler.GetUser)

	// Affiliate routes (admin)
	affiliates := app.Group("/api/v1/admin/affiliate")
	applyAuthz(affiliates)
	affiliates.Get("/codes", affiliateHandler.ListAffiliateCodes)
	affiliates.Post("/codes", affiliateHandler.CreateAffiliateCode)
	affiliates.Post("/codes/:id/deactivate", affiliateHandler.DeactivateAffiliateCode)
	affiliates.Post("/record-signup", affiliateHandler.RecordSignup)

	// Compliance routes (admin)
	compliance := app.Group("/api/v1/admin/compliance")
	applyAuthz(compliance)
	compliance.Get("/audit", complianceHandler.GetAuditEvents)
	compliance.Post("/consent", complianceHandler.SetConsent)
	compliance.Get("/consent", complianceHandler.HasConsent)
	compliance.Post("/consent/withdraw", complianceHandler.WithdrawConsent)
	compliance.Get("/consents", complianceHandler.ListConsents)

	// GDPR export (public endpoint)
	export := app.Group("/api/v1/compliance")
	export.Post("/export", complianceHandler.ExportUserData)
	export.Delete("/users/:userID", complianceHandler.DeleteUserData)

	// Customer account routes
	customerAccounts := app.Group("/api/v1/customers")
	applyAuthz(customerAccounts)
	customerAccounts.Get("/:id/addresses", customerAccountHandler.GetAddresses)
	customerAccounts.Post("/:id/addresses", customerAccountHandler.AddAddress)

	// Customer self routes
	customerSelf := app.Group("/api/v1/customers/me")
	applyAuthz(customerSelf)
	customerSelf.Get("/devices", customerSelfHandler.GetMyDevices)
	customerSelf.Delete("/devices/:id", customerSelfHandler.DeleteMyDevice)
	customerSelf.Get("/addresses", customerSelfHandler.GetMyAddresses)
	customerSelf.Post("/addresses", customerSelfHandler.AddMyAddress)
	customerSelf.Put("/addresses/:id/set-default", customerSelfHandler.SetDefaultMyAddress)
	customerSelf.Put("/addresses/:id", customerSelfHandler.UpdateMyAddress)
	customerSelf.Delete("/addresses/:id", customerSelfHandler.DeleteMyAddress)
	customerSelf.Get("/referral", customerSelfHandler.GetMyReferral)

	// JWKS endpoint
	app.Get("/.well-known/jwks.json", jwksHandler.GetJWKS)

	// Key rotation routes (admin)
	keyRotation := app.Group("/api/v1/admin/keys")
	applyAuthz(keyRotation)
	keyRotation.Post("/rotate", keyRotationHandler.RotateKeys)
	keyRotation.Get("/status", keyRotationHandler.GetStatus)
	keyRotation.Post("/refresh", keyRotationHandler.RefreshKeys)

	// Platform routes
	platform := app.Group("/api/v1/platform")
	platform.Get("/info", platformHandler.GetPlatformInfo)
	platform.Get("/cities", platformHandler.GetCities)
	platform.Get("/tenants", platformHandler.GetTenants)

	// Tenant routes (admin)
	tenants := app.Group("/api/v1/admin/tenants")
	applyAuthz(tenants)
	tenants.Post("", tenantMembershipHandler.CreateTenant)
	tenants.Get("", tenantMembershipHandler.ListTenants)
	tenants.Get("/:id", tenantHandler.GetTenant)
	tenants.Put("/:id", tenantMembershipHandler.UpdateTenant)
	tenants.Delete("/:id", tenantMembershipHandler.DeactivateTenant)
	tenants.Get("/:id/domains", tenantHandler.GetTenantDomains)
	tenants.Get("/by-domain/:domain", tenantHandler.GetTenantByDomain)
	tenants.Post("/:id/verify-domain", tenantHandler.VerifyDomain)
	tenants.Get("/:id/features", tenantHandler.GetTenantFeatures)

	// Membership plan routes (admin)
	plans := app.Group("/api/v1/admin/membership/plans")
	applyAuthz(plans)
	plans.Post("", tenantMembershipHandler.CreatePlan)
	plans.Get("", tenantMembershipHandler.ListActivePlans)

	// Membership routes (customer)
	membership := app.Group("/api/v1/membership")
	applyAuthz(membership)
	membership.Post("/subscribe", tenantMembershipHandler.SubscribeCustomer)
	membership.Get("/me", tenantMembershipHandler.GetMyMembership)
	membership.Post("/renew", tenantMembershipHandler.RenewMembership)
	membership.Post("/cancel", tenantMembershipHandler.CancelMembership)
	membership.Get("/benefits", tenantMembershipHandler.GetMembershipBenefits)

	// Customer routes
	customers := app.Group("/api/v1/customers")
	applyAuthz(customers)
	customers.Get("/profile", customerHandler.GetProfile)
	customers.Put("/profile", customerHandler.UpdateProfile)
	customers.Get("/me/favorites", customerHandler.GetFavorites)
	customers.Post("/me/favorites", customerHandler.AddFavorite)
	customers.Delete("/me/favorites/:restaurantID", customerHandler.RemoveFavorite)

	// Java parity - Customer self addresses
	customers.Get("/addresses", customerSelfHandler.GetMyAddresses)
	customers.Post("/addresses", customerSelfHandler.AddMyAddress)
	customers.Put("/addresses/:id", customerSelfHandler.UpdateMyAddress)
	customers.Put("/addresses/:id/set-default", customerSelfHandler.SetDefaultMyAddress)
	customers.Delete("/addresses/:id", customerSelfHandler.DeleteMyAddress)
	customers.Get("/referral", customerSelfHandler.GetMyReferral)

	// Java parity - Favorites (customer)
	customers.Post("/:id/favorites", customerHandler.AddFavorite)
	customers.Delete("/:id/favorites/:restaurantID", customerHandler.RemoveFavorite)
	customers.Get("/:id/favorites", customerHandler.GetFavorites)

	// Java parity - Consent
	customers.Post("/:id/consent", complianceHandler.SetConsent)
	customers.Get("/:id/consent/:type", complianceHandler.HasConsent)

	// Java parity - Compliance
	app.Get("/api/v1/compliance/consents", complianceHandler.ListConsents)
	app.Put("/api/v1/compliance/consents/:id", complianceHandler.SetConsent)
	app.Delete("/api/v1/compliance/consents/:id", complianceHandler.WithdrawConsent)
	app.Get("/api/v1/compliance/consents/:id/satisfied", complianceHandler.HasConsent)

	// Java parity - JWT status/refresh
	app.Get("/api/v1/admin/jwt/status", keyRotationHandler.GetStatus)
	app.Post("/api/v1/admin/jwt/refresh", keyRotationHandler.RefreshKeys)

	// Java parity - Affiliate
	app.Get("/api/v1/affiliate/codes", affiliateHandler.ListCodes)
	app.Post("/api/v1/affiliate/codes", affiliateHandler.CreateCode)
	app.Put("/api/v1/affiliate/codes/:id", affiliateHandler.UpdateCode)
	app.Delete("/api/v1/affiliate/codes/:id", affiliateHandler.DeleteCode)
	app.Get("/api/v1/affiliate/codes/:id/stats", affiliateHandler.GetCodeStats)
	app.Post("/api/v1/affiliate/track", affiliateHandler.TrackReferral)

	// Java parity - Device tokens
	app.Post("/api/v1/customers/device-tokens", customerSelfHandler.GetMyDevices)
	app.Get("/api/v1/customers/device-tokens", customerSelfHandler.GetMyDevices)
	app.Delete("/api/v1/customers/device-tokens", customerSelfHandler.DeleteMyDevice)

	// Java parity - Notification preferences
	app.Put("/api/v1/customers/notification-preferences", customerHandler.UpdateProfile)
	app.Get("/api/v1/customers/notification-preferences", customerHandler.GetProfile)

	// Java parity - Membership
	app.Get("/api/v1/customers/membership/status", tenantMembershipHandler.GetMembershipStatus)
	app.Get("/api/v1/customers/membership/plans", tenantMembershipHandler.GetMembershipPlans)
	app.Get("/api/v1/customers/profile/:id", customerHandler.GetProfile)
	app.Post("/api/v1/customers/compliance/export", complianceHandler.ExportUserData)
	app.Get("/api/v1/customers/data-export", complianceHandler.ExportUserData)

	// Java parity - MFA/TOTP
	app.Post("/api/v1/auth/mfa/verify", authHandler.Login)
	app.Post("/api/v1/internal/verify", authHandler.Login)

	// Java parity - Membership plans
	app.Get("/api/v1/membership/plans", tenantMembershipHandler.GetMembershipPlans)

	// Java parity - Tenants
	app.Get("/api/v1/tenants", tenantHandler.GetTenants)
	app.Post("/api/v1/tenants", tenantHandler.GetTenants)
	app.Get("/api/v1/tenants/by-domain", tenantHandler.GetTenantByDomain)
	app.Get("/api/v1/tenants/:id/verify-domain", tenantHandler.VerifyDomain)
	app.Get("/api/v1/tenants/:id/features/:feature", tenantHandler.GetTenantFeatures)
	app.Put("/api/v1/tenants/:id/features/:feature", tenantHandler.GetTenantFeatures)

	// Java parity - Platform
	app.Get("/api/v1/platform/tenants/:id", platformHandler.GetPlatformInfo)

	// Java parity - Internal admin users
	app.Get("/api/v1/internal/admin/users", adminUserHandler.GetUser)
	app.Get("/api/v1/internal/admin/users/:id", adminUserHandler.GetUser)
	app.Put("/api/v1/internal/admin/users/:id/verify", adminUserHandler.UpdateUser)
	app.Put("/api/v1/internal/admin/users/:id/activate", adminUserHandler.UpdateUser)
	app.Put("/api/v1/internal/admin/users/:id/deactivate", adminUserHandler.UpdateUser)
	app.Post("/api/v1/internal/admin/users/:id/erase", adminUserHandler.UpdateUser)

	// Java parity - Favorites
	app.Post("/api/v1/customers/favorites/:id", customerHandler.AddFavorite)
	app.Get("/api/v1/customers/favorites", customerHandler.GetFavorites)

	return &Router{app: app}
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}

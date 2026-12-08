package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/identity/internal/handler"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/bhukkad/identity/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/outbox"
	"github.com/bhukkad/platform/redis"
	"github.com/bhukkad/platform/secrets"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

func main() {
	ctx := context.Background()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Database connection
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = config.GetDatabaseDSN(cfg.Database)
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB := stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

	// Redis connection
	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		slog.Warn("failed to connect to Redis, continuing without cache", "error", err)
	}

	// Secret manager
	secretManager := secrets.NewEnvFileSecretManager()

	// Outbox
	outboxRepo := outbox.NewSQLRepository(sqlDB)
	outboxClient := outbox.NewClient(outboxRepo)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	affiliateRepo := repository.NewAffiliateRepository(db)
	complianceRepo := repository.NewComplianceRepository(db)
	jwtRepo := repository.NewJWTRepository(db)
	tenantRepo := repository.NewTenantRepository(db)
	platformRepo := repository.NewPlatformRepository(db)
	notificationPrefsRepo := repository.NewNotificationPreferencesRepository(db)
	_ = repository.NewApiKeyRepository(db)

	// Initialize services
	userService := service.NewUserService(userRepo)
	identityService := service.NewIdentityService(userRepo, refreshTokenRepo, affiliateRepo, outboxClient, db)
	refreshTokenService := service.NewRefreshTokenService(refreshTokenRepo, redisClient, db)
	affiliateService := service.NewAffiliateService(affiliateRepo)
	complianceService := service.NewComplianceService(complianceRepo)
	jwtService := service.NewJWTService(jwtRepo)
	platformService := service.NewPlatformService(platformRepo, tenantRepo)
	referralService := service.NewReferralService(affiliateRepo)
	_ = service.NewTotpService(userRepo, db)
	_ = service.NewIdentityEventPublisher(outboxClient)
	rsaSigningKeys := service.NewRsaSigningKeys(secretManager, &cfg.JWT)
	_ = service.NewCustomUserDetailsService(userRepo)
	notificationPrefsService := service.NewNotificationPreferencesService(notificationPrefsRepo)
	devAdminBootstrap := service.NewDevAdminBootstrap(db, userRepo, affiliateRepo)

	// Initialize RSA signing keys
	if err := rsaSigningKeys.Initialize(ctx); err != nil {
		slog.Error("failed to initialize RSA signing keys", "error", err)
		os.Exit(1)
	}

	// Initialize JWT repository with keys
	jwtRepo.InitializeKeys(rsaSigningKeys.GetPrivateKey(), rsaSigningKeys.GetPublicKey(), rsaSigningKeys.GetKeyID())

	// Initialize JWKS manager for auth middleware
	jwksURL := cfg.JWT.JWKSURL
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}
	err = auth.InitJWKSManager(jwksURL, cfg.JWT.Issuer, cfg.JWT.Audience)
	if err != nil {
		slog.Warn("failed to initialize JWKS manager, using local validation", "error", err)
	}

	// Run dev admin bootstrap (only in development)
	if err := devAdminBootstrap.Initialize(ctx); err != nil {
		slog.Warn("dev admin bootstrap failed", "error", err)
	}

	// Fiber app
	app := fiber.New(fiber.Config{
		Prefork:     true,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimit.RequestsPerSecond,
		Expiration: cfg.RateLimit.Window,
	}))
	app.Use(cors.New())

	// Observability
	_, obsShutdown, err := observability.SetupObservability("identity-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	app.Get("/metrics", observability.FiberMetricsHandler())

	// Health endpoints
	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	affiliateHandler := handler.NewAffiliateHandler(affiliateService)
	complianceHandler := handler.NewComplianceHandler(complianceService)
	tenantHandler := handler.NewTenantHandler(platformService)
	jwksHandler := handler.NewJwksHandler(jwtService)
	keyRotationHandler := handler.NewKeyRotationHandler(jwtService)
	platformHandler := handler.NewPlatformHandler(platformService)
	customerHandler := handler.NewCustomerHandler(identityService)
	customerSelfHandler := handler.NewCustomerSelfHandler(userService, identityService, referralService, complianceService, refreshTokenService)
	customerAccountHandler := handler.NewCustomerAccountHandler(userService, complianceService, refreshTokenService, notificationPrefsService)

	// Register routes
	api := app.Group("/api/v1")

	// Auth endpoints (public)
	authGroup := api.Group("/auth")
	authGroup.Post("/register", register)
	authGroup.Post("/login", login)
	authGroup.Post("/refresh", refreshToken)
	authGroup.Post("/forgot-password", forgotPassword)
	authGroup.Post("/reset-password", resetPassword)
	authGroup.Post("/verify-email", verifyEmail)
	authGroup.Post("/mfa/verify", verifyMFA)

	// Protected auth endpoints
	protectedAuth := authGroup.Group("", auth.AuthMiddleware())
	protectedAuth.Post("/logout", logout)
	protectedAuth.Post("/change-password", changePassword)
	protectedAuth.Post("/totp/enroll", enrollTOTP)
	protectedAuth.Post("/totp/confirm", confirmTOTP)

	// Internal service verification
	app.Post("/api/v1/internal/verify", internalVerify)

	// JWKS endpoints (public)
	app.Get("/.well-known/jwks.json", jwksHandler.GetJWKS)
	app.Get("/well-known/jwks.json", jwksHandler.GetJWKS)

	// Register handler routes
	userHandler.RegisterRoutes(api)
	affiliateHandler.RegisterRoutes(api)
	complianceHandler.RegisterRoutes(api)
	tenantHandler.RegisterRoutes(api)
	keyRotationHandler.RegisterRoutes(api)
	platformHandler.RegisterRoutes(api)
	customerHandler.RegisterRoutes(api)
	customerSelfHandler.RegisterRoutes(api)
	customerAccountHandler.RegisterRoutes(api)

	// Customer profile endpoints (protected)
	customerProfile := api.Group("/customers", auth.AuthMiddleware())
	customerProfile.Get("/profile", getProfile)
	customerProfile.Put("/profile", updateProfile)
	customerProfile.Get("/profile/:customerId", getProfileByID)
	customerProfile.Get("/membership/status", getMembershipStatus)
	customerProfile.Get("/membership/plans", getMembershipPlans)
	customerProfile.Get("/notification-preferences", getNotificationPreferences)
	customerProfile.Put("/notification-preferences", updateNotificationPreferences)
	customerProfile.Get("/device-tokens", listDeviceTokens)
	customerProfile.Post("/device-tokens", createDeviceToken)
	customerProfile.Delete("/device-tokens", deleteDeviceToken)
	customerProfile.Get("/referral", getReferralInfo)
	customerProfile.Get("/data-export", getDataExport)
	customerProfile.Post("/compliance/export", exportCustomerCompliance)

	// Addresses
	addresses := customerProfile.Group("/addresses")
	addresses.Get("/", listAddresses)
	addresses.Post("/", createAddress)
	addresses.Put("/:addressId", updateAddress)
	addresses.Put("/:addressId/set-default", setDefaultAddress)
	addresses.Delete("/:addressId", deleteAddress)

	// Top-level aliases
	app.Get("/api/v1/membership/plans", auth.AuthMiddleware(), getMembershipPlans)
	app.Get("/api/v1/customers/favorites", auth.AuthMiddleware(), getFavorites)
	app.Post("/api/v1/customers/favorites/:restaurantId", auth.AuthMiddleware(), addFavorite)
	app.Delete("/api/v1/customers/favorites/:restaurantId", auth.AuthMiddleware(), deleteFavorite)

	// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		slog.Info("starting identity service", "port", port)
		if err := app.Listen(":" + port); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down identity service...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	app.ShutdownWithTimeout(60 * time.Second)
	_ = shutdownCtx
}

// Legacy handler functions (to be migrated to handlers)
func register(c *fiber.Ctx) error {
	// Implementation kept for backward compatibility
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func login(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func refreshToken(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func forgotPassword(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func resetPassword(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func verifyEmail(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func verifyMFA(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func logout(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func changePassword(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func enrollTOTP(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func confirmTOTP(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func internalVerify(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getProfile(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func updateProfile(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getProfileByID(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getMembershipStatus(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getMembershipPlans(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getNotificationPreferences(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func updateNotificationPreferences(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func listDeviceTokens(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func createDeviceToken(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func deleteDeviceToken(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getReferralInfo(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getDataExport(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func exportCustomerCompliance(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func listAddresses(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func createAddress(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func updateAddress(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func setDefaultAddress(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func deleteAddress(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func addFavorite(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func getFavorites(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

func deleteFavorite(c *fiber.Ctx) error {
	return c.Status(501).JSON(fiber.Map{"error": "not implemented - use service layer"})
}

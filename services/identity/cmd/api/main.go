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
	"go.uber.org/zap"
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

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Redis connection
	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		slog.Warn("failed to connect to Redis, continuing without cache", "error", err)
	}

	// Secret manager
	secretManager := secrets.NewSecretsManager(logger)
	envBackend := secrets.NewEnvSecretsBackend("BHUKKAD_", logger)
	secretManager.RegisterBackend("env", envBackend)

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
	// Initialize services
	userService := service.NewUserService(userRepo)
	identityService := service.NewIdentityService(userRepo, refreshTokenRepo, affiliateRepo, outboxClient, db)
	refreshTokenService := service.NewRefreshTokenService(refreshTokenRepo, redisClient, db)
	affiliateService := service.NewAffiliateService(affiliateRepo)
	complianceService := service.NewComplianceService(complianceRepo)
	jwtService := service.NewJWTService(jwtRepo)
	platformService := service.NewPlatformService(platformRepo, tenantRepo)
	referralService := service.NewReferralService(affiliateRepo)
	totpService := service.NewTotpService(userRepo, db)
	identityService.SetJWTService(jwtService)
	identityService.SetTotpService(totpService)
	rsaSigningKeys := service.NewRsaSigningKeys(secretManager, &cfg.JWT)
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
		Prefork:      true,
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
	customerHandler := handler.NewCustomerHandler(identityService, complianceService, userService)
	customerSelfHandler := handler.NewCustomerSelfHandler(userService, identityService, referralService, complianceService, refreshTokenService)
	customerAccountHandler := handler.NewCustomerAccountHandler(userService, complianceService, refreshTokenService, notificationPrefsService)
	membershipHandler := handler.NewMembershipHandler(platformService)

	// Register routes
	api := app.Group("/api/v1")

	// Auth endpoints (public)
	authGroup := api.Group("/auth")
	authGroup.Post("/register", customerSelfHandler.Register)
	authGroup.Post("/login", customerSelfHandler.Login)
	authGroup.Post("/refresh", customerSelfHandler.Refresh)
	authGroup.Post("/refresh-token", customerSelfHandler.Refresh)
	authGroup.Post("/forgot-password", customerSelfHandler.ForgotPassword)
	authGroup.Post("/reset-password", customerSelfHandler.ResetPassword)
	authGroup.Post("/verify-email", customerSelfHandler.VerifyEmail)
	authGroup.Post("/mfa/verify", customerSelfHandler.VerifyMFA)

	// Protected auth endpoints
	protectedAuth := authGroup.Group("", auth.AuthMiddleware())
	protectedAuth.Post("/logout", customerSelfHandler.Logout)
	protectedAuth.Post("/change-password", customerSelfHandler.ChangePassword)
	protectedAuth.Post("/totp/enroll", customerSelfHandler.EnrollTOTP)
	protectedAuth.Post("/totp/confirm", customerSelfHandler.ConfirmTOTP)

	// Internal service verification
	app.Post("/api/v1/internal/verify", userHandler.VerifyUser)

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
	membershipHandler.RegisterRoutes(api)

	// Customer profile endpoints (protected)
	customerProfile := api.Group("/customers", auth.AuthMiddleware())
	customerProfile.Get("/profile", customerSelfHandler.GetProfile)
	customerProfile.Put("/profile", customerSelfHandler.UpdateProfile)
	customerProfile.Get("/profile/:customerId", userHandler.GetUserByID)
	customerProfile.Post("/membership/subscribe", membershipHandler.SubscribeMembership)
	customerProfile.Get("/membership/status", customerAccountHandler.GetMembershipStatus)
	customerProfile.Get("/membership/plans", customerAccountHandler.GetMembershipStatus)
	customerProfile.Get("/notification-preferences", customerAccountHandler.GetNotificationPreferences)
	customerProfile.Put("/notification-preferences", customerAccountHandler.UpdateNotificationPreferences)
	customerProfile.Get("/device-tokens", customerAccountHandler.GetNotificationPreferences)
	customerProfile.Post("/device-tokens", customerAccountHandler.UpdateNotificationPreferences)
	customerProfile.Delete("/device-tokens", customerAccountHandler.GetNotificationPreferences)
	customerProfile.Get("/referral", customerSelfHandler.GetReferralInfo)
	customerProfile.Delete("/account", customerSelfHandler.DeleteAccount)
	customerProfile.Get("/data-export", customerSelfHandler.GetDataExport)
	customerProfile.Post("/compliance/export", customerAccountHandler.ExportCompliance)

	// Addresses
	addresses := customerProfile.Group("/addresses")
	addresses.Get("/", customerSelfHandler.ListAddresses)
	addresses.Post("/", customerSelfHandler.CreateAddress)
	addresses.Put("/:addressId", customerSelfHandler.UpdateAddress)
	addresses.Put("/:addressId/set-default", customerSelfHandler.SetDefaultAddress)
	addresses.Delete("/:addressId", customerSelfHandler.DeleteAddress)

	// Top-level aliases
	app.Get("/api/v1/membership/plans", auth.AuthMiddleware(), customerAccountHandler.GetMembershipStatus)
	app.Get("/api/v1/customers/favorites", auth.AuthMiddleware(), customerSelfHandler.GetFavorites)
	app.Post("/api/v1/customers/favorites/:restaurantId", auth.AuthMiddleware(), customerSelfHandler.AddFavorite)
	app.Delete("/api/v1/customers/favorites/:restaurantId", auth.AuthMiddleware(), customerSelfHandler.DeleteFavorite)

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

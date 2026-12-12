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
	"github.com/bhukkad/platform/auth/jwt"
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

	slog.Info("config loaded")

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

	slog.Info("database connected")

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
	} else {
		defer redisClient.Close()
		slog.Info("redis connected")
	}

	// Secret manager
	secretManager := secrets.NewSecretsManager(logger)
	envBackend := secrets.NewEnvSecretsBackend("BHUKKAD_", logger)
	secretManager.RegisterBackend("env", envBackend)

	slog.Info("secrets initialized")

	// Outbox
	outboxRepo := outbox.NewSQLRepository(sqlDB)
	outboxClient := outbox.NewClient(outboxRepo)

	slog.Info("outbox initialized")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	affiliateRepo := repository.NewAffiliateRepository(db)
	complianceRepo := repository.NewComplianceRepository(db)
	jwtRepo := repository.NewJWTRepository(db)
	tenantRepo := repository.NewTenantRepository(db)
	platformRepo := repository.NewPlatformRepository(db)
	notificationPrefsRepo := repository.NewNotificationPreferencesRepository(db)

	slog.Info("repositories initialized")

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

	slog.Info("services initialized")

	// Initialize RSA signing keys
	if err := rsaSigningKeys.Initialize(ctx); err != nil {
		slog.Error("failed to initialize RSA signing keys", "error", err)
		os.Exit(1)
	}

	slog.Info("RSA keys initialized")

	// Initialize JWT repository with keys
	jwtRepo.InitializeKeys(rsaSigningKeys.GetPrivateKey(), rsaSigningKeys.GetPublicKey(), rsaSigningKeys.GetKeyID())

	slog.Info("JWT repo initialized")

	// Fiber app
	app := fiber.New(fiber.Config{
		Prefork:      false,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	// Initialize JWKS manager for auth middleware with local keys
	jwksManager := jwt.NewJWKSManagerLocal(rsaSigningKeys.GetKeyID(), rsaSigningKeys.GetPrivateKey(), cfg.JWT.Issuer, cfg.JWT.Audience)
	jwt.SetJWKSManager(jwksManager)

	// Also set the JWKS URL for the .well-known endpoint
	app.Get("/.well-known/jwks.json", func(c *fiber.Ctx) error {
		return c.JSON(jwksManager.GetJWKS())
	})

	// Health check endpoints (before middleware)
	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Run dev admin bootstrap (only in development)
	if err := devAdminBootstrap.Initialize(ctx); err != nil {
		slog.Warn("dev admin bootstrap failed", "error", err)
	}

	slog.Info("dev admin bootstrap complete")

	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimit.RequestsPerSecond,
		Expiration: cfg.RateLimit.Window,
	}))
	app.Use(cors.New())

	slog.Info("middleware registered")

	// Observability
	slog.Info("setting up observability...")
	_, obsShutdown, err := observability.SetupObservability("identity-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	slog.Info("observability setup complete")

	// Register routes
	router := app.Group("/api/v1")
	handler.NewUserHandler(userService).RegisterRoutes(router)
	handler.NewCustomerHandler(identityService, complianceService, userService).RegisterRoutes(router)
	handler.NewCustomerSelfHandler(userService, identityService, referralService, complianceService, refreshTokenService).RegisterRoutes(router)
	handler.NewCustomerAccountHandler(userService, complianceService, refreshTokenService, notificationPrefsService).RegisterRoutes(router)
	handler.NewComplianceHandler(complianceService).RegisterRoutes(router)
	handler.NewTenantHandler(platformService).RegisterRoutes(router)
	handler.NewAffiliateHandler(affiliateService).RegisterRoutes(router)
	handler.NewJwksHandler(jwtService).RegisterRoutes(router)
	handler.NewKeyRotationHandler(jwtService).RegisterRoutes(router)
	handler.NewPlatformHandler(platformService).RegisterRoutes(router)
	membershipHandler := handler.NewMembershipHandler(platformService)
	membershipHandler.RegisterRoutes(router)
	router.Post("/customers/membership/subscribe", auth.AuthMiddleware(), membershipHandler.SubscribeMembership)
	handler.NewAuthHandler(identityService, userService, refreshTokenService).RegisterRoutes(router)

	slog.Info("routes registered")

	// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := app.Listen(":" + port); err != nil {
			slog.Error("server error", "error", err)
		}
	}()

	slog.Info("server started")

	// Block until shutdown signal (otherwise main returns and the
	// goroutine server dies immediately).
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	sig := <-shutdown
	slog.Info("received signal, shutting down gracefully...", "signal", sig)
	obsShutdown()
}

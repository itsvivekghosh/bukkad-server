package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/identity/internal/handler"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/bhukkad/identity/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/database"
	"github.com/bhukkad/platform/metrics"
	"github.com/bhukkad/platform/observability"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	"github.com/bhukkad/platform/outbox"
	"github.com/bhukkad/platform/ratelimit"
	"github.com/bhukkad/platform/redis"
	"github.com/bhukkad/platform/secrets"
	"github.com/bhukkad/platform/security"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"

	pmiddleware "github.com/bhukkad/platform/middleware"
	platformRuntime "github.com/bhukkad/platform/runtime"
)

func main() {
	// Initialize GC tuning for 100K TPS
	platformRuntime.InitGC()

	ctx := context.Background()

	// Initialize logger
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "file",
		LogDir:      os.Getenv("LOG_DIR"),
		ServiceName: "identity-service",
	})
	defer log.Shutdown()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.ErrorContext(ctx, "failed to load config", "error", err)
		os.Exit(1)
	}

	log.InfoContext(ctx, "config loaded")

	// Database connection with 500 connections for 100K TPS
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = config.GetDatabaseDSN(cfg.Database)
	}
	maxConns, minConns := database.PoolBudgetFromEnv("IDENTITY_DB_MAX_CONNS", 500, false)
	db, err := database.NewPoolFromDSNWithConfig(ctx, dsn, database.PoolConfig{
		MaxConns:          maxConns,
		MinConns:          minConns,
		MaxConnLifetime:   30 * time.Minute,
		MaxConnIdleTime:   5 * time.Minute,
		PrepareThreshold:  5,
		StmtCacheSize:     1000,
		ReadReplicaDSNs:   getReadReplicaDSNs(),
		ReadReplicaWeight: []int{1, 1, 1},
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	log.InfoContext(ctx, "database connected")

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB := stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

	// Redis connection
	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		log.WarnContext(ctx, "failed to connect to Redis, continuing without cache", "error", err)
	} else {
		defer redisClient.Close()
		auth.SetTokenDenylist(auth.NewTokenDenylist(redisClient))
		log.InfoContext(ctx, "redis connected")
	}

	// Initialize multi-level cache (L1 local -> L2 Redis)
	var multiLevelCache *cache.MultiLevelCache
	if redisClient != nil {
		localCache := cache.NewLocalCache(10000, time.Minute, nil)
		redisCache := cache.NewRedisCache(redisClient, "identity", 5*time.Minute)
		multiLevelCache = cache.NewMultiLevelCache(localCache, redisCache)
		log.InfoContext(ctx, "multi-level cache initialized")
	}

	// Initialize ABAC policy engine (Phase 3A)
	if redisClient != nil && os.Getenv("AUTHZ_ENABLED") == "true" {
		policyStore := authz.NewRedisPolicyStore(redisClient)
		authzEngine := authz.NewPolicyEngine(policyStore)
		log.InfoContext(ctx, "authz ABAC engine enabled (Redis policy store)")
		_ = authzEngine
	}

	// Secret manager
	secretsLogger, _ := zap.NewProduction()
	defer secretsLogger.Sync()
	secretManager := secrets.NewSecretsManager(secretsLogger)
	envBackend := secrets.NewEnvSecretsBackend("BHUKKAD_", secretsLogger)
	secretManager.RegisterBackend("env", envBackend)

	// Vault backend (optional): when VAULT_ADDR is set, secrets (incl. the JWT
	// signing key loaded by RsaSigningKeys) come from Vault KV instead of env.
	// SetSecret/GetSecret then go through SecretsManager default backend.
	if vaultAddr := os.Getenv("VAULT_ADDR"); vaultAddr != "" {
		vaultBackend, verr := secrets.NewVaultBackend(ctx, secrets.VaultConfig{
			Address:    vaultAddr,
			Token:      os.Getenv("VAULT_TOKEN"),
			AuthMethod: "token",
			MountPath:  os.Getenv("VAULT_KV_MOUNT"),
			Logger:     secretsLogger,
		})
			if verr != nil {
				log.ErrorContext(ctx, "failed to initialize Vault secrets backend", "error", verr)
				os.Exit(1)
			}
			secretManager.RegisterBackend("vault", vaultBackend)
			if err := secretManager.SetDefaultBackend("vault"); err != nil {
				log.ErrorContext(ctx, "failed to set Vault as default backend", "error", err)
				os.Exit(1)
			}
			log.InfoContext(ctx, "vault secrets backend enabled", "addr", vaultAddr)
		}

	log.InfoContext(ctx, "secrets initialized")

	// Outbox
	outboxRepo := outbox.NewSQLRepository(sqlDB)
	outboxClient := outbox.NewClient(outboxRepo)

	log.InfoContext(ctx, "outbox initialized")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	refreshTokenRepo := repository.NewRefreshTokenRepository(db)
	affiliateRepo := repository.NewAffiliateRepository(db)
	complianceRepo := repository.NewComplianceRepository(db)
	jwtRepo := repository.NewJWTRepository(db)
	tenantRepo := repository.NewTenantRepository(db)
	platformRepo := repository.NewPlatformRepository(db)
	notificationPrefsRepo := repository.NewNotificationPreferencesRepository(db)

	log.InfoContext(ctx, "repositories initialized")

	// Initialize services
	userService := service.NewUserService(userRepo, db)
	identityService := service.NewIdentityService(userRepo, refreshTokenRepo, affiliateRepo, outboxClient, db)
	refreshTokenService := service.NewRefreshTokenService(refreshTokenRepo, multiLevelCache, db)
	affiliateService := service.NewAffiliateService(affiliateRepo)
	complianceService := service.NewComplianceService(complianceRepo)
	jwtService := service.NewJWTService(jwtRepo)
	platformService := service.NewPlatformService(platformRepo, tenantRepo, db)
	referralService := service.NewReferralService(affiliateRepo)
	totpService := service.NewTotpService(userRepo, db)
	identityService.SetJWTService(jwtService)
	identityService.SetTotpService(totpService)
	rsaSigningKeys := service.NewRsaSigningKeys(secretManager, &cfg.JWT)
	notificationPrefsService := service.NewNotificationPreferencesService(notificationPrefsRepo)
	devAdminBootstrap := service.NewDevAdminBootstrap(db, userRepo, affiliateRepo)

	log.InfoContext(ctx, "services initialized")

	// Initialize RSA signing keys
	if err := rsaSigningKeys.Initialize(ctx); err != nil {
		log.ErrorContext(ctx, "failed to initialize RSA signing keys", "error", err)
		os.Exit(1)
	}

	log.InfoContext(ctx, "RSA keys initialized")

	// Initialize JWT repository with keys
	jwtRepo.InitializeKeys(rsaSigningKeys.GetPrivateKey(), rsaSigningKeys.GetPublicKey(), rsaSigningKeys.GetKeyID())

	log.InfoContext(ctx, "JWT repo initialized")

	// Fiber app
	app := fiber.New(fiber.Config{
		Prefork:      false,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
	})
	app.Get("/metrics", observability.FiberMetricsHandler())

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
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(pingCtx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready", "reason": "database unavailable"})
		}
		if redisClient != nil {
			if err := redisClient.Ping(pingCtx).Err(); err != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready", "reason": "redis unavailable"})
			}
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})
	app.Get("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Post("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Put("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Run dev admin bootstrap (only in development)
	if err := devAdminBootstrap.Initialize(ctx); err != nil {
		log.WarnContext(ctx, "dev admin bootstrap failed", "error", err)
	}

	log.InfoContext(ctx, "dev admin bootstrap complete")

	app.Use(pmiddleware.CorrelationMiddleware())
	app.Use(pmiddleware.ErrorMiddleware())
	app.Use(security.SecurityHeadersMiddleware())
	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        cfg.RateLimit.RequestsPerSecond,
		Expiration: cfg.RateLimit.Window,
	}))

	// Distributed Redis-backed rate limiting (Phase 1E)
	if redisClient != nil && os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		app.Use(ratelimit.MiddlewareWithFailClosed(
			ratelimit.NewAdaptiveLimiter(ratelimit.NewRedisSlidingWindowLimiter(redisClient)),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}

	// OpenTelemetry Fiber tracing middleware (Phase 2E)
	app.Use(obstracing.FiberTracingMiddleware("identity-service"))

	// Request duration + queue-depth metrics (Phase 6.3)
	app.Use(metrics.MetricsMiddleware("identity-service", 10000))
	identitySLO := metrics.NewSLOTracker(metrics.SLOConfig{Service: "identity-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	app.Use(metrics.SLOMiddleware(identitySLO, "identity-service"))

	// Bluemonday input sanitization (Phase 3B)
	app.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))

	app.Use(cors.New())

	log.InfoContext(ctx, "middleware registered")

	// Observability
	log.InfoContext(ctx, "setting up observability...")
	_, obsShutdown, err := observability.SetupObservability("identity-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		log.ErrorContext(ctx, "failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	log.InfoContext(ctx, "observability setup complete")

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


	log.InfoContext(ctx, "routes registered")

	// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := app.Listen(":" + port); err != nil {
			log.ErrorContext(ctx, "server error", "error", err)
		}
	}()

	log.InfoContext(ctx, "server started")

	// Block until shutdown signal (otherwise main returns and the
	// goroutine server dies immediately).
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)
	sig := <-shutdown
	log.InfoContext(ctx, "received signal, shutting down gracefully...", "signal", sig)
	obsShutdown()
}

// getReadReplicaDSNs reads read replica DSNs from environment variables
func getReadReplicaDSNs() []string {
	var replicas []string
	for i := 1; i <= 3; i++ {
		envVar := "REPLICA_DSN" + string(rune('0'+i))
		if dsn := os.Getenv(envVar); dsn != "" {
			replicas = append(replicas, dsn)
		}
	}
	return replicas
}

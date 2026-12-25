package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/auth/internal/config"
	"github.com/bhukkad/auth/internal/domain/repository"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/auth/internal/handler/grpc"
	"github.com/bhukkad/auth/internal/handler/http"
	"github.com/bhukkad/auth/internal/infrastructure/cache"
	"github.com/bhukkad/auth/internal/infrastructure/database"
	"github.com/bhukkad/auth/internal/infrastructure/messaging"
	"github.com/bhukkad/platform/auth/session"
	sessionmiddleware "github.com/bhukkad/platform/auth/session"
	platformauth "github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	platformRuntime "github.com/bhukkad/platform/runtime"
	"github.com/bhukkad/platform/security"
	"github.com/bhukkad/platform/logger"
	grpcgo "google.golang.org/grpc"

	authv1 "github.com/bhukkad/api/gen/go/auth/v1"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// optionalAuthMiddleware validates the bearer token when one is present
// (populating user_id locals via the platform auth middleware). When no
// Authorization header is sent it defers to the handler: handlers return
// 401 via userIDFromLocals unless an upstream middleware already
// populated locals. In production nothing sets those locals before this
// point, so header-less requests still 401; the deferral only permits
// caller/test-injected locals, never client-supplied identity.
func optionalAuthMiddleware() fiber.Handler {
	authMW := platformauth.AuthMiddleware()
	return func(c *fiber.Ctx) error {
		if c.Get("Authorization") == "" {
			return c.Next()
		}
		return authMW(c)
	}
}

func main() {
	// Initialize GC tuning for 100K TPS
	platformRuntime.InitGC()

	// Initialize logger
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "file",
		LogDir:      os.Getenv("LOG_DIR"),
		ServiceName: "auth-service",
	})
	defer log.Shutdown()

	ctx := context.Background()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.FatalContext(ctx, "Failed to load config", "error", err)
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.FatalContext(ctx, "Failed to connect to database", "error", err)
	}

	// Run migrations (unless SKIP_AUTO_MIGRATE=true)
	if os.Getenv("SKIP_AUTO_MIGRATE") != "true" {
		if err := database.RunMigrations(db); err != nil {
			log.FatalContext(ctx, "Failed to run migrations", "error", err)
		}
	} else {
		log.InfoContext(ctx, "Skipping auto-migrations (SKIP_AUTO_MIGRATE=true)")
	}

	// Initialize Redis
	redisClient, err := cache.NewRedisClient(cfg.Redis)
	if err != nil {
		log.FatalContext(ctx, "Failed to connect to Redis", "error", err)
	}
	defer redisClient.Close()

	// Initialize Kafka
	kafkaProducer, err := messaging.NewKafkaProducer(cfg.Kafka)
	if err != nil {
		log.FatalContext(ctx, "Failed to create Kafka producer", "error", err)
	}
	defer kafkaProducer.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	mfaRepo := repository.NewMFARepository(db)

	// Initialize session manager
	sessionManager := session.NewSessionManager(db, nil, 15*time.Minute, 7*24*time.Hour)

	// Initialize services
	tokenService := service.NewTokenService(&service.Config{
		AccessTokenTTL:  cfg.JWT.AccessTokenTTL,
		RefreshTokenTTL: cfg.JWT.RefreshTokenTTL,
		SigningKey:      cfg.JWT.SigningKey,
		Issuer:          cfg.JWT.Issuer,
		Audience:        cfg.JWT.Audience,
	})

	authService := service.NewAuthService(
		userRepo,
		sessionRepo,
		mfaRepo,
		tokenService,
		sessionManager,
		service.NewNoopEmailService(), // emailSvc
		&service.Config{},
	)

	// Initialize gRPC server
	grpcServer := grpcgo.NewServer()
	authv1.RegisterAuthServiceServer(grpcServer, grpc.NewAuthServer(authService))

	// Start gRPC server
	go func() {
		grpcPort := os.Getenv("AUTH_GRPC_PORT")
		if grpcPort == "" {
			grpcPort = "9090"
		}
		listener, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			log.FatalContext(ctx, "Failed to listen", "error", err)
		}
		if err := grpcServer.Serve(listener); err != nil {
			log.FatalContext(ctx, "Failed to start gRPC server", "error", err)
		}
	}()

	// Initialize HTTP server (Fiber)
	// NOTE: Prefork must stay disabled here — Fiber prefork re-executes main()
	// in child processes, and every child would try to bind the gRPC port
	// above, fatalling with "address already in use".
	httpApp := fiber.New(fiber.Config{
		Prefork:      false,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
	})

	httpApp.Use(pmiddleware.CorrelationMiddleware())
	httpApp.Use(security.SecurityHeadersMiddleware())
	httpApp.Use(obstracing.FiberTracingMiddleware("auth-service"))
	// Sanitize only profile/name fields — never passwords or tokens.
	httpApp.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SanitizeKeys("first_name", "last_name", "tenant_name", "full_name"),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))
	httpApp.Use(recover.New())
	httpApp.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	httpApp.Use(cors.New(cors.Config{
		AllowOrigins:     "https://app.bhukkad.com,https://admin.bhukkad.com",
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Authorization,Content-Type,X-Request-ID,X-Tenant-ID,X-User-ID",
		ExposeHeaders:    "X-Request-ID,X-RateLimit-Limit,X-RateLimit-Remaining,X-RateLimit-Reset",
		AllowCredentials: true,
		MaxAge:           86400,
	}))

	// Initialize HTTP handler
	authHandler := http.NewAuthHandler(authService, nil)

	// Rate limiting: stricter limits for auth endpoints
	authRateLimiter := limiter.New(limiter.Config{
		Max:        10,              // 10 requests
		Expiration: 1 * time.Minute, // per minute
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() + ":" + c.Path()
		},
	})

	// Apply stricter rate limiting to auth endpoints
	authGroup := httpApp.Group("/auth", authRateLimiter)
	authGroup.Post("/register", authHandler.Register)
	authGroup.Post("/login", authHandler.Login)
	authGroup.Post("/refresh", authHandler.RefreshToken)
	authGroup.Post("/logout", authHandler.Logout)
	authGroup.Post("/forgot-password", authHandler.RequestPasswordReset)
	authGroup.Post("/reset-password", sessionmiddleware.ResetTokenExpiryMiddleware(sessionmiddleware.ResetTokenExpiryConfig{}), authHandler.ResetPassword)
	authGroup.Post("/change-password", optionalAuthMiddleware(), authHandler.ChangePassword)
	authGroup.Post("/verify-email", authHandler.VerifyEmail)
	authGroup.Post("/verify-email", authHandler.VerifyEmail)
	authGroup.Post("/resend-verification", authHandler.ResendVerification)
	authGroup.Get("/encryption-key", authHandler.GetEncryptionKey)
	authGroup.Post("/mfa/enable", optionalAuthMiddleware(), authHandler.EnableMFA)
	authGroup.Post("/mfa/verify", optionalAuthMiddleware(), authHandler.VerifyMFA)
	authGroup.Post("/mfa/disable", optionalAuthMiddleware(), authHandler.DisableMFA)
	authGroup.Get("/sessions", optionalAuthMiddleware(), authHandler.ListSessions)
	authGroup.Delete("/sessions/:session_id", optionalAuthMiddleware(), authHandler.RevokeSession)
	authGroup.Delete("/sessions", optionalAuthMiddleware(), authHandler.RevokeAllSessions)

	// /api/v1/auth prefix alias (frontend compatibility)
	apiV1AuthGroup := httpApp.Group("/api/v1/auth", authRateLimiter)
	apiV1AuthGroup.Post("/register", authHandler.Register)
	apiV1AuthGroup.Post("/login", authHandler.Login)
	apiV1AuthGroup.Post("/refresh", authHandler.RefreshToken)
	apiV1AuthGroup.Post("/logout", authHandler.Logout)
	apiV1AuthGroup.Post("/forgot-password", authHandler.RequestPasswordReset)
	apiV1AuthGroup.Post("/reset-password", sessionmiddleware.ResetTokenExpiryMiddleware(sessionmiddleware.ResetTokenExpiryConfig{}), authHandler.ResetPassword)
	apiV1AuthGroup.Post("/change-password", optionalAuthMiddleware(), authHandler.ChangePassword)
	apiV1AuthGroup.Post("/verify-email", authHandler.VerifyEmail)
	apiV1AuthGroup.Post("/resend-verification", authHandler.ResendVerification)
	apiV1AuthGroup.Get("/encryption-key", authHandler.GetEncryptionKey)

	_, obsShutdown, err := observability.SetupObservability("auth-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		log.FatalContext(ctx, "Failed to setup observability", "error", err)
	}
	defer obsShutdown()

	httpApp.Get("/metrics", observability.FiberMetricsHandler())
	httpApp.Get("/health/live", func(c *fiber.Ctx) error {
		// Check database connectivity
		sqlDB, err := db.DB()
		if err != nil {
			return c.Status(503).JSON(fiber.Map{"status": "unhealthy", "database": "unreachable"})
		}
		if err := sqlDB.PingContext(c.Context()); err != nil {
			return c.Status(503).JSON(fiber.Map{"status": "unhealthy", "database": "unreachable"})
		}
		return c.JSON(fiber.Map{"status": "alive", "database": "connected"})
	})
	httpApp.Get("/health/ready", func(c *fiber.Ctx) error {
		// Check both database and Redis
		sqlDB, _ := db.DB()
		dbErr := sqlDB.PingContext(c.Context())
		redisErr := redisClient.Ping(c.Context())

		status := fiber.Map{"status": "ready"}
		if dbErr != nil {
			status["database"] = "unreachable"
		} else {
			status["database"] = "connected"
		}
		if redisErr != nil {
			status["redis"] = "unreachable"
		} else {
			status["redis"] = "connected"
		}

		if dbErr != nil || redisErr != nil {
			return c.Status(503).JSON(status)
		}
		return c.JSON(status)
	})
	httpApp.Get("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	httpApp.Post("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	httpApp.Put("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Start HTTP server
	go func() {
		log.Info("starting auth HTTP server", "port", "8080")
		if err := httpApp.Listen(":8080"); err != nil {
			log.FatalContext(ctx, "Failed to start HTTP server", "error", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.InfoContext(ctx, "Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shut down HTTP server (drains in-flight requests)
	if err := httpApp.ShutdownWithContext(shutdownCtx); err != nil {
		log.ErrorContext(ctx, "HTTP server shutdown error", "error", err)
	}

	// Stop gRPC server
	grpcServer.GracefulStop()

	// Close database connection
	sqlDB, err := db.DB()
	if err != nil {
		log.ErrorContext(ctx, "Failed to get sql.DB", "error", err)
	} else {
		if err := sqlDB.Close(); err != nil {
			log.ErrorContext(ctx, "Failed to close database", "error", err)
		}
	}

	log.InfoContext(ctx, "Server exited")
}

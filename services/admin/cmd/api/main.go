package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/admin/internal/handler"
	"github.com/bhukkad/admin/internal/handler/auth"
	"github.com/bhukkad/admin/internal/handler/user"
	"github.com/bhukkad/admin/internal/handler/fraud"
	"github.com/bhukkad/admin/internal/handler/growth"
	"github.com/bhukkad/admin/internal/handler/operations"
	"github.com/bhukkad/admin/internal/handler/dashboard"
	"github.com/bhukkad/admin/internal/handler/review"
	"github.com/bhukkad/admin/internal/handler/promotion"
	adminAuth "github.com/bhukkad/admin/internal/auth"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/admin/internal/service"
	platformauth "github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// tracerWrapper wraps an otel Tracer to implement the handler's tracer interface
type tracerWrapper struct {
	trace.Tracer
}

func (w *tracerWrapper) StartSpan(ctx context.Context, name string) (interface{}, interface{ End() }) {
	ctx, span := w.Tracer.Start(ctx, name)
	return ctx, &spanEnder{span: span}
}

type spanEnder struct {
	span trace.Span
}

func (s *spanEnder) End() {
	s.span.End()
}

type handlerTracer struct {
	trace.Tracer
}

func (w *handlerTracer) StartSpan(ctx context.Context, name string) (interface{}, interface{ End() }) {
	ctx, span := w.Tracer.Start(ctx, name)
	return ctx, &spanEnder{span: span}
}

var db *pgxpool.Pool

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	var err error
	db, err = pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("db connect failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Initialize repositories
	adminRepo := repository.NewAdminRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	configRepo := repository.NewConfigRepository(db)
	featureFlagRepo := repository.NewFeatureFlagRepository(db)
	moderationRepo := repository.NewModerationRepository(db)
	analyticsRepo := repository.NewAnalyticsRepository(db)
	dlqRepo := repository.NewDLQRepository(db)
	gdprRepo := repository.NewGDPRRepository(db)
	experimentRepo := repository.NewExperimentRepository(db)
	tenantMeteringRepo := repository.NewTenantMeteringRepository(db)
	migrationCallbackRepo := repository.NewMigrationCallbackRepository(db)
	promotionRepo := repository.NewPromotionRepository(db)

	// New repositories
	// churnScoreRepo := repository.NewChurnScoreRepository(db) // unused for now
	// analyticsExportRepo := repository.NewAnalyticsExportRepository(db) // unused for now
	// apiKeyRepo := repository.NewApiKeyRepository(db) // unused for now
	// consentRepo := repository.NewConsentRepository(db) // unused for now
	// dataExportRepo := repository.NewDataExportRepository(db) // unused for now
	// fraudReviewRepo := repository.NewFraudReviewRepository(db) // unused for now
	// experimentAssignmentRepo := repository.NewExperimentAssignmentRepository(db) // unused for now

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Initialize Kafka producer
	kafkaProducer := kafka.NewProducer([]string{"localhost:9092"}, "admin-events")

	// Initialize Redis client for cache and rate limiting
	redisClient := redis.NewClient(&redis.Options{
		Addr:         os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
		Password:     os.Getenv("REDIS_PASSWORD"),
		DB:           0,
		PoolSize:     200,
		MinIdleConns: 50,
	})
	defer redisClient.Close()

	// Initialize cache-aside
	cacheAside := cache.NewCacheAside(redisClient, "admin", 5*time.Minute)

	// Initialize services
	adminService := service.NewAdminService(
		adminRepo,
		auditRepo,
		configRepo,
		featureFlagRepo,
		moderationRepo,
		analyticsRepo,
		dlqRepo,
		gdprRepo,
		experimentRepo,
		tenantMeteringRepo,
		migrationCallbackRepo,
		promotionRepo,
		kafkaProducer,
		logger,
	)

	// analyticsExportSvc := service.NewAnalyticsExportService(
	// 	db,
	// 	analyticsRepo,
	// 	analyticsExportRepo,
	// 	logger,
	// )

	// churnSvc := service.NewChurnService(
	// 	db,
	// 	churnScoreRepo,
	// 	analyticsRepo,
	// 	logger,
	// )

	// featureFlagSvc := service.NewFeatureFlagService(
	// 	db,
	// 	featureFlagRepo,
	// 	redisClient,
	// 	cacheAside,
	// 	logger,
	// )

	// experimentAssignmentSvc := service.NewExperimentAssignmentService(
	// 	db,
	// 	experimentRepo,
	// 	experimentAssignmentRepo,
	// 	logger,
	// )

	// fraudRiskScoringSvc := service.NewFraudRiskScoringService(
	// 	db,
	// 	analyticsRepo,
	// 	logger,
	// )

	// fraudAnalyticsSvc := service.NewFraudAnalyticsService(
	// 	db,
	// 	analyticsRepo,
	// 	logger,
	// )

	// apiKeySvc := service.NewApiKeyService(
	// 	db,
	// 	apiKeyRepo,
	// 	logger,
	// )

	// tenantMeteringSvc := service.NewTenantMeteringService(
	// 	db,
	// 	tenantMeteringRepo,
	// 	redisClient,
	// 	logger,
	// )

	// consentSvc := service.NewConsentService(
	// 	db,
	// 	consentRepo,
	// 	logger,
	// )

	// dataExportSvc := service.NewDataExportService(
	// 	db,
	// 	dataExportRepo,
	// 	analyticsExportSvc,
	// 	logger,
	// )

	// dataRetentionSvc := service.NewDataRetentionService(
	// 	db,
	// 	gdprRepo,
	// 	logger,
	// )

	supportSvc := service.NewSupportService(
		repository.NewDisputeRepository(db),
		repository.NewSupportTicketRepository(db),
		auditRepo,
		nil, // orderLookup
		nil, // wallet
		logger,
	)

	// Initialize JWKS manager for JWT validation
	jwksURL := os.Getenv("JWKS_URL")
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "bhukkad-api"
	}
	if err := platformauth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		slog.Error("failed to initialize JWKS manager", "error", err)
		os.Exit(1)
	}

	// Initialize rate limiter (multi-layer: global, tenant, user)
	// rateLimiter := middleware.NewRateLimiter(redisClient, middleware.DefaultRateLimitConfig())

	// Initialize backpressure middleware
	// backpressureMiddleware := middleware.NewBackpressureMiddleware(middleware.DefaultBackpressureConfig("admin-service")).Middleware()

	// Initialize circuit breaker middleware for external calls
	// cbMiddleware := middleware.NewCircuitBreakerMiddleware(middleware.CreateCircuitBreakerConfigFromEnv("admin-service"))

	// Initialize tracer
	otelTracer := tracing.Tracer("admin-service")

	// Create a tracer wrapper that implements the handler's tracer interface
	tracerWrapper := &handlerTracer{Tracer: tracing.Tracer("admin-service")}

	// Initialize auth service
	adminAuthSvc := adminAuth.NewAdminAuthService(redisClient, logger)

	// Initialize handlers
	authHandler := auth.NewAuthHandler(adminService, cacheAside, tracerWrapper)
	adminMissingHandler := handler.NewAdminMissingHandler(adminService, adminAuthSvc, nil, otelTracer)
	fraudHandler := fraud.NewFraudHandler(adminService, tracerWrapper)
	userHandler := user.NewUserHandler(adminService, cacheAside, tracerWrapper)
	operationsHandler := operations.NewOperationsHandler(adminService)
	growthHandler := growth.NewGrowthHandler(adminService)
	dashboardHandler := dashboard.NewDashboardHandler(adminService)
	reviewHandler := review.NewReviewHandler(adminService, tracerWrapper)

	churnHandler := handler.NewChurnHandler(adminService, adminAuthSvc, nil, otelTracer)
	dlqHandler := handler.NewDLQHandler(adminService, adminAuthSvc, nil, otelTracer)
	complianceHandler := handler.NewComplianceHandler(adminService, adminAuthSvc, nil, otelTracer)
	supportHandler := handler.NewSupportHandler(supportSvc, adminAuthSvc, nil, otelTracer)
	analyticsExportHandler := handler.NewAnalyticsExportHandler(adminService, adminAuthSvc, nil, otelTracer)
	experimentHandler := handler.NewExperimentHandler(adminService, adminAuthSvc, nil, otelTracer)
	promotionHandler := promotion.NewPromotionHandler(adminService)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	})

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Register routes
	api := app.Group("/api/v1")

	// Auth routes
	authHandler.RegisterRoutes(api)

	// User routes
	userHandler.RegisterRoutes(api)

	// Fraud routes
	fraudHandler.RegisterRoutes(api)

	// Growth routes
	growthHandler.RegisterRoutes(api)

	// Operations routes
	operationsHandler.RegisterRoutes(api)

	// Dashboard routes
	dashboardHandler.RegisterRoutes(api)

	// Review routes
	reviewHandler.RegisterRoutes(api)

	// Admin missing endpoints (consolidated)
	adminMissingHandler.RegisterRoutes(api)

	// Churn routes
	churnHandler.RegisterRoutes(api.Group("/admin"))

	// DLQ routes
	dlqHandler.RegisterRoutes(api.Group("/admin"))

	// Compliance routes
	complianceHandler.RegisterRoutes(api)

	// Support routes
	supportHandler.RegisterRoutes(api)

	// Analytics export routes
	analyticsExportHandler.RegisterRoutes(api.Group("/admin"))

	// Experiment routes
	experimentHandler.RegisterRoutes(api.Group("/admin"))

	// Promotion routes
	promotionHandler.RegisterRoutes(api)

	// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := app.Listen(":" + port); err != nil {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
	}

	slog.Info("server exited")
}

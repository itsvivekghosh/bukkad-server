package main

import (
	"context"
	"database/sql"
	platformmetrics "github.com/bhukkad/platform/metrics"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/security"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/admin/internal/handler"
	"github.com/bhukkad/admin/internal/handler/auth"
	"github.com/bhukkad/admin/internal/handler/dashboard"
	"github.com/bhukkad/admin/internal/handler/dispute"
	"github.com/bhukkad/admin/internal/handler/fraud"
	"github.com/bhukkad/admin/internal/handler/growth"
	"github.com/bhukkad/admin/internal/handler/operations"
	"github.com/bhukkad/admin/internal/handler/promotion"
	"github.com/bhukkad/admin/internal/handler/review"
	"github.com/bhukkad/admin/internal/handler/user"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/admin/internal/service"
	pfauth "github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/cache"
	platformdb "github.com/bhukkad/platform/database"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/bhukkad/platform/outbox"
	platformratelimit "github.com/bhukkad/platform/ratelimit"
	platformRuntime "github.com/bhukkad/platform/runtime"
	oteltracing "github.com/bhukkad/platform/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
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
var sqlDB *sql.DB

// kafkaBrokers returns configured Kafka brokers (KAFKA_BROKERS, comma
// separated) falling back to localhost for local dev.
func kafkaBrokers() []string {
	if v := os.Getenv("KAFKA_BROKERS"); v != "" {
		return strings.Split(v, ",")
	}
	return []string{"localhost:9092"}
}

func main() {
	// Initialize GC tuning for 100K TPS
	platformRuntime.InitGC()

	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log := logger.New(logger.Config{
			Level:       logger.LevelError,
			Format:      "json",
			Output:      "stdout",
			ServiceName: "admin-service",
		})
		log.ErrorContext(ctx, "DATABASE_URL is required")
		os.Exit(1)
	}
	var err error
	maxConns, minConns := platformdb.PoolBudgetFromEnv("ADMIN_DB_MAX_CONNS", 500, false)
	db, err = platformdb.NewPoolFromDSNWithConfig(ctx, dsn, platformdb.PoolConfig{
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
		log := logger.New(logger.Config{
			Level:       logger.LevelError,
			Format:      "json",
			Output:      "stdout",
			ServiceName: "admin-service",
		})
		log.ErrorContext(ctx, "db connect failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB = stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

	// Initialize logger
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "file",
		LogDir:      os.Getenv("LOG_DIR"),
		ServiceName: "admin-service",
	})
	defer log.Shutdown()

	// Create zap logger for services that require it (e.g., services expecting *zap.Logger)
	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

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
	churnScoreRepo := repository.NewChurnScoreRepository(db)
	analyticsExportRepo := repository.NewAnalyticsExportRepository(db)
	apiKeyRepo := repository.NewApiKeyRepository(db)
	consentRepo := repository.NewConsentRepository(db)

	// Initialize Redis client for cache and rate limiting
	redisClient := redis.NewClient(&redis.Options{
		Addr:         os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
		Password:     os.Getenv("REDIS_PASSWORD"),
		DB:           0,
		PoolSize:     200,
		MinIdleConns: 50,
	})
	defer redisClient.Close()

	// Initialize multi-level cache (L1 local → L2 Redis → L3 compute)
	localCache := cache.NewLocalCache(10000, time.Minute, nil)
	redisCache := cache.NewRedisCache(redisClient, "admin", 5*time.Minute)
	multiLevelCache := cache.NewMultiLevelCache(localCache, redisCache)

	// Initialize outbox for reliable event publishing
	outboxRepo := outbox.NewSQLRepository(sqlDB)
	outboxClient := outbox.NewClient(outboxRepo)

	// Initialize Kafka producer
	kafkaProducer := kafka.NewProducer(kafkaBrokers(), "admin-events")

	// Relay platform outbox events to Kafka (claimed batches, no duplicates).
	outboxRelay := outbox.NewRelay(outboxClient, func(ctx context.Context, e *outbox.Event) error {
		return kafkaProducer.Publish(ctx, []byte(e.EventType), e.Payload)
	}, 500*time.Millisecond, 100, 10)
	go outboxRelay.Run(context.Background())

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
		zapLogger,
		outboxClient,
	)

	// Initialize admin event publisher

		analyticsExportSvc := service.NewAnalyticsExportService(
		db,
		analyticsRepo,
		analyticsExportRepo,
		zapLogger,
	)
	adminService.SetAnalyticsExportService(analyticsExportSvc)

	// Support service (dispute + ticket workflows backing AdminService)
	supportService := service.NewSupportService(
		repository.NewDisputeRepository(db),
		repository.NewSupportTicketRepository(db),
		auditRepo,
		service.NewHTTPOrderLookup(os.Getenv("ORDER_SERVICE_URL")),
		service.NewHTTPWalletCreditor(os.Getenv("WALLET_SERVICE_URL")),
		zapLogger,
	)
	adminService.SetSupportService(supportService)
	adminService.SetIdentityMeshClient(service.NewIdentityMeshClient(os.Getenv("IDENTITY_SERVICE_URL"), os.Getenv("IDENTITY_SERVICE_TOKEN")))
	adminService.SetChurnRepository(churnScoreRepo)
	adminService.SetConsentRepository(consentRepo)
	adminService.SetFraudScoringService(service.NewFraudRiskScoringService(db, analyticsRepo, zapLogger))
	adminService.SetAPIKeyRepository(apiKeyRepo)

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
	if err := pfauth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		log.WarnContext(ctx, "failed to initialize JWKS manager at startup; will retry lazily on first authenticated request", "error", err)
	}

	// Initialize tracer provider (was previously a no-op global tracer).
	if os.Getenv("OTLP_ENDPOINT") != "" {
		if tp, terr := oteltracing.InitTracing(ctx, "admin-service"); terr == nil {
			defer tp.Shutdown(ctx)
		} else {
			log.WarnContext(ctx, "tracing init failed, continuing without", "error", terr)
		}
	}

	// Initialize tracer
	otelTracer := tracing.Tracer("admin-service")

	// Create a tracer wrapper that implements the handler's tracer interface
	tracerWrapper := &handlerTracer{Tracer: tracing.Tracer("admin-service")}

	// Initialize handlers
	authHandler := auth.NewAuthHandler(adminService, tracerWrapper)
	fraudHandler := fraud.NewFraudHandler(adminService, tracerWrapper)
	userHandler := user.NewUserHandler(adminService, multiLevelCache, tracerWrapper)
	operationsHandler := operations.NewOperationsHandler(adminService)
	growthHandler := growth.NewGrowthHandler(adminService)
	dashboardHandler := dashboard.NewDashboardHandler(adminService)
	reviewHandler := review.NewReviewHandler(adminService, tracerWrapper)

	churnHandler := handler.NewChurnHandler(adminService, otelTracer)
	dlqHandler := handler.NewDLQHandler(adminService, otelTracer)
	complianceHandler := handler.NewComplianceHandler(adminService, otelTracer)
	supportHandler := handler.NewSupportHandler(adminService, otelTracer)
	analyticsExportHandler := handler.NewAnalyticsExportHandler(adminService, otelTracer)
	experimentHandler := handler.NewExperimentHandler(adminService, otelTracer)
	promotionHandler := promotion.NewPromotionHandler(adminService)

	// Dispute handler
	disputeHandler := dispute.NewDisputeHandler(adminService)

	// New handlers for additional services
	featureFlagHandler := handler.NewFeatureFlagHandler(adminService, otelTracer)
	fraudRiskScoringHandler := handler.NewFraudRiskScoringHandler(adminService)
	fraudAnalyticsHandler := handler.NewFraudAnalyticsHandler(adminService, otelTracer)
	apiKeyHandler := handler.NewApiKeyHandler(adminService, otelTracer)
	tenantMeteringHandler := handler.NewTenantMeteringHandler(adminService, otelTracer)
	consentHandler := handler.NewConsentHandler(adminService, otelTracer)
	gdprHandler := handler.NewGDPRHandler(adminService, otelTracer)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
		Concurrency:  256 * 1024,
	})
	app.Get("/metrics", observability.FiberMetricsHandler())
	app.Use(pmiddleware.CorrelationMiddleware())
	app.Use(pmiddleware.ErrorMiddleware())

	// Middleware
	app.Use(security.SecurityHeadersMiddleware())
	app.Use(recover.New())
	corsOrigins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if corsOrigins == "" {
		corsOrigins = "http://localhost:3000"
	}
	app.Use(cors.New(cors.Config{
		AllowOrigins: corsOrigins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))

	// Distributed Redis-backed rate limiting (Phase 1E)
	if os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		app.Use(platformratelimit.MiddlewareWithFailClosed(
			platformratelimit.NewAdaptiveLimiter(platformratelimit.NewRedisSlidingWindowLimiter(redisClient)),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}

	// OpenTelemetry Fiber tracing middleware (Phase 2E)
	app.Use(tracing.FiberTracingMiddleware("admin-service"))
	adminSLO := platformmetrics.NewSLOTracker(platformmetrics.SLOConfig{Service: "admin-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	app.Use(platformmetrics.MetricsMiddleware("admin-service", 10000))
	app.Use(platformmetrics.SLOMiddleware(adminSLO, "admin-service"))

	// Bluemonday input sanitization (Phase 3B)
	app.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))

	// Health check
	healthOK := func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	}
	app.Get("/health", healthOK)
	app.Get("/health/live", healthOK)
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if db != nil {
			if err := db.Ping(pingCtx); err != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready", "reason": "database unavailable"})
			}
		}
		if redisClient != nil {
			if err := redisClient.Ping(pingCtx).Err(); err != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready", "reason": "redis unavailable"})
			}
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})
	app.Get("/health/ping", healthOK)

	// Register routes
	api := app.Group("/api/v1")

	// Auth routes (login/refresh are public; everything else requires an admin role)
	authHandler.RegisterRoutes(api)

	// All remaining admin-service routes are admin-only.
	protected := api.Group("", pfauth.RequireAnyRoleMiddleware("super_admin", "admin"))

	// User routes
	userHandler.RegisterRoutes(protected)

	// Fraud routes
	fraudHandler.RegisterRoutes(protected)

	// Growth routes
	growthHandler.RegisterRoutes(protected)

	// Operations routes
	operationsHandler.RegisterRoutes(protected)

	// Dashboard routes
	dashboardHandler.RegisterRoutes(protected)

	// Review routes
	reviewHandler.RegisterRoutes(protected)

	// Promotion routes
	promotionHandler.RegisterRoutes(protected)

	// Dispute routes
	disputeHandler.RegisterRoutes(protected)

	// Churn routes
	churnHandler.RegisterRoutes(protected.Group("/admin"))

	// DLQ routes
	dlqHandler.RegisterRoutes(protected.Group("/admin"))

	// Compliance routes
	complianceHandler.RegisterRoutes(protected)

	// Support routes
	supportHandler.RegisterRoutes(protected)

	// Analytics export routes
	analyticsExportHandler.RegisterRoutes(protected.Group("/admin"))
	protected.Get("/analytics/export/orders", analyticsExportHandler.ExportOrders)
	protected.Get("/analytics/export/payments", analyticsExportHandler.ExportPayments)
	protected.Get("/analytics/export/restaurants", analyticsExportHandler.ExportRestaurants)
	protected.Get("/analytics/export/riders", analyticsExportHandler.ExportRiders)

	// Experiment routes
	experimentHandler.RegisterRoutes(protected.Group("/admin"))

	// Feature Flag routes
	featureFlagHandler.RegisterRoutes(protected.Group("/admin"))

	// Fraud Risk Scoring routes
	fraudRiskScoringHandler.RegisterRoutes(protected.Group("/admin"))

	// Fraud Analytics routes
	fraudAnalyticsHandler.RegisterRoutes(protected.Group("/admin"))

	// API Key routes
	apiKeyHandler.RegisterRoutes(protected.Group("/admin"))

	// Tenant Metering routes
	tenantMeteringHandler.RegisterRoutes(protected.Group("/admin"))

	// Consent routes
	consentHandler.RegisterRoutes(protected.Group("/admin"))

	// GDPR routes (requests, retention policies, data export jobs)
	gdprHandler.RegisterRoutes(protected.Group("/admin"))


		// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		if err := app.Listen(":" + port); err != nil {
			log.ErrorContext(ctx, "server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.InfoContext(ctx, "shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.ErrorContext(ctx, "server forced to shutdown", "error", err)
	}

	log.InfoContext(ctx, "server exited")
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

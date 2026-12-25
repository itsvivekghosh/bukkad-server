package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/metering"
	platformmetrics "github.com/bhukkad/platform/metrics"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/observability/tracing"
	platformratelimit "github.com/bhukkad/platform/ratelimit"
	"github.com/bhukkad/platform/security"
	"github.com/bhukkad/tenant/internal/config"
	"github.com/bhukkad/tenant/internal/domain/repository"
	"github.com/bhukkad/tenant/internal/domain/service"
	"github.com/bhukkad/tenant/internal/handler/grpc"
	"github.com/bhukkad/tenant/internal/handler/http"
	"github.com/bhukkad/tenant/internal/infrastructure/cache"
	"github.com/bhukkad/tenant/internal/infrastructure/database"
	"github.com/bhukkad/tenant/internal/infrastructure/messaging"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/redis/go-redis/v9"
	"github.com/bhukkad/platform/logger"
	grpcgo "google.golang.org/grpc"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc/health"
	healthv1 "google.golang.org/grpc/health/grpc_health_v1"

	tenantv1 "github.com/bhukkad/api/gen/go/tenant/v1"
)

func main() {
	// Initialize logger (platform logger for service logs)
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "file",
		LogDir:      os.Getenv("LOG_DIR"),
		ServiceName: "tenant-service",
	})
	defer log.Shutdown()

	ctx := context.Background()

	// Create zap logger for tenant handler (writes to same hourly rotated file)
	logDir := os.Getenv("LOG_DIR")
	if logDir == "" {
		logDir = "/usr/local/bhukkad/logs"
	}
	hfw, _ := logger.NewHourlyFileWriter(logDir, "tenant-service")
	zapLogger := zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(hfw), zap.InfoLevel))
	defer zapLogger.Sync()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.FatalContext(ctx, "Failed to load config", "error", err)
	}

	// Initialize OpenTelemetry tracer
	tracerProvider, err := tracing.InitTracer(tracing.TracerConfig{
		ServiceName:          getServiceName(cfg, "tenant-service"),
		ServiceVersion:       getServiceVersion(cfg),
		Environment:          getEnvironment(cfg),
		OTLPEndpoint:         cfg.Tracing.OTLPEndpoint,
		SampleRate:           cfg.Tracing.SampleRate,
		EnableStdoutExporter: cfg.Tracing.EnableStdoutExporter,
	})
	if err != nil {
		log.FatalContext(ctx, "Failed to initialize tracer", "error", err)
	}
	defer tracerProvider.Shutdown(context.Background())

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		log.FatalContext(ctx, "Failed to connect to database", "error", err)
	}

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.FatalContext(ctx, "Failed to run migrations", "error", err)
	}

	// Initialize Redis
	redisClient, err := cache.NewRedisClient(cfg.Redis)
	if err != nil {
		log.FatalContext(ctx, "Failed to connect to Redis", "error", err)
	}
	defer func() {
		if closer, ok := redisClient.(interface{ Close() error }); ok {
			_ = closer.Close()
		}
	}()

	// Initialize Kafka
	kafkaProducer, err := messaging.NewKafkaProducer(cfg.Kafka)
	if err != nil {
		log.FatalContext(ctx, "Failed to create Kafka producer", "error", err)
	}
	defer kafkaProducer.Close()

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
	if err := auth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		log.Warn("Failed to initialize JWKS manager at startup; will retry lazily on first authenticated request", err)
	}

	// Initialize repositories
	tenantRepo := repository.NewTenantRepository(db)
	onboardingRepo := repository.NewOnboardingRepository(db)
	domainVerifyRepo := repository.NewDomainVerificationRepository(db)
	featureFlagRepo := repository.NewFeatureFlagRepository(db)

	// Initialize metering service - use underlying *redis.Client from cache
	var redisClientForMetering *redis.Client
	if rc, ok := redisClient.(interface{ UnderlyingClient() *redis.Client }); ok {
		redisClientForMetering = rc.UnderlyingClient()
	}
	meteringSvc := metering.NewRollingWindowMetering(redisClientForMetering)

	// Initialize usage repository with underlying *redis.Client
	usageRepo := repository.NewUsageRepository(redisClientForMetering)

	// Initialize service
	tenantService := service.NewTenantService(
		tenantRepo,
		onboardingRepo,
		domainVerifyRepo,
		featureFlagRepo,
		usageRepo,
		meteringSvc,
	)

	// Initialize gRPC server with tracing interceptors
	grpcServer := grpcgo.NewServer(
		grpcgo.UnaryInterceptor(tracing.GRPCServerTracingInterceptor()),
	)

	// Initialize gRPC handler and register services
	tenantServer := grpc.NewTenantServer(tenantService)
	tenantv1.RegisterTenantServiceServer(grpcServer, tenantServer)

	// Register health check service
	healthServer := health.NewServer()
	healthv1.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("tenant.v1.TenantService", healthv1.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("", healthv1.HealthCheckResponse_SERVING)

	// Start gRPC server
	go func() {
		listener, err := net.Listen("tcp", ":9091")
		if err != nil {
			log.FatalContext(ctx, "Failed to listen", "error", err)
		}
		if err := grpcServer.Serve(listener); err != nil {
			log.FatalContext(ctx, "Failed to start gRPC server", "error", err)
		}
	}()

	// Initialize HTTP server (Fiber)
	httpApp := fiber.New(fiber.Config{
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
	})
	httpApp.Use(pmiddleware.CorrelationMiddleware())
	httpApp.Use(pmiddleware.ErrorMiddleware())
	httpApp.Use(security.SecurityHeadersMiddleware())
	httpApp.Use(tracing.FiberTracingMiddleware("tenant-service"))
	tenantSLO := platformmetrics.NewSLOTracker(platformmetrics.SLOConfig{Service: "tenant-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	httpApp.Use(platformmetrics.MetricsMiddleware("tenant-service", 10000))
	httpApp.Use(platformmetrics.SLOMiddleware(tenantSLO, "tenant-service"))
	httpApp.Use(recover.New())
	httpApp.Use(limiter.New(limiter.Config{Max: 1000, Expiration: time.Minute}))
	if redisClientForMetering != nil && os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		httpApp.Use(platformratelimit.MiddlewareWithFailClosed(
			platformratelimit.NewAdaptiveLimiter(platformratelimit.NewRedisSlidingWindowLimiter(redisClientForMetering)),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}
	httpApp.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))
	httpApp.Use(pmiddleware.CSRFMiddleware())
	httpApp.Get("/metrics", observability.FiberMetricsHandler())
	httpApp.Use(cors.New())

	// Register health endpoints BEFORE auth middleware (probes must be public)
	httpApp.Get("/health/live", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	httpApp.Get("/health/ready", func(c *fiber.Ctx) error {
		sqlDB, err := db.DB()
		if err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("not ready")
		}
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := sqlDB.PingContext(pingCtx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("not ready")
		}
		return c.SendString("OK")
	})
	httpApp.Get("/health/ping", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Apply auth middleware to HTTP routes
	httpApp.Use(auth.AuthMiddleware())

	// Initialize HTTP handler and register routes
	tenantHandler := http.NewTenantHandler(tenantService, zapLogger)
	tenantHandler.RegisterRoutes(httpApp)


	// Start HTTP server
	go func() {
		port := cfg.Server.Port
		if port == 0 {
			port = 8081
		}
		addr := ":" + strconv.Itoa(port)
		if err := httpApp.Listen(addr); err != nil {
			log.FatalContext(ctx, "Failed to start HTTP server", "error", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful stop HTTP server
	httpCtx, httpCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer httpCancel()
		if err := httpApp.ShutdownWithContext(httpCtx); err != nil {
			log.ErrorContext(httpCtx, "HTTP server shutdown error", "error", err)
		}

	// Graceful stop gRPC server with timeout
	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		log.Warn("gRPC graceful stop timed out, forcing stop")
		grpcServer.Stop()
	}

	// Close database connection
	sqlDB, err := db.DB()
	if err != nil {
		log.ErrorContext(ctx, "Failed to get sql.DB", "error", err)
	} else {
		if err := sqlDB.Close(); err != nil {
			log.ErrorContext(ctx, "Failed to close database", "error", err)
		}
	}

	log.Info("Server exited")
}

func getServiceName(cfg *config.Config, fallback string) string {
	if cfg.Tracing.ServiceName != "" {
		return cfg.Tracing.ServiceName
	}
	return fallback
}

func getServiceVersion(cfg *config.Config) string {
	if cfg.Tracing.ServiceVersion != "" {
		return cfg.Tracing.ServiceVersion
	}
	return "1.0.0"
}

func getEnvironment(cfg *config.Config) string {
	if cfg.Tracing.Environment != "" {
		return cfg.Tracing.Environment
	}
	return "development"
}

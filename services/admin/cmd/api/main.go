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
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/admin/internal/service"
	platformauth "github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis.v9"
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

type spanEnder struct {
	span trace.Span
}

func (s *spanEnder) End() {
	s.span.End()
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

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Initialize Kafka producer
	kafkaProducer := kafka.NewProducer([]string{"localhost:9092"}, "admin-events")

	// Initialize service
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
		kafkaProducer,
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
	_ = cache.NewCacheAside(redisClient, "admin", 5*time.Minute)

	// Initialize rate limiter (multi-layer: global, tenant, user)
	rateLimiter := middleware.NewRateLimiter(redisClient, middleware.DefaultRateLimitConfig())

	// Initialize backpressure middleware
	backpressureMiddleware := middleware.NewBackpressureMiddleware(middleware.DefaultBackpressureConfig("admin-service")).Middleware()

	// Initialize circuit breaker middleware for external calls
	cbMiddleware := middleware.NewCircuitBreakerMiddleware(middleware.CreateCircuitBreakerConfigFromEnv("admin-service"))

	// Initialize tracer
	otelTracer := tracing.Tracer("admin-service")

	// Create a tracer wrapper that implements the handler's tracer interface
	type handlerTracer struct {
		trace.Tracer
	}

	func (w *handlerTracer) StartSpan(ctx context.Context, name string) (interface{}, interface{ End() }) {
		ctx, span := w.Tracer.Start(ctx, name)
		return ctx, &spanEnder{span: span}
	}

	tracerWrapper := &struct{ trace.Tracer }{Tracer: tracing.Tracer("admin-service")}
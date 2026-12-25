package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/security"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/catalog/internal/handler"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/authz"
	platformaws "github.com/bhukkad/platform/aws"
	platformdb "github.com/bhukkad/platform/database"
	"github.com/bhukkad/platform/datasource"
	"github.com/bhukkad/platform/kafka"
	platformmetrics "github.com/bhukkad/platform/metrics"
	platformmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/bhukkad/platform/outbox"
	platformratelimit "github.com/bhukkad/platform/ratelimit"
	platformRuntime "github.com/bhukkad/platform/runtime"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/common/expfmt"
	"github.com/redis/go-redis/v9"
)

var db *database.Pool
var sqlDB *sql.DB

// cacheRedisClient returns a Redis Cluster client when
// REDIS_CLUSTER_ADDRS is set, otherwise the standalone client.
func cacheRedisClient(fallback redis.UniversalClient) redis.UniversalClient {
	if addrs := os.Getenv("REDIS_CLUSTER_ADDRS"); addrs != "" {
		return redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    strings.Split(addrs, ","),
			Password: os.Getenv("REDIS_PASSWORD"),
		})
	}
	return fallback
}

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

	// Initialize logger
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "file",
		LogDir:      os.Getenv("LOG_DIR"),
		ServiceName: "catalog-service",
	})
	defer log.Shutdown()

	catalogMaxConns, catalogMinConns := platformdb.PoolBudgetFromEnv("DB_MAX_CONNS", 500, false)
	poolConfig := database.Config{
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            getEnvInt("DB_PORT", 5432),
		User:            getEnv("DB_USER", "bhukkad"),
		Password:        getEnv("DB_PASSWORD", "bhukkad"),
		Name:            getEnv("DB_NAME", "bhukkad"),
		SSLMode:         getEnv("DB_SSLMODE", "disable"),
		MaxConns:        catalogMaxConns,
		MinConns:        catalogMinConns,
		MaxConnLifetime: 30 * time.Minute,
		MaxConnIdleTime: 5 * time.Minute,
	}
	var err error
	// Retry transient connection failures (e.g. Postgres still accepting
	// connections during a rolling restart / simultaneous stack startup);
	// exiting on the first failure left the service down for the whole run.
	for attempt := 1; attempt <= 15; attempt++ {
		db, err = database.NewPool(ctx, poolConfig)
		if err == nil {
			break
		}
		log.WarnContext(ctx, "db connect failed, retrying",
			"attempt", attempt,
			"error", err,
		)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.ErrorContext(ctx, "db connect failed after retries",
			"error", err,
		)
		os.Exit(1)
	}
	defer db.Close()

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB = stdlib.OpenDBFromPool(db.GetPool())
	defer sqlDB.Close()

	// Initialize Redis client for caching
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer redisClient.Close()

	// Initialize repositories
	restaurantRepo := repository.NewRestaurantRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	cuisineRepo := repository.NewCuisineRepository(db)
	menuItemRepo := repository.NewMenuItemRepository(db)
	inventoryRepo := repository.NewInventoryRepository(db)
	ratingRepo := repository.NewRatingRepository(db)
	imageRepo := repository.NewImageRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	promoBannerRepo := repository.NewPromoBannerRepository(db)
	// Optional read replica for search traffic (DB_REPLICA_HOST etc.).
	searchDB := db
	if replicaHost := os.Getenv("DB_REPLICA_HOST"); replicaHost != "" {
		replicaMax, replicaMin := platformdb.PoolBudgetFromEnv("REPLICA_DB_MAX_CONNS", 200, false)
		replicaCfg := poolConfig
		replicaCfg.Host = replicaHost
		replicaCfg.Port = getEnvInt("DB_REPLICA_PORT", poolConfig.Port)
		replicaCfg.User = getEnv("DB_REPLICA_USER", poolConfig.User)
		replicaCfg.Password = getEnv("DB_REPLICA_PASSWORD", poolConfig.Password)
		replicaCfg.Name = getEnv("DB_REPLICA_NAME", poolConfig.Name)
		replicaCfg.MaxConns = replicaMax
		replicaCfg.MinConns = replicaMin
		if replicaPool, err := database.NewPool(ctx, replicaCfg); err == nil {
			searchDB = replicaPool
			defer replicaPool.Close()
			log.InfoContext(ctx, "catalog search using read replica",
				"host", replicaHost,
			)
			db.WithReplicaPool(replicaPool)
		} else {
			log.WarnContext(ctx, "failed to connect catalog read replica; falling back to primary",
				"error", err,
			)
		}
	}
	searchRepo := repository.NewSearchRepository(searchDB)

	// Extended repositories
	menuCategoryRepo := repository.NewMenuCategoryRepository(db)
	promotionRepo := repository.NewPromotionRepository(db)
	experimentRepo := repository.NewExperimentRepository(db)
	reservationRepo := repository.NewReservationRepository(db)
	menuVersionRepo := repository.NewMenuVersionRepository(db)
	extendedRepo := repository.NewExtendedRepository(db)

	// New repositories
	customizationChoiceRepo := repository.NewCustomizationChoiceRepository(db)
	customizationOptionRepo := repository.NewCustomizationOptionRepository(db)
	tenantRepo := repository.NewTenantRepository(db)
	stockReservationRepo := repository.NewStockReservationRepository(db, redisClient)

	// Initialize outbox for reliable event publishing
	outboxRepo := outbox.NewSQLRepository(sqlDB)
	outboxClient := outbox.NewClient(outboxRepo)

	// Initialize Kafka producer (optional)
	kafkaProducer := kafka.NewProducer(kafkaBrokers(), "catalog-events")

	// Relay platform outbox events to Kafka (claimed batches, no duplicates).
	outboxRelay := outbox.NewRelay(outboxClient, func(ctx context.Context, e *outbox.Event) error {
		return kafkaProducer.Publish(ctx, []byte(e.EventType), e.Payload)
	}, 500*time.Millisecond, 100, 10)
	go outboxRelay.Run(context.Background())

	// Initialize service with extended repositories
	deps := service.CatalogServiceDeps{
		MenuCategoryRepo:        menuCategoryRepo,
		PromotionRepo:           promotionRepo,
		ExperimentRepo:          experimentRepo,
		ReservationRepo:         reservationRepo,
		MenuVersionRepo:         menuVersionRepo,
		CustomizationChoiceRepo: customizationChoiceRepo,
		CustomizationOptionRepo: customizationOptionRepo,
		TenantRepo:              tenantRepo,
		StockReservationRepo:    stockReservationRepo,
		OutboxClient:            outboxClient,
		RedisClient:             cacheRedisClient(redisClient),
		BatchRepo:               repository.NewBatchRepository(db.GetPool()),
		ExtendedRepository:      extendedRepo,
	}
	catalogService := service.NewCatalogServiceExtended(
		restaurantRepo,
		categoryRepo,
		cuisineRepo,
		menuItemRepo,
		inventoryRepo,
		ratingRepo,
		imageRepo,
		reviewRepo,
		promoBannerRepo,
		searchRepo,
		deps,
		kafkaProducer,
		log,
	)

	// Only wire the presigner when storage is actually configured;
	// otherwise GetImageUploadURL must surface ErrImageStorageNotConfigured
	// (503) rather than failing every presign call with credential errors.
	if os.Getenv("AWS_REGION") != "" || os.Getenv("AWS_ACCESS_KEY_ID") != "" || os.Getenv("AWS_ENDPOINT_URL") != "" {
		if awsFactory, err := platformaws.NewClientFactoryFromEnv(ctx); err == nil {
			catalogService.SetImagePresigner(awsFactory.S3(), getEnv("CATALOG_IMAGE_BUCKET", "catalog-images"))
		} else {
			log.WarnContext(ctx, "image presigner unavailable",
				"error", err,
			)
		}
	}

	// Initialize JWKS manager for auth middleware
	jwksURL := os.Getenv("JWKS_URL")
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}
	issuer := os.Getenv("JWT_ISSUER")
	audience := os.Getenv("JWT_AUDIENCE")
	if err := auth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		log.WarnContext(ctx, "failed to initialize JWKS manager",
			"error", err,
		)
	}

	// Real auth middleware (replaces stub)
	authSvc := &realAuthService{}

	// Initialize tracer
	_, err = tracing.InitTracer(tracing.TracerConfig{
		ServiceName:    "catalog-service",
		ServiceVersion: "1.0.0",
		Environment:    "development",
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to setup tracing",
			"error", err,
		)
		os.Exit(1)
	}
	tracer := tracing.Tracer("catalog-service")

	// Initialize handler
	catalogHandler := handler.NewCatalogHandler(catalogService, authSvc, nil, tracer, cacheRedisClient(redisClient))
		if os.Getenv("AUTHZ_ENABLED") == "true" {
			catalogHandler.SetAuthzEngine(authz.NewPolicyEngine(authz.NewRedisPolicyStore(cacheRedisClient(redisClient))))
			log.InfoContext(ctx, "catalog ABAC authorization enabled (Redis policy store)")
		}

	app := fiber.New(fiber.Config{
		Prefork:     false, // disabled: prefork multiplies pgx pools xN and re-executes main (extra listeners collide)
		BodyLimit:   4 * 1024 * 1024,
		ReadTimeout: 30 * time.Second,
		IdleTimeout: 60 * time.Second,
		Concurrency: 256 * 1024,
	})
	app.Use(pmiddleware.CorrelationMiddleware())
	app.Use(pmiddleware.ErrorMiddleware())
	app.Use(security.SecurityHeadersMiddleware())
	app.Use(func(c *fiber.Ctx) error {
		if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
			c.SetUserContext(datasource.WithReadReplica(c.UserContext()))
		}
		return c.Next()
	})
	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://app.bhukkad.com,https://admin.bhukkad.com",
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Authorization,Content-Type,X-Request-ID,X-Tenant-ID,X-User-ID",
		ExposeHeaders:    "X-Request-ID,X-RateLimit-Limit,X-RateLimit-Remaining,X-RateLimit-Reset",
		AllowCredentials: true,
		MaxAge:           86400,
	}))

	// Distributed Redis-backed rate limiting (Phase 1E)
	if os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		app.Use(platformratelimit.MiddlewareWithFailClosed(
			platformratelimit.NewAdaptiveLimiter(platformratelimit.NewRedisSlidingWindowLimiter(redisClient)),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}

	// OpenTelemetry Fiber tracing middleware (Phase 2E)
	app.Use(tracing.FiberTracingMiddleware("catalog-service"))

	// Request duration + queue-depth metrics (Phase 6.3)
	app.Use(platformmetrics.MetricsMiddleware("catalog-service", 10000))
	catalogSLO := platformmetrics.NewSLOTracker(platformmetrics.SLOConfig{Service: "catalog-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	app.Use(platformmetrics.SLOMiddleware(catalogSLO, "catalog-service"))

	// Bluemonday input sanitization (Phase 3B)
	app.Use(platformmiddleware.SanitizeRequestBody(
		platformmiddleware.WithPolicy(platformmiddleware.UGCPolicy),
		platformmiddleware.SkipPath("/metrics"),
		platformmiddleware.SkipPath("/health/live"),
		platformmiddleware.SkipPath("/health/ready"),
		platformmiddleware.SkipPath("/health/detailed"),
	))

	// Cache warming on startup (Phase 2B)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := warmCatalogCache(ctx, log, catalogService); err != nil {
			log.WarnContext(ctx, "cache warming failed",
				"error", err,
			)
		}
	}()

	app.Get("/metrics", func(c *fiber.Ctx) error {
		mfs, err := prometheus.DefaultGatherer.Gather()
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		var buf bytes.Buffer
		for _, mf := range mfs {
			if _, err := expfmt.MetricFamilyToText(&buf, mf); err != nil {
				return c.Status(500).SendString(err.Error())
			}
		}
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8; escaping=underscores")
		return c.Send(buf.Bytes())
	})

	app.Get("/health/live", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.HealthCheck(ctx); err != nil {
			return c.Status(503).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Register all catalog routes via handler
	api := app.Group("/api/v1")
	// Public health endpoints (no auth required)
	api.Get("/health", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	api.Get("/health/ping", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	api.Get("/health/live", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	api.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.HealthCheck(ctx); err != nil {
			return c.Status(503).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})
	catalogHandler.RegisterRoutes(api)

	// Java-path alias without /api/v1 prefix (internal service-to-service).
	app.Get("/internal/menu/snapshot", catalogHandler.InternalHandler.GetInternalMenuSnapshot)


	go func() {
		log.InfoContext(ctx, "starting catalog",
			"port", os.Getenv("PORT"),
		)
		if err := app.Listen(":" + os.Getenv("PORT")); err != nil {
			log.ErrorContext(ctx, "server failed",
				"error", err,
			)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.InfoContext(ctx, "shutting down catalog")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	app.ShutdownWithContext(ctx)
}

// realAuthService wraps platform/auth JWT middleware for catalog service
type realAuthService struct{}

func (s *realAuthService) AuthMiddleware() fiber.Handler {
	return auth.AuthMiddleware()
}

func (s *realAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	return auth.RequireAnyRoleMiddleware(roles...)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return fallback
}

// warmCatalogCache preloads frequently accessed data into the multi-level
// cache to prevent cold-start stampedes at 100K TPS (Phase 2B).
func warmCatalogCache(ctx context.Context, log *logger.Logger, svc *service.CatalogService) error {
	// Warm popular cuisines list
	if _, err := svc.GetAllCuisines(ctx); err != nil {
		log.WarnContext(ctx, "failed to warm cuisines cache",
			"error", err,
		)
	}
	// Warm feed
	if _, err := svc.GetFeed(ctx); err != nil {
		log.WarnContext(ctx, "failed to warm feed cache",
			"error", err,
		)
	}
	log.InfoContext(ctx, "catalog cache warming complete")
	return nil
}

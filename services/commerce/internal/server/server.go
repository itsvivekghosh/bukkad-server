package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/pprof"
	"strings"

	"github.com/gofiber/fiber/v2/middleware/compress"
	pmw "github.com/bhukkad/platform/middleware"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	platformsecurity "github.com/bhukkad/platform/security"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bhukkad/commerce/internal/config"
	delivery_handler "github.com/bhukkad/commerce/internal/handler/delivery"
	order_handler "github.com/bhukkad/commerce/internal/handler/order"
	payment_handler "github.com/bhukkad/commerce/internal/handler/payment"
	"github.com/bhukkad/commerce/internal/middleware"
	"github.com/bhukkad/commerce/internal/observability"
	"github.com/bhukkad/commerce/internal/outbox"
	delivery_repo "github.com/bhukkad/commerce/internal/repository/delivery"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	payment_repo "github.com/bhukkad/commerce/internal/repository/payment"
	delivery_service "github.com/bhukkad/commerce/internal/service/delivery"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/internal/saga"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/resilience"
	"github.com/gofiber/fiber/v2"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

type Server struct {
	app            *fiber.App
	cfg            *config.Config
	db             *database.Pool
	redis          *redis.Client
	kafka          *kafka.Producer
	metrics        *observability.Metrics
	healthChecker  *observability.HealthChecker
	sagaOrch       *saga.BatchedSagaOrchestrator
	outboxProcessor *outbox.OutboxProcessor
	shutdownOnce   sync.Once
	shutdownCh     chan struct{}
}

func New(cfg *config.Config, db *database.Pool, redisClient *redis.Client, kafkaProducer *kafka.Producer) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "Bhukkad Commerce Go",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
		ErrorHandler: customErrorHandler,
	})

	metrics := observability.NewMetrics()
	healthChecker := observability.NewHealthChecker(log.Logger)
	healthChecker.RegisterCheck("database", observability.DatabaseHealthCheckPool(db))
	healthChecker.RegisterCheck("redis", observability.RedisHealthCheckWithInfo(redisClient))
	healthChecker.RegisterCheck("kafka", observability.KafkaHealthCheckProducer(kafkaProducer, cfg.Kafka.Brokers, cfg.Kafka.Topic))

	s := &Server{
		app:           app,
		cfg:           cfg,
		db:            db,
		redis:         redisClient,
		kafka:         kafkaProducer,
		metrics:       metrics,
		healthChecker: healthChecker,
		shutdownCh:    make(chan struct{}),
	}

	// Initialize batched saga orchestrator
	s.sagaOrch = saga.NewBatchedSagaOrchestrator(db, kafkaProducer, nil, nil, nil, 100*time.Millisecond, 100)

	// Transactional outbox relay: publishes order/payment outbox events
	// (written in the same TX as the domain change) to Kafka.
	outboxProcessor := outbox.NewOutboxProcessor(db, kafkaProducer, s.metrics, outbox.OutboxConfig{
		PollInterval: 500 * time.Millisecond,
		BatchSize:    100,
		MaxRetries:   5,
		DLQTopic:     "outbox-dlq",
	})
	if err := outboxProcessor.Start(context.Background()); err != nil {
		log.Warn().Err(err).Msg("failed to start outbox processor")
	}
	s.outboxProcessor = outboxProcessor

	s.setupMiddleware()
	s.setupRoutes()
	s.setupHealthChecks()
	s.startMetricsUpdater()

	return s
}

func (s *Server) setupMiddleware() {
	// Recovery
	s.app.Use(fiberrecover.New())

	// W3C tracecontext propagation: extract incoming trace context into user context
	s.app.Use(obstracing.FiberTracingMiddleware("commerce-service"))

	// Metrics middleware (should be early to capture all requests)
	s.app.Use(s.metrics.HTTPMetricsMiddleware())

	// Access logging (sampled): errors, slow requests, and ~1% of successes.
	// Per-request logging at high TPS dominates IO; metrics carry the rest.
	var accessCounter uint64
	s.app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()
		dur := time.Since(start)
		sampled := atomic.AddUint64(&accessCounter, 1)%100 == 0
		if status >= 400 || dur > time.Second || sampled {
			log.Info().Int("status", status).Str("method", c.Method()).Str("path", c.Path()).Dur("latency", dur).Msg("http_request")
		}
		return err
	})

	// Security headers (applied to every response)
	s.app.Use(platformsecurity.SecurityHeadersMiddlewareWithConfig(platformsecurity.SecurityHeadersCfg{
		Enabled:          true,
		AllowedOrigins:   []string{"https://app.bhukkad.in", "https://www.bhukkad.in"},
		AllowCredentials: true,
		EnableHSTS:       true,
		HSTSMaxAge:       31536000,
		CSP:              "default-src 'self'; base-uri 'self'; block-all-mixed-content",
	}))

	// Hardened CORS (no wildcard origins; credentials only for allowed origins)
	s.app.Use(middleware.HardenedCORS(middleware.SecurityHeadersCfg{
		Enabled:          true,
		AllowedOrigins:   []string{"https://app.bhukkad.in", "https://www.bhukkad.in"},
		AllowCredentials: true,
	}))

	// Response compression: gzip for compressible responses
	s.app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// Request size limits: 4MB body for mutating methods, 1KB query string for GET
	s.app.Use(platformsecurity.RequestSizeLimit(4*1024*1024, 1024))

	// Response size limit: 10MB max response body
	s.app.Use(responseSizeMiddleware(10 * 1024 * 1024))

	// API version deprecation headers
	s.app.Use(apiVersionDeprecationMiddleware("v1", "2027-06-30"))

	// Input validation: WAF-style SQL injection and XSS detection
	s.app.Use(platformsecurity.InputValidation())

	// Bluemonday sanitization of free-text fields (credentials/payment
	// payloads untouched thanks to key restriction).
	s.app.Use(pmw.SanitizeRequestBody(
		pmw.WithPolicy(pmw.UGCPolicy),
		pmw.SanitizeKeys("special_instructions", "customer_name", "name", "address", "notes", "comment", "description", "title", "body"),
		pmw.SkipPath("/metrics"),
		pmw.SkipPath("/health"),
		pmw.SkipPath("/health/live"),
		pmw.SkipPath("/health/ready"),
	))

	// Redis-backed sliding window rate limiter (shared across replicas)
	ipLimit := 100
	keyLimit := 1000
	if v := os.Getenv("RATE_LIMIT_RPS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			ipLimit = n
			keyLimit = n * 10
		}
	}
	s.app.Use(middleware.NewRateLimiter(
		s.redis.GetUnderlyingClient().(*goredis.Client),
		ipLimit,  // default per-IP limit per minute
		keyLimit, // default per-API-key limit per minute
		1*time.Minute,
		nil, // per-endpoint limits (nil => defaults)
	).Middleware())

	// Request timeout middleware
	s.app.Use(timeoutMiddleware(25 * time.Second))

	// Structured logging with correlation IDs
	// structuredLoggingMiddleware superseded by the sampled access log above.
	// s.app.Use(structuredLoggingMiddleware())

	// Request ID
	s.app.Use(middleware.RequestID())

	// Public endpoints (health/metrics/docs) MUST be registered before auth
	// middleware so unauthenticated probes/scrapers can reach them.
	s.app.Get("/health", s.healthChecker.HealthHandler())
	s.app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"service":   "commerce-go",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})
	s.app.Get("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	s.app.Get("/health/ready", func(c *fiber.Ctx) error {
		ctx := c.Context()
		response := s.healthChecker.Check(ctx)

		statusCode := http.StatusOK
		if response.Status != "healthy" {
			statusCode = http.StatusServiceUnavailable
		}

		return c.Status(statusCode).JSON(response)
	})
	s.app.Get("/metrics", s.metrics.PrometheusHandler())

	// Response caching middleware for non-order GET endpoints (e.g., catalog, restaurant listings)
	// Caches GET responses for 60 seconds by default
	s.app.Use(responseCacheMiddleware(s.redis, 60*time.Second, "/orders"))

	// Auth middleware - use platform/auth JWKS validation
	s.app.Use(pmw.CorrelationMiddleware())
	s.app.Use(pmw.ErrorMiddleware())
	s.app.Use(auth.AuthMiddleware())
	s.app.Use(pmw.CorrelationMiddleware())
	s.app.Use(pmw.ErrorMiddleware())
	s.app.Use(auth.AuthMiddleware())
}

func (s *Server) setupRoutes() {
	// Initialize repositories
	orderRepo := order_repo.New(s.db)
	paymentRepo := payment_repo.New(s.db)
	deliveryRepo := delivery_repo.New(s.db)

	// Initialize audit logger for payment operations
	baseLogger := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "stdout",
		ServiceName: "commerce-service",
	})
	auditLogger := logger.NewAuditLogger(baseLogger)

	// Initialize services
	orderSvc := order_service.NewService(orderRepo, s.kafka, s.redis)
	paymentSvc := payment_service.NewService(paymentRepo, s.kafka, s.redis, auditLogger)
	deliverySvc := delivery_service.NewService(deliveryRepo, s.kafka, s.redis)
	giftCardSvc := order_service.NewGiftCardService(orderRepo, s.kafka, s.redis)
	groupOrderSvc := order_service.NewGroupOrderService(orderRepo, s.kafka, s.redis)
	subscriptionSvc := order_service.NewSubscriptionService(orderRepo, s.kafka, s.redis)

	// Initialize handlers
	orderHandler := order_handler.New(orderSvc)
	paymentHandler := payment_handler.New(paymentSvc)
	// Dunning processor: retries due payment dunning runs every minute.
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if err := paymentSvc.ProcessDueDunningRuns(context.Background()); err != nil {
				log.Warn().Err(err).Msg("dunning processing failed")
			}
		}
	}()

	deliveryHandler := delivery_handler.New(deliverySvc)
	giftCardHandler := order_handler.NewGiftCardHandler(giftCardSvc)
	groupOrderHandler := order_handler.NewGroupOrderHandler(groupOrderSvc)
	subscriptionHandler := order_handler.NewSubscriptionHandler(subscriptionSvc, orderSvc)
	customerHandler := order_handler.NewCustomerHandler(orderSvc)
	extendedHandler := order_handler.NewExtendedHandler(orderSvc)
	extraHandler := order_handler.NewExtraHandler(orderSvc, paymentSvc)

	// API routes
	api := s.app.Group("/api/v1")
	api.Use(pmw.TenantMiddleware())

	// OpenAPI / Swagger UI (inline to avoid extra deps)
	doc := fiber.Map{
		"openapi": "3.0.3",
		"info":    fiber.Map{"title": "Commerce Service API", "version": "1.0.0", "description": "Orders, payments, delivery, wallet, subscriptions"},
		"paths": fiber.Map{
			"/health":          fiber.Map{"get": fiber.Map{"summary": "Health check", "responses": fiber.Map{"200": fiber.Map{"description": "OK"}}}},
			"/api/v1/orders":   fiber.Map{"post": fiber.Map{"summary": "Create order", "tags": []string{"orders"}, "responses": fiber.Map{"201": fiber.Map{"description": "Created"}}}},
			"/api/v1/payments": fiber.Map{"post": fiber.Map{"summary": "Create payment", "tags": []string{"payments"}, "responses": fiber.Map{"201": fiber.Map{"description": "Created"}}}},
		},
	}
	s.app.Get("/openapi.json", func(c *fiber.Ctx) error { return c.JSON(doc) })
	s.app.Get("/docs", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(`<!DOCTYPE html><html><head><title>Commerce API Docs</title><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"></head><body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>window.onload=()=>{SwaggerUIBundle({url:"/openapi.json",dom_id:"#swagger-ui"});}</script></body></html>`)
	})

	// Circuit breaker state endpoints
	s.app.Get("/circuit-breakers/kafka", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service":   "kafka",
			"state":     s.kafka.CircuitBreakerState(),
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	s.app.Get("/circuit-breakers/redis", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"service":   "redis",
			"state":     s.redis.CircuitBreakerState(),
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	s.app.Get("/circuit-breakers", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"services": fiber.Map{
				"kafka": s.kafka.CircuitBreakerState(),
				"redis": s.redis.CircuitBreakerState(),
			},
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

paymentBulkhead := resilience.NewBulkhead(resilience.BulkheadConfig{
	MaxConcurrent: 30,  // payments: strict concurrency
	MaxQueue:      200,
})
_ = paymentBulkhead // reserved for payment route bulkhead

// Order routes.
	// orderHandler.RegisterRoutes expects the /api/v1 group and mounts /orders,
	// /carts and /coupons beneath it. Passing an already-nested /orders group
	// here produced /api/v1/orders/orders, so POST /api/v1/orders never
	// matched (404). Register on api instead.
	orderHandler.RegisterRoutes(api)

	// Gift card routes
	giftCardHandler.RegisterRoutes(api)

	// Group order routes
	groupOrderHandler.RegisterRoutes(api)

	// Subscription routes
	subscriptionHandler.RegisterRoutes(api)

	// Customer order history routes
	customerHandler.RegisterRoutes(api)

	// Extended order/coupon/cart/invoice/ETA routes
	extendedHandler.RegisterRoutes(api)

	// Extra controllers (stream/adjunct/assist/growth/internal/legacy/compat/social)
	extraHandler.RegisterRoutes(api)

	// Payment routes
	paymentHandler.RegisterRoutes(api)

	// Delivery routes
	deliveryHandler.RegisterRoutes(api)

}

func (s *Server) Start(ctx context.Context) error {
	// Start pprof profiling server on port 6061 (localhost-only for security)
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
		pprofAddr := "127.0.0.1:6061"
		log.Info().Str("addr", pprofAddr).Msg("Starting pprof server")
		if err := http.ListenAndServe(pprofAddr, mux); err != nil {
			log.Error().Err(err).Msg("pprof server failed")
		}
	}()

	// Start server in goroutine
	errCh := make(chan error, 1)
	go func() {
		log.Info().Str("port", s.cfg.Server.Port).Msg("Starting HTTP server")
		if err := s.app.Listen(":" + s.cfg.Server.Port); err != nil {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info().Msg("Shutting down server...")
		return s.Shutdown(ctx)
	case err := <-errCh:
		return err
	}
}

// Shutdown gracefully shuts down the server and all components
func (s *Server) Shutdown(ctx context.Context) error {
	var err error
	s.shutdownOnce.Do(func() {
		close(s.shutdownCh)

		// 1. Stop accepting new requests
		if err = s.app.ShutdownWithContext(ctx); err != nil {
			log.Error().Err(err).Msg("HTTP server shutdown error")
		}

		// 2. Flush Kafka producer
		if s.sagaOrch != nil {
			s.sagaOrch.Stop()
		}

		// 3. Close outbox processor BEFORE Kafka (outbox needs Kafka to publish)
		if s.outboxProcessor != nil {
			s.outboxProcessor.Stop()
		}

		// 4. Close Kafka producer
		if s.kafka != nil {
			if err := s.kafka.Close(); err != nil {
				log.Error().Err(err).Msg("Kafka producer close error")
			}
		}

		// 4. Close Redis
		if s.redis != nil {
			if err := s.redis.Close(); err != nil {
				log.Error().Err(err).Msg("Redis close error")
			}
		}

		// 5. Close DB pool
		if s.db != nil {
			s.db.Close()
		}

		log.Info().Msg("Graceful shutdown completed")
	})
	return err
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"error":   true,
		"message": message,
		"code":    code,
	})
}

// timeoutMiddleware wraps each request with a context timeout.
// If the handler takes longer than d, a 408 Request Timeout is returned.
func timeoutMiddleware(d time.Duration) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), d)
		defer cancel()
		c.SetUserContext(ctx)

		done := make(chan error, 1)
		go func() {
			defer func() {
				if r := recover(); r != nil {
					done <- fmt.Errorf("panic: %v", r)
				}
			}()
			done <- c.Next()
		}()

		select {
		case err := <-done:
			return err
		case <-ctx.Done():
			log.Warn().
				Str("method", c.Method()).
				Str("path", c.Path()).
				Str("request_id", c.Get("X-Request-ID")).
				Dur("timeout", d).
				Msg("Request timeout")
			return c.Status(fiber.StatusRequestTimeout).JSON(fiber.Map{
				"error":   true,
				"message": "Request timeout",
				"code":    fiber.StatusRequestTimeout,
			})
		}
	}
}

func (s *Server) setupHealthChecks() {
	hc := s.healthChecker

	// Database
	hc.RegisterCheck("database", observability.DatabaseHealthCheckPool(s.db))

	// Redis with circuit breaker state
	hc.RegisterCheck("redis", func(ctx context.Context) observability.HealthCheck {
		if err := s.redis.PingError(ctx); err != nil {
			return observability.HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		if s.redis.CircuitBreakerState() == redis.CircuitBreakerOpen {
			return observability.HealthCheck{Status: "unhealthy", Message: "redis circuit breaker open"}
		}
		return observability.HealthCheck{Status: "healthy", Message: "redis connection OK"}
	})

	// Kafka
	hc.RegisterCheck("kafka", func(ctx context.Context) observability.HealthCheck {
		if s.kafka.CircuitBreakerState() == "open" {
			return observability.HealthCheck{Status: "unhealthy", Message: "kafka circuit breaker open"}
		}
		// Test produce
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := s.kafka.Write(ctx, []byte("health"), []byte("check")); err != nil {
			return observability.HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		return observability.HealthCheck{Status: "healthy", Message: "kafka producer OK"}
	})

	// Saga orchestrator
	hc.RegisterCheck("saga", func(ctx context.Context) observability.HealthCheck {
		// Check saga table not growing unbounded
		var count int64
		err := s.db.QueryRow(ctx, "SELECT COUNT(*) FROM saga_instances WHERE status IN ('RUNNING', 'CREATED')").Scan(&count)
		if err != nil {
			return observability.HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		if count > 100000 {
			return observability.HealthCheck{Status: "unhealthy", Message: fmt.Sprintf("too many pending sagas: %d", count)}
		}
		return observability.HealthCheck{Status: "healthy", Message: fmt.Sprintf("saga pending: %d", count)}
	})
}

// startMetricsUpdater starts a background goroutine that periodically updates
// Prometheus metrics from database pool, circuit breakers, and tracing.
func (s *Server) startMetricsUpdater() {
	go func() {
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-s.shutdownCh:
				return
			case <-ticker.C:
				s.updateMetrics()
			}
		}
	}()
}

func (s *Server) updateMetrics() {
	// Update database pool metrics
	if s.db != nil {
		stat := s.db.Stats()
		s.metrics.UpdateDBPoolMetrics(stat)

		// Update read replica pool metrics
		for i, rp := range s.db.GetReadPools() {
			if rp != nil {
				rs := rp.Stat()
				s.metrics.UpdateReadReplicaPoolMetrics(fmt.Sprintf("replica-%d", i), rs)
			}
		}
	}

	// Update circuit breaker metrics
	if s.kafka != nil {
		state := s.kafka.CircuitBreakerState()
		s.metrics.UpdateCircuitBreakerMetrics("kafka", state)
	}
	if s.redis != nil {
		state := s.redis.CircuitBreakerState()
		var stateStr string
		switch state {
		case redis.CircuitBreakerClosed:
			stateStr = "closed"
		case redis.CircuitBreakerOpen:
			stateStr = "open"
		case redis.CircuitBreakerHalfOpen:
			stateStr = "half_open"
		default:
			stateStr = "unknown"
		}
		s.metrics.UpdateCircuitBreakerMetrics("redis", stateStr)
	}

	// Update trace sampling rate (if configured)
	// This would be set from tracing configuration
	s.metrics.SetTraceSamplingRate(0.1) // 10% default sampling
}

// structuredLoggingMiddleware logs each request as a structured JSON event
// with correlation IDs for distributed tracing.
func structuredLoggingMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Extract or generate request ID
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			if rid, ok := c.Locals("request_id").(string); ok {
				requestID = rid
			}
		}

		// Extract trace ID if present
		traceID := c.Get("traceparent")

		err := c.Next()

		latency := time.Since(start)

		event := log.Info().
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", c.Response().StatusCode()).
			Dur("latency", latency).
			Str("request_id", requestID).
			Str("trace_id", traceID).
			Str("client_ip", c.IP()).
			Str("user_agent", c.Get("User-Agent"))

		if traceID != "" {
			event = event.Str("trace_id", traceID)
		}

		if err != nil {
			event = event.Err(err).Str("level", "error")
		} else if c.Response().StatusCode() >= 500 {
			event = event.Str("level", "error")
		} else if c.Response().StatusCode() >= 400 {
			event = event.Str("level", "warn")
		}

		event.Msg("HTTP request completed")

		return err
	}
}

// responseSizeMiddleware limits the size of response bodies to prevent
// memory exhaustion from overly large responses.
func responseSizeMiddleware(maxSize int64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err != nil {
			return err
		}

		bodySize := int64(len(c.Response().Body()))
		if bodySize > maxSize {
			c.Response().Reset()
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"error":   "response too large",
				"max_size": maxSize,
				"actual_size": bodySize,
			})
		}

		return nil
	}
}

// apiVersionDeprecationMiddleware adds deprecation headers to API responses
// for versioned endpoints, warning clients about upcoming sunsets.
func apiVersionDeprecationMiddleware(apiVersion, sunsetDate string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err != nil {
			return err
		}

		// Only add deprecation headers for versioned API paths
		if !strings.HasPrefix(c.Path(), "/api/") {
			return nil
		}

		c.Set("Deprecation", "true")
		c.Set("Sunset", sunsetDate)
		c.Set("Link", fmt.Sprintf(`</api/v%d>; rel="successor-version"`, 1))

		return nil
	}
}

// responseCacheMiddleware caches GET responses for non-order endpoints to reduce
// database load. It skips endpoints matching the excludePathPrefix (e.g. "/orders")
// and only caches GET requests with a 200 response.
func responseCacheMiddleware(redisClient *redis.Client, ttl time.Duration, excludePathPrefix string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Only cache GET requests
		if c.Method() != fiber.MethodGet {
			return c.Next()
		}

		// Skip excluded paths (e.g., order creation/mutation endpoints)
		if strings.HasPrefix(c.Path(), excludePathPrefix) {
			return c.Next()
		}

		cacheKey := fmt.Sprintf("cache:%s:%s", c.Path(), c.Query(""))

		// Try to get cached response
		cached, err := redisClient.Get(c.Context(), cacheKey).Result()
		if err == nil && cached != "" {
			c.Set("X-Cache", "HIT")
			return c.Status(200).SendString(cached)
		}

		// Execute the handler
		err = c.Next()
		if err != nil {
			return err
		}

		// Only cache successful responses
		if c.Response().StatusCode() != 200 {
			return nil
		}

		body := c.Response().Body()
		if len(body) == 0 {
			return nil
		}

		// Cache the response
		_ = redisClient.Set(c.Context(), cacheKey, string(body), ttl)
		c.Set("X-Cache", "MISS")

		return nil
	}
}

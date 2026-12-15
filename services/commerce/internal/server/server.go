package server

import (
	"context"
	"fmt"
	pmw "github.com/bhukkad/platform/middleware"
	"os"
	"strconv"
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
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/bhukkad/platform/auth"
	"github.com/gofiber/fiber/v2"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"
	goredis "github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

type Server struct {
	app           *fiber.App
	cfg           *config.Config
	db            *database.Pool
	redis         *redis.Client
	kafka         *kafka.Producer
	metrics       *observability.Metrics
	healthChecker *observability.HealthChecker
}

func New(cfg *config.Config, db *database.Pool, redisClient *redis.Client, kafkaProducer *kafka.Producer) *Server {
	app := fiber.New(fiber.Config{
		AppName:      "Bhukkad Commerce Go",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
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
	}

	// Transactional outbox relay: publishes order/payment outbox events
	// (written in the same TX as the domain change) to Kafka.
	outboxProcessor := outbox.NewOutboxProcessor(db, kafkaProducer, outbox.OutboxConfig{
		PollInterval: 500 * time.Millisecond,
		BatchSize:    100,
		MaxRetries:   5,
	})
	if err := outboxProcessor.Start(context.Background()); err != nil {
		log.Warn().Err(err).Msg("failed to start outbox processor")
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	// Recovery
	s.app.Use(fiberrecover.New())

	// W3C tracecontext propagation: extract incoming trace context into user context
	s.app.Use(middleware.TracePropagationMiddleware())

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
	s.app.Use(middleware.SecurityHeaders(middleware.SecurityHeadersCfg{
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

	// Request size limits: 4MB body for mutating methods, 1KB query string for GET
	s.app.Use(middleware.RequestSizeLimit(4*1024*1024, 1024))

	// Input validation: WAF-style SQL injection and XSS detection
	s.app.Use(middleware.InputValidation())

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
	s.app.Get("/health/ready", s.healthChecker.HealthHandler())
	s.app.Get("/metrics", s.metrics.PrometheusHandler())

	// Auth middleware - use platform/auth JWKS validation
	s.app.Use(pmw.CorrelationMiddleware())
	s.app.Use(auth.AuthMiddleware())
}

func (s *Server) setupRoutes() {
	// Initialize repositories
	orderRepo := order_repo.New(s.db)
	paymentRepo := payment_repo.New(s.db)
	deliveryRepo := delivery_repo.New(s.db)

	// Initialize services
	orderSvc := order_service.NewService(orderRepo, s.kafka, s.redis)
	paymentSvc := payment_service.NewService(paymentRepo, s.kafka, s.redis)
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
	subscriptionHandler := order_handler.NewSubscriptionHandler(subscriptionSvc)
	customerHandler := order_handler.NewCustomerHandler(orderSvc)
	extendedHandler := order_handler.NewExtendedHandler(orderSvc)
	extraHandler := order_handler.NewExtraHandler(orderSvc, paymentSvc)

	// API routes
	api := s.app.Group("/api/v1")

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

	// Order routes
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
		return s.app.ShutdownWithContext(ctx)
	case err := <-errCh:
		return err
	}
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
			// Recover here: a panic in this goroutine bypasses Fiber's
			// recover middleware (different goroutine) and would crash
			// the whole process.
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

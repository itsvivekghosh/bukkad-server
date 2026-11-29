package server

import (
	"context"
	"time"

	"github.com/bhukkad/commerce-go/internal/config"
	order_handler "github.com/bhukkad/commerce-go/internal/handler/order"
	payment_handler "github.com/bhukkad/commerce-go/internal/handler/payment"
	delivery_handler "github.com/bhukkad/commerce-go/internal/handler/delivery"
	"github.com/bhukkad/commerce-go/internal/middleware"
	"github.com/bhukkad/commerce-go/internal/observability"
	order_repo "github.com/bhukkad/commerce-go/internal/repository/order"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	delivery_repo "github.com/bhukkad/commerce-go/internal/repository/delivery"
	order_service "github.com/bhukkad/commerce-go/internal/service/order"
	payment_service "github.com/bhukkad/commerce-go/internal/service/payment"
	delivery_service "github.com/bhukkad/commerce-go/internal/service/delivery"
	"github.com/bhukkad/commerce-go/pkg/database"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/rs/zerolog/log"
)

type Server struct {
	app       *fiber.App
	cfg       *config.Config
	db        *database.Pool
	redis     *redis.Client
	kafka     *kafka.Producer
	metrics   *observability.Metrics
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
	healthChecker.RegisterCheck("database", observability.DatabaseHealthCheck(db))
	healthChecker.RegisterCheck("redis", func(ctx context.Context) observability.HealthCheck {
		if err := redisClient.PingError(ctx); err != nil {
			return observability.HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		return observability.HealthCheck{Status: "healthy", Message: "Redis connection OK"}
	})

	s := &Server{
		app:           app,
		cfg:           cfg,
		db:            db,
		redis:         redisClient,
		kafka:         kafkaProducer,
		metrics:       metrics,
		healthChecker: healthChecker,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	// Recovery
	s.app.Use(recover.New())

	// Metrics middleware (should be early to capture all requests)
	s.app.Use(s.metrics.HTTPMetricsMiddleware())

	// Logger
	s.app.Use(logger.New(logger.Config{
		Format:     "${time} ${status} ${method} ${path} ${latency}\n",
		TimeFormat: "2006-01-02T15:04:05.000Z",
		TimeZone:   "UTC",
	}))

	// CORS
	s.app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Origin,Content-Type,Accept,Authorization,X-Request-ID",
		AllowCredentials: true,
		MaxAge:           86400,
	}))

	// Rate limiter
	s.app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Rate limit exceeded",
			})
		},
	}))

	// Request ID
	s.app.Use(middleware.RequestID())

	// Auth middleware
	s.app.Use(middleware.Auth())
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
	deliveryHandler := delivery_handler.New(deliverySvc)
	giftCardHandler := order_handler.NewGiftCardHandler(giftCardSvc)
	groupOrderHandler := order_handler.NewGroupOrderHandler(groupOrderSvc)
	subscriptionHandler := order_handler.NewSubscriptionHandler(subscriptionSvc)
	customerHandler := order_handler.NewCustomerHandler(orderSvc)
	extendedHandler := order_handler.NewExtendedHandler(orderSvc)
	extraHandler := order_handler.NewExtraHandler(orderSvc, paymentSvc)

	// API routes
	api := s.app.Group("/api/v1")

	// Health check
	s.app.Get("/health", s.healthChecker.HealthHandler())

	// Metrics endpoint
	s.app.Get("/metrics", s.metrics.PrometheusHandler())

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

	// Health check (legacy)
	s.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"service":   "commerce-go",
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
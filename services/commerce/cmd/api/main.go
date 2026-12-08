package main

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/commerce/internal/handler"
	"github.com/bhukkad/commerce/internal/repository"
	"github.com/bhukkad/commerce/internal/service"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/redis"
	"github.com/bhukkad/platform/config"
	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

var db *sql.DB

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.PingContext(ctx); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	// Initialize Redis client
	redisClient, err := redis.NewRedisClient(config.RedisConfig{
		Host:     os.Getenv("REDIS_HOST"),
		Port:     6379,
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0,
		PoolSize: 100,
	})
	if err != nil {
		slog.Error("failed to create Redis client", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Initialize Kafka producer
	kafkaBrokers := os.Getenv("KAFKA_BROKERS")
	if kafkaBrokers == "" {
		kafkaBrokers = "localhost:9092"
	}
	kafkaProducer := kafka.NewProducer([]string{kafkaBrokers}, "commerce-events")
	if err != nil {
		slog.Error("failed to create Kafka producer", "error", err)
		os.Exit(1)
	}
	defer kafkaProducer.Close()

	// ---- Repositories ----
	orderItemRepo := repository.NewSQLOrderItemRepository(db)
	orderRepo := repository.NewOrderRepository(db, orderItemRepo)
	paymentRepo := repository.NewPaymentRepository(db)
	walletBalanceRepo := repository.NewWalletBalanceRepository(db)
	walletTxnRepo := repository.NewWalletTransactionRepository(db)
	deliveryAgentRepo := repository.NewDeliveryAgentRepository(db)
	deliveryAssignmentRepo := repository.NewDeliveryAssignmentRepository(db)
	cartRepo := repository.NewSQLCartRepository(db)
	cartItemRepo := repository.NewSQLCartItemRepository(db)
	subPlanRepo := repository.NewSQLSubscriptionPlanRepository(db)
	subDeliveryRepo := repository.NewSQLSubscriptionDeliveryRepository(db)
	giftCardRepo := repository.NewSQLGiftCardRepository(db)
	groupOrderRepo := repository.NewSQLGroupOrderRepository(db)
	dunningRepo := repository.NewSQLDunningRunRepository(db)
	settlementRunRepo := repository.NewSQLSettlementRunRepository(db)
	restaurantSettlementRepo := repository.NewSQLRestaurantSettlementRepository(db)

	// ---- Services ----
	orderService := service.NewOrderService(orderRepo, orderItemRepo)
	paymentService := service.NewPaymentService(paymentRepo, walletBalanceRepo, walletTxnRepo)
	walletService := service.NewWalletService(walletBalanceRepo, walletTxnRepo)
	deliveryService := service.NewDeliveryService(deliveryAgentRepo, deliveryAssignmentRepo)
	cartService := service.NewCartService(cartRepo, cartItemRepo)
	subService := service.NewSubscriptionService(subPlanRepo, subDeliveryRepo, orderRepo, orderItemRepo, &service.SubscriptionProperties{Enabled: true})
	giftCardService := service.NewGiftCardService(giftCardRepo)
	groupOrderService := service.NewGroupOrderService(groupOrderRepo)
	dunningService := service.NewDunningService(dunningRepo)
	settlementService := service.NewSettlementService(settlementRunRepo, restaurantSettlementRepo)
	couponService := service.NewCouponService()

	// ---- Handlers ----
	orderHandler := handler.NewOrderHandler(orderService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	walletHandler := handler.NewWalletHandler(walletService)
	deliveryHandler := handler.NewDeliveryHandler(deliveryService)
	healthHandler := handler.NewHealthHandler()
	cartHandler := handler.NewCartHandler(cartService)
	subHandler := handler.NewSubscriptionHandler(subService)
	giftCardHandler := handler.NewGiftCardHandler(giftCardService)
	groupOrderHandler := handler.NewGroupOrderHandler(groupOrderService)
	dunningHandler := handler.NewDunningHandler(dunningService)
	settlementHandler := handler.NewSettlementHandler(settlementService)
	couponHandler := handler.NewCouponHandler(couponService)
	customerOrderHandler := handler.NewCustomerOrderHandler(orderService)

	// ---- Rate limiter (Redis-backed distributed) ----
	rateLimiter := middleware.NewRateLimiter(redisClient, middleware.DefaultRateLimitConfig())

	// ---- Router (registers all routes) ----
	router := handler.NewRouter(
		orderHandler,
		paymentHandler,
		walletHandler,
		deliveryHandler,
		healthHandler,
		cartHandler,
		subHandler,
		giftCardHandler,
		groupOrderHandler,
		dunningHandler,
		settlementHandler,
		couponHandler,
		customerOrderHandler,
		rateLimiter.Middleware(),
	)
	app := router.App()

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("commerce-api-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	app.Get("/metrics", observability.FiberMetricsHandler())
	app.Get("/health/live", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"status": "ok"}) })
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.PingContext(ctx); err != nil {
			return c.Status(503).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Rider self-service endpoints (Java RiderSelfController)
	riderSelfHandler := handler.NewRiderSelfHandler(deliveryService)
	deliveryGroup := app.Group("/api/v1/delivery")
	deliveryGroup.Get("/profile", riderSelfHandler.GetProfile)
	deliveryGroup.Put("/profile", riderSelfHandler.UpdateProfile)
	deliveryGroup.Put("/toggle-availability", riderSelfHandler.ToggleAvailability)
	deliveryGroup.Put("/update-location", riderSelfHandler.UpdateLocation)
	deliveryGroup.Get("/earnings/summary", riderSelfHandler.GetEarningsSummary)
	deliveryGroup.Get("/earnings", riderSelfHandler.GetEarnings)
	deliveryGroup.Get("/earnings/cursor", riderSelfHandler.GetEarningsCursor)
	deliveryGroup.Get("/available-orders", riderSelfHandler.GetAvailableOrders)
	deliveryGroup.Get("/active-deliveries", riderSelfHandler.GetActiveDeliveries)
	deliveryGroup.Get("/delivery-history", riderSelfHandler.GetDeliveryHistory)
	deliveryGroup.Post("/:orderId/accept", riderSelfHandler.AcceptDelivery)
	deliveryGroup.Post("/batches", riderSelfHandler.CreateBatch)
	deliveryGroup.Get("/batches/active", riderSelfHandler.GetActiveBatches)

	go func() {
		slog.Info("starting commerce service", "port", "8103")
		if err := app.Listen(":8103"); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down commerce service...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	app.ShutdownWithContext(shutdownCtx)
}
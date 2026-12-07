package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/bhukkad/commerce/internal/config"
	"github.com/bhukkad/commerce/internal/handler"
	"github.com/bhukkad/commerce/internal/middleware"
	"github.com/bhukkad/commerce/internal/repository"
	"github.com/bhukkad/commerce/internal/service"
	"github.com/bhukkad/platform/outbox"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/resilience"
	"github.com/bhukkad/platform/migrate"
)

func main() {
	cfg, err := config.Load(os.Getenv("COMMERCE_CONFIG_FILE"))
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Auto-migrate: ensure required tables exist
	_ = migrate.Run(context.Background(), db, `
		CREATE TABLE IF NOT EXISTS outbox_events (
			id bigserial PRIMARY KEY,
			aggregate_id bigint NOT NULL,
			aggregate_type character varying(50) NOT NULL,
			event_type character varying(80) NOT NULL,
			payload text NOT NULL,
			status character varying(20) NOT NULL DEFAULT 'pending',
			created_at timestamp(6) without time zone NOT NULL DEFAULT NOW(),
			processed_at timestamp(6) without time zone
		);
	`)

	// Initialize repositories
	orderItemRepo := repository.NewSQLOrderItemRepository(db)
	orderRepo := repository.NewOrderRepository(db, orderItemRepo)
	paymentRepo := repository.NewPaymentRepository(db)
	walletBalanceRepo := repository.NewWalletBalanceRepository(db)
	walletTxnRepo := repository.NewWalletTransactionRepository(db)


	// Initialize services
	orderService := service.NewOrderService(orderRepo, orderItemRepo)
	outboxClient := outbox.NewClient(outbox.NewSQLRepository(db))

	// Start outbox relay (publishes pending events to the log publisher).
	relay := outbox.NewRelay(outboxClient, outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error {
		log.Printf("outbox publish: type=%s aggregate=%s", e.EventType, e.AggregateID)
		return nil
	}), 5*time.Second, 100, 5)
	go relay.Run(context.Background())
	orderService.SetEventPublisher(&service.OutboxEventPublisher{Client: outboxClient})
	paymentService := service.NewPaymentService(paymentRepo, walletBalanceRepo, walletTxnRepo)
	walletService := service.NewWalletService(walletBalanceRepo, walletTxnRepo)
	deliveryService := service.NewDeliveryService(repository.NewDeliveryAgentRepository(db), repository.NewDeliveryAssignmentRepository(db))


	// Advanced services
	cartService := service.NewCartService(repository.NewSQLCartRepository(db), repository.NewSQLCartItemRepository(db))
	subscriptionService := service.NewSubscriptionService(
		repository.NewSQLSubscriptionPlanRepository(db),
		repository.NewSQLSubscriptionDeliveryRepository(db),
		orderRepo,
		orderItemRepo,
		&service.SubscriptionProperties{Enabled: true},
	)
	giftCardService := service.NewGiftCardService(repository.NewSQLGiftCardRepository(db))
	groupOrderService := service.NewGroupOrderService(repository.NewSQLGroupOrderRepository(db))
	dunningService := service.NewDunningService(repository.NewSQLDunningRunRepository(db))
	settlementService := service.NewSettlementService(repository.NewSQLSettlementRunRepository(db), repository.NewSQLRestaurantSettlementRepository(db))

	// Initialize handlers
	orderHandler := handler.NewOrderHandler(orderService)
	paymentHandler := handler.NewPaymentHandler(paymentService)
	walletHandler := handler.NewWalletHandler(walletService)
	deliveryHandler := handler.NewDeliveryHandler(deliveryService)
	cartHandler := handler.NewCartHandler(cartService)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService)
	giftCardHandler := handler.NewGiftCardHandler(giftCardService)
	groupOrderHandler := handler.NewGroupOrderHandler(groupOrderService)
	dunningHandler := handler.NewDunningHandler(dunningService)
	settlementHandler := handler.NewSettlementHandler(settlementService)
	couponService := service.NewCouponService()
	couponHandler := handler.NewCouponHandler(couponService)
	customerOrderHandler := handler.NewCustomerOrderHandler(orderService)
	healthHandler := handler.NewHealthHandler()

	// JWT authorization middleware
	authzValidator, authzEnabled := middleware.NewJWTValidatorFromEnv()
	authzFilter := middleware.NewAuthorizationFilter(authzValidator, authzEnabled, "commerce-default", "http")

	router := handler.NewRouter(
		orderHandler, paymentHandler, walletHandler, deliveryHandler, healthHandler,
		cartHandler, subscriptionHandler, giftCardHandler, groupOrderHandler,
		dunningHandler, settlementHandler, couponHandler, customerOrderHandler,
		authzFilter.Middleware(),
	)
	app := router.App()

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("commerce-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		log.Fatalf("failed to setup observability: %v", err)
	}
	defer obsShutdown()

	// Resilience middleware
	authzMiddleware := resilience.NewResilienceMiddleware()
	app.Use(authzMiddleware.Middleware())

	app.Get("/metrics", observability.FiberMetricsHandler())

	// Start server
	port := cfg.Port

	go func() {
		log.Printf("Commerce service starting on port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down commerce service...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Commerce service stopped")
}

package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/engagement/internal/controller"
	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/bhukkad/engagement/internal/service/ai"
	"github.com/bhukkad/engagement/internal/service/live"
	"github.com/bhukkad/engagement/internal/service/notification"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/bhukkad/platform/observability"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var db *pgxpool.Pool
var redisClient *redis.Client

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
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Initialize Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient = redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer redisClient.Close()

	// Initialize repositories
	postRepo := repository.NewPostRepository(db)
	loyaltyRepo := repository.NewLoyaltyRepository(db)
	fraudRepo := repository.NewFraudRepository(db)
	notificationRepo := repository.NewNotificationRepository(db)
	orderFromPostRepo := repository.NewOrderFromPostRepository(db)
	loyaltyReconRepo := repository.NewLoyaltyReconciliationRepository(db)
	referralTrackingRepo := repository.NewReferralTrackingRepository(db)
	trendingDishRepo := repository.NewTrendingDishRepository(db)
	attachmentRepo := repository.NewAttachmentRepository(db)

	// Initialize core services
	engagementService := service.NewEngagementService(db)

	// Initialize domain services
	idempotencyService := service.NewOrderFromPostIdempotencyService(db)
	_ = service.NewPostOrderConversionService(postRepo, orderFromPostRepo, db, idempotencyService)
	_ = service.NewLoyaltyReconciliationService(loyaltyRepo, loyaltyReconRepo, db)
	_ = service.NewReferralTrackingService(referralTrackingRepo, loyaltyRepo, db)
	_ = service.NewFraudScoringEngine(fraudRepo, db)
	_ = service.NewTrendingDishService(trendingDishRepo, db)
	_ = service.NewAttachmentService(attachmentRepo, db, 
		service.NewAttachmentValidator(10*1024*1024, nil, nil),
		service.NewLocalStorageBackend("/tmp/uploads", "http://localhost:8104/uploads"))

	// Initialize AI services
	embeddingProvider := ai.NewSimpleEmbeddingProvider(384)
	vectorStore := ai.NewInMemoryVectorStore()
	intentClassifier := ai.NewKeywordIntentClassifier()
	knowledgeSources := ai.DefaultKnowledgeSources()
	supportBotService := ai.NewSupportBotService(
		intentClassifier,
		vectorStore,
		embeddingProvider,
		knowledgeSources,
		db,
	)
	knowledgeIngestionService := ai.NewKnowledgeIngestionService(vectorStore, embeddingProvider, knowledgeSources)
	
	// Ingest knowledge on startup
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		knowledgeIngestionService.IngestAll(ctx)
	}()

	// Initialize live services
	replayStore := live.NewRedisOrderLiveReplayStore(redisClient)
	orderLiveRelay := live.NewRedisOrderLiveRelay(redisClient, replayStore)
	orderLiveSseBridge := live.NewOrderLiveSseBridge(orderLiveRelay, replayStore)
	kitchenLiveSseBridge := live.NewKitchenLiveSseBridge(redisClient)
	riderLiveSseBridge := live.NewRiderLiveSseBridge(redisClient)
	sseHeartbeatScheduler := live.NewSseHeartbeatScheduler(30 * time.Second)
	sseHeartbeatScheduler.Start(ctx)
	defer sseHeartbeatScheduler.Stop()

	// Initialize notification services
	twilioConfig := notification.TwilioConfig{
		AccountSID: os.Getenv("TWILIO_ACCOUNT_SID"),
		AuthToken:  os.Getenv("TWILIO_AUTH_TOKEN"),
		FromNumber: os.Getenv("TWILIO_FROM_NUMBER"),
	}
	twilioSender := notification.NewTwilioSmsSender(twilioConfig)
	emailChannel := notification.NewEmailNotificationChannel(
		os.Getenv("SMTP_HOST"), 
		587, 
		os.Getenv("SMTP_USER"), 
		os.Getenv("SMTP_PASSWORD"), 
		os.Getenv("FROM_EMAIL"),
	)
	pushChannel := notification.NewPushNotificationChannel(
		os.Getenv("FIREBASE_KEY"),
		os.Getenv("APNS_KEY"),
	)

	dispatcher := notification.NewNotificationDispatcher(notificationRepo)
	dispatcher.RegisterChannel(notification.NewResilientNotificationChannel(twilioSender, notificationRepo))
	dispatcher.RegisterChannel(notification.NewResilientNotificationChannel(emailChannel, notificationRepo))
	dispatcher.RegisterChannel(notification.NewResilientNotificationChannel(pushChannel, notificationRepo))

	// Initialize SSE handlers
	chatbotSseHandler := service.NewChatbotSSEHandler(orderLiveRelay, replayStore)

	// Initialize controllers
	postController := controller.NewPostController(engagementService)
	orderFromPostController := controller.NewOrderFromPostController(engagementService)
	chatbotController := controller.NewChatBotController(engagementService, supportBotService, chatbotSseHandler)
	fraudController := controller.NewFraudController(engagementService)
	growthController := controller.NewGrowthController(engagementService)
	loyaltySelfController := controller.NewLoyaltySelfController(engagementService)
	liveStreamController := controller.NewLiveStreamController(
		engagementService, 
		orderLiveSseBridge, 
		kitchenLiveSseBridge, 
		riderLiveSseBridge,
	)
	referralController := controller.NewReferralController(engagementService)
	fraudAlertController := controller.NewFraudAlertController(engagementService)
	surveyController := controller.NewSurveyController(engagementService)
	chatWebSocketController := controller.NewChatWebSocketController(engagementService)

	app := fiber.New(fiber.Config{
		Prefork:     true,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	app.Use(cors.New())

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("engagement-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	app.Get("/metrics", observability.FiberMetricsHandler())

	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Register all routes
	api := app.Group("/api/v1")
	
	postController.RegisterRoutes(api)
	orderFromPostController.RegisterRoutes(api)
	chatbotController.RegisterRoutes(api)
	fraudController.RegisterRoutes(api)
	growthController.RegisterRoutes(api)
	loyaltySelfController.RegisterRoutes(api)
	liveStreamController.RegisterRoutes(api)
	referralController.RegisterRoutes(api)
	fraudAlertController.RegisterRoutes(api)
	surveyController.RegisterRoutes(api)
	chatWebSocketController.RegisterRoutes(api)

	// Support tickets
	api.Get("/support/tickets", func(c *fiber.Ctx) error {
		tickets, err := engagementService.ListSupportTickets(c.Context())
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"tickets": tickets})
	})
	api.Post("/support/tickets", func(c *fiber.Ctx) error {
		var req struct {
			UserID  int64  `json:"user_id"`
			Subject string `json:"subject" binding:"required"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		if req.Subject == "" {
			return c.Status(400).JSON(fiber.Map{"error": "subject is required"})
		}
		ticket, err := engagementService.CreateSupportTicket(c.Context(), req.UserID, req.Subject)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(201).JSON(ticket)
	})

	// Notifications
	api.Post("/notifications/test", func(c *fiber.Ctx) error {
		var req struct {
			UserID   string `json:"user_id" validate:"required"`
			Channel  string `json:"channel" validate:"required"`
			Template string `json:"template" validate:"required"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		err := dispatcher.Send(c.Context(), &repository.Notification{
			ID:        "test-" + time.Now().Format("20060102150405"),
			UserID:    req.UserID,
			Channel:   req.Channel,
			Template:  req.Template,
			Subject:   "Test Notification",
			Body:      "This is a test notification",
			Status:    "pending",
			CreatedAt: time.Now(),
		})
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "notification sent"})
	})

	// Loyalty points alias
	api.Get("/customers/loyalty-points", func(c *fiber.Ctx) error {
		userID := c.Query("user_id")
		if userID == "" {
			return c.Status(400).JSON(fiber.Map{"error": "user_id required"})
		}
		points, err := engagementService.GetLoyaltyPoints(c.Context(), userID)
		if err != nil {
			return c.JSON(fiber.Map{"user_id": userID, "points": 0})
		}
		return c.JSON(fiber.Map{"user_id": userID, "points": points})
	})

	go func() {
		slog.Info("starting engagement service", "port", "8104")
		if err := app.Listen(":8104"); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down engagement service...")
	app.ShutdownWithTimeout(60 * time.Second)
}
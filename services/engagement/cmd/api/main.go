package main

import (
	"context"
	"database/sql"
	platformmetrics "github.com/bhukkad/platform/metrics"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/logger"
	platformRuntime "github.com/bhukkad/platform/runtime"
	"github.com/bhukkad/platform/security"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/engagement/internal/controller"
	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/bhukkad/engagement/internal/service/ai"
	"github.com/bhukkad/engagement/internal/service/live"
	"github.com/bhukkad/engagement/internal/service/notification"
	"github.com/bhukkad/platform/auth"
	platformdb "github.com/bhukkad/platform/database"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/observability"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	"github.com/bhukkad/platform/outbox"
	platformratelimit "github.com/bhukkad/platform/ratelimit"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

var db *pgxpool.Pool
var redisClient *redis.Client
var sqlDB *sql.DB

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
		ServiceName: "engagement-service",
	})
	defer log.Shutdown()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.ErrorContext(ctx, "DATABASE_URL is required")
		os.Exit(1)
	}
	var err error
	maxConns, minConns := platformdb.PoolBudgetFromEnv("ENGAGEMENT_DB_MAX_CONNS", 500, false)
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
		log.ErrorContext(ctx, "failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB = stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

	// Initialize Redis
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient = redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	defer redisClient.Close()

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
		log.WarnContext(ctx, "failed to initialize JWKS manager at startup; will retry lazily on first authenticated request", "error", err)
	}

	// Initialize outbox for reliable event publishing
	outboxRepo := outbox.NewSQLRepository(sqlDB)
	outboxClient := outbox.NewClient(outboxRepo)

	// Relay platform outbox events to Kafka when brokers are configured.
	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		kafkaProducer := kafka.NewProducer(strings.Split(brokers, ","), "engagement-events")
		outboxRelay := outbox.NewRelay(outboxClient, func(ctx context.Context, e *outbox.Event) error {
			return kafkaProducer.Publish(ctx, []byte(e.EventType), e.Payload)
		}, 500*time.Millisecond, 100, 10)
		go outboxRelay.Run(context.Background())
	}

	// Initialize repositories used by the notification dispatcher.
	// EngagementService constructs its own domain repositories internally.
	notificationRepo := repository.NewNotificationRepository(db)

	// Initialize AI services: real OpenAI/pgvector providers when configured,
	// otherwise deterministic in-memory fallbacks for local development.
	intentClassifier := ai.NewMLIntentClassifierWithEndpoint(os.Getenv("INTENT_MODEL_ENDPOINT"))
	var embeddingProvider ai.EmbeddingProvider = ai.NewMockEmbeddingProvider(384)
	var vectorStore ai.VectorStore = ai.NewInMemoryVectorStore(384)
	var supportBot ai.SupportBotService = ai.NewMockSupportBotService(intentClassifier)
	if apiKey := os.Getenv("OPENAI_API_KEY"); apiKey != "" {
		openAIProvider := ai.NewOpenAIEmbeddingProvider(apiKey, os.Getenv("OPENAI_EMBEDDING_MODEL"))
		embeddingProvider = openAIProvider
		vectorStore = ai.NewPGVectorStoreWithPool(db, openAIProvider.Dimension())
		supportBot = ai.NewSupportBotServiceImpl(apiKey, os.Getenv("OPENAI_MODEL"))
	}
	_ = embeddingProvider
	_ = vectorStore
	commerceBaseURL := os.Getenv("COMMERCE_SERVICE_URL")
	if commerceBaseURL == "" {
		commerceBaseURL = "http://commerce:8080"
	}
	commerceClient := ai.NewCommerceOrderClient(commerceBaseURL, os.Getenv("COMMERCE_SERVICE_TOKEN"))
	catalogBaseURL := os.Getenv("CATALOG_SERVICE_URL")
	if catalogBaseURL == "" {
		catalogBaseURL = "http://catalog:8101"
	}
	catalogClient := ai.NewCatalogClient(catalogBaseURL, os.Getenv("CATALOG_SERVICE_TOKEN"))
	engagementBaseURL := os.Getenv("ENGAGEMENT_SERVICE_URL")
	if engagementBaseURL == "" {
		engagementBaseURL = "http://localhost:8104"
	}

	// Initialize live services
	orderLiveSseBridge := live.NewOrderLiveSseBridge()
	kitchenLiveSseBridge := live.NewKitchenLiveSseBridge()
	riderLiveSseBridge := live.NewRiderLiveSseBridge()

	// Initialize core services (needs live bridges); built before the AI
	// tool registry so local tools (loyalty, fraud) can delegate to it.
	engagementService := service.NewEngagementService(db, outboxClient, orderLiveSseBridge, kitchenLiveSseBridge, riderLiveSseBridge)

	toolRegistry := ai.DefaultToolRegistry(
		commerceClient,
		commerceClient,
		ai.NewSupportTicketHTTPClient(engagementBaseURL, ""),
		vectorStore,
		embeddingProvider,
		ai.NewMenuLookupTool(catalogClient),
		ai.NewRestaurantSearchTool(catalogClient),
		ai.NewLoyaltyCheckerTool(engagementService),
		ai.NewFraudCheckerTool(engagementService),
		ai.NewDeliveryTrackerTool(commerceClient),
		ai.NewPromotionValidatorTool(commerceClient),
		ai.NewSurveyGeneratorTool(),
	)
	_ = toolRegistry
	if bot, ok := supportBot.(*ai.SupportBotServiceImpl); ok {
		bot.SetToolRegistry(toolRegistry)
	}

	// Initialize engagement event publisher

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
	engagementService.SetNotificationDispatcher(dispatcher)

	// Initialize SSE handlers
	var replayStore *live.OrderLiveReplayStore
	if redisClient != nil {
		replayStore = live.NewRedisOrderLiveReplayStore(redisClient, 1000)
	} else {
		replayStore = live.NewInMemoryOrderLiveReplayStore()
	}
	chatbotSseHandler := service.NewChatbotSSEHandler(nil, replayStore)

	// Initialize controllers
	postController := controller.NewPostController(engagementService)
	orderFromPostController := controller.NewOrderFromPostController(engagementService)
	chatbotController := controller.NewChatBotController(engagementService, supportBot, chatbotSseHandler)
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
		Prefork:      false, // disabled: prefork multiplies pgx pools xN and re-executes main (extra listeners collide)
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
	})

	app.Use(pmiddleware.CorrelationMiddleware())
	app.Use(security.SecurityHeadersMiddleware())
	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))

	// Distributed Redis-backed rate limiting (Phase 1E)
	if redisClient != nil && os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		app.Use(platformratelimit.MiddlewareWithFailClosed(
			platformratelimit.NewAdaptiveLimiter(platformratelimit.NewRedisSlidingWindowLimiter(redisClient)),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}

	// OpenTelemetry Fiber tracing middleware (Phase 2E)
	app.Use(obstracing.FiberTracingMiddleware("engagement-service"))
	engagementSLO := platformmetrics.NewSLOTracker(platformmetrics.SLOConfig{Service: "engagement-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	app.Use(platformmetrics.MetricsMiddleware("engagement-service", 10000))
	app.Use(platformmetrics.SLOMiddleware(engagementSLO, "engagement-service"))

	// Bluemonday input sanitization (Phase 3B)
	app.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))

	app.Use(cors.New())

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("engagement-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		log.ErrorContext(ctx, "failed to setup observability", "error", err)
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
	app.Get("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Register all routes
	api := app.Group("/api/v1")

	// Apply auth middleware to all API routes
	api.Use(auth.AuthMiddleware())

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
	controller.NewSupportChatController(engagementService).RegisterRoutes(api)
	chatWebSocketController.RegisterRoutes(api)

	// Support tickets
	listSupportTickets := func(c *fiber.Ctx) error {
		tickets, err := engagementService.ListSupportTickets(c.Context())
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.JSON(fiber.Map{"tickets": tickets})
	}
	api.Get("/support/tickets", listSupportTickets)
	api.Get("/customers/support/tickets", listSupportTickets)
	createSupportTicket := func(c *fiber.Ctx) error {
		var req struct {
			UserID  int64  `json:"user_id"`
			Subject string `json:"subject" binding:"required"`
		}
		if err := c.BodyParser(&req); err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		if req.Subject == "" {
			return c.Status(400).JSON(fiber.Map{"error": "subject is required"})
		}
		ticket, err := engagementService.CreateSupportTicket(c.Context(), req.UserID, req.Subject)
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		return c.Status(201).JSON(ticket)
	}
	api.Post("/support/tickets", createSupportTicket)
	api.Post("/customers/support/tickets", createSupportTicket)

	// Notifications
	api.Post("/notifications/test", func(c *fiber.Ctx) error {
		var req struct {
			UserID   string `json:"user_id" validate:"required"`
			Channel  string `json:"channel" validate:"required"`
			Template string `json:"template" validate:"required"`
		}
		if err := c.BodyParser(&req); err != nil {
			return pmiddleware.RespondError(c, 400, err)
		}
		if req.Channel == "" {
			req.Channel = "email"
		}
		if req.UserID == "" || req.Template == "" {
			return c.Status(400).JSON(fiber.Map{"error": "user_id and template are required"})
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
			return pmiddleware.RespondError(c, 500, err)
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
		log.InfoContext(ctx, "starting engagement service", "port", os.Getenv("PORT"))
		if err := app.Listen(":" + os.Getenv("PORT")); err != nil {
			log.ErrorContext(ctx, "server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.InfoContext(ctx, "shutting down engagement service...")
	app.ShutdownWithTimeout(60 * time.Second)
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

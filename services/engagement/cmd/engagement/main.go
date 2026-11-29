package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"

	"com.bhukkad/engagement/internal/config"
	"com.bhukkad/engagement/internal/handler"
	"com.bhukkad/engagement/internal/middleware"
	"com.bhukkad/engagement/internal/repository"
	"com.bhukkad/engagement/internal/service"
	"com.bhukkad/platform-lib/outbox"
t"com.bhukkad/platform-lib/resilience"
"com.bhukkad/platform-lib/migrate"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.Load(os.Getenv("ENGAGEMENT_CONFIG_FILE"))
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
	postRepo := repository.NewPostRepository(db)
	likeRepo := repository.NewLikeRepository(db)
	commentRepo := repository.NewSQLCommentRepository(db)
	notificationRepo := repository.NewSQLNotificationRepository(db)
	campaignRepo := repository.NewSQLGrowthCampaignRepository(db)
	referralRepo := repository.NewSQLReferralRepository(db)
	surveyRepo := repository.NewSQLSurveyRepository(db)
	fraudRepo := repository.NewSQLFraudScoreRepository(db)
	chatRoomRepo := repository.NewChatRoomRepository()
	supportTicketRepo := repository.NewSupportTicketRepository()

	// Initialize services
	postService := service.NewSocialService(postRepo, likeRepo, commentRepo)
	notificationService := service.NewNotificationService(notificationRepo)
	growthService := service.NewGrowthService(campaignRepo)
	engOutbox := outbox.NewClient(outbox.NewSQLRepository(db))
	growthService.SetOutbox(engOutbox)
	go outbox.NewRelay(engOutbox, outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error {
		log.Printf("engagement outbox publish: type=%s aggregate=%s", e.EventType, e.AggregateID)
		return nil
	}), 5*time.Second, 100, 5).Run(context.Background())
	referralService := service.NewReferralService(referralRepo)
	surveyService := service.NewSurveyService(surveyRepo)
	fraudService := service.NewFraudService(fraudRepo)
	chatService := service.NewChatService(chatRoomRepo)
	supportService := service.NewSupportService(supportTicketRepo)

	// Advanced services
	loyaltyService := service.NewLoyaltyService(repository.NewSQLLoyaltyPointBalanceRepository(db), repository.NewSQLLoyaltyPointsLedgerRepository(db))
	chatSessionService := service.NewChatSessionService(repository.NewSQLChatSessionRepository(db), repository.NewSQLChatMessageRepository(db), repository.NewSQLAttachmentRepository(db))
	affiliateService := service.NewAffiliateReferralService(repository.NewSQLAffiliateCodeRepository(db), repository.NewSQLAffiliateReferralRepository(db), repository.NewSQLReferralRewardLedgerRepository(db), repository.NewSQLUserReferralCodeRepository(db))
	fraudDetectionService := service.NewFraudDetectionService(repository.NewSQLFraudCaseRepository(db), nil)
	supportChatService := service.NewSupportChatService(repository.NewSQLSupportChatRoomRepository(db), repository.NewSQLSupportChatMessageRepository(db), repository.NewSQLFraudAlertRepository(db), repository.NewSQLOrderReferenceRepository(db))
	orderLiveService := service.NewOrderLiveUpdateService(repository.NewSQLOrderLiveUpdateRepository(db))

	// Initialize handlers
	socialHandler := handler.NewSocialHandler(postService)
	notificationHandler := handler.NewNotificationHandler(notificationService)
	growthHandler := handler.NewGrowthHandler(growthService)
	referralHandler := handler.NewReferralHandler(referralService)
	surveyHandler := handler.NewSurveyHandler(surveyService)
	fraudHandler := handler.NewFraudHandler(fraudService)
	chatHandler := handler.NewChatHandler(chatService)
	supportHandler := handler.NewSupportHandler(supportService)
	loyaltyHandler := handler.NewLoyaltyHandler(loyaltyService)
	chatSessionHandler := handler.NewChatSessionHandler(chatSessionService)
	affiliateHandler := handler.NewAffiliateHandler(affiliateService)
	fraudDetectionHandler := handler.NewFraudDetectionHandler(fraudDetectionService)
	supportChatHandler := handler.NewSupportChatHandler(supportChatService)
	orderLiveHandler := handler.NewOrderLiveHandler(orderLiveService)
	supportBotHandler := handler.NewSupportBotHandler(service.NewSupportBotService(service.NewStaticKnowledgeSourceProvider("refunds take 5 days", "delivery 30 min")))
	healthHandler := handler.NewHealthHandler()

	// Setup router
	// JWT authorization middleware (disabled when no key configured).
	authzValidator, authzEnabled := middleware.NewJWTValidatorFromEnv()
	authzFilter := middleware.NewAuthorizationFilter(authzValidator, authzEnabled, "engagement-default", "http")
	router := handler.NewRouter(socialHandler, notificationHandler, growthHandler, referralHandler, surveyHandler, fraudHandler, chatHandler, supportHandler, healthHandler, loyaltyHandler, chatSessionHandler, affiliateHandler, fraudDetectionHandler, supportChatHandler, orderLiveHandler, supportBotHandler, authzFilter.Middleware())
	app := router.App()
t// Resilience middleware
	authzMiddleware := resilience.NewResilienceMiddleware()
	app.Use(authzMiddleware.Middleware())

	// Prometheus metrics endpoint
	app.Get("/metrics", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		return c.SendString("# HELP service_up Service is up\n# TYPE service_up gauge\nservice_up{service=\"engagement\"} 1\n")
	})

	// Start server
	port := cfg.Port

	go func() {
		log.Printf("Engagement service starting on port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down engagement service...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Engagement service stopped")
}

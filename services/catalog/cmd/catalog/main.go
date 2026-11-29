package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/config"
	"com.bhukkad/catalog/internal/handler"
	"com.bhukkad/catalog/internal/repository"
	"com.bhukkad/catalog/internal/service"
	"com.bhukkad/platform-lib/middleware"
	"com.bhukkad/platform-lib/outbox"
	"com.bhukkad/platform-lib/resilience"
	"com.bhukkad/platform-lib/migrate"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.Load(os.Getenv("CATALOG_CONFIG_FILE"))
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
	cuisineRepo := repository.NewCuisineRepository(db)
	menuCategoryRepo := repository.NewMenuCategoryRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	restaurantRepo := repository.NewRestaurantRepository(db)
	menuItemRepo := repository.NewMenuItemRepository(db)
	menuVersionRepo := repository.NewMenuVersionRepository(db)
	promotionCampaignRepo := repository.NewPromotionCampaignRepository(db)
	promoBannerRepo := repository.NewPromoBannerRepository(db)
	inventoryAlertRepo := repository.NewInventoryAlertRepository(db)
	dynamicPricingRuleRepo := repository.NewDynamicPricingRuleRepository(db)
	experimentExposureRepo := repository.NewExperimentExposureRepository(db)
	campaignUsageRepo := repository.NewCampaignUsageRepository(db)
	menuItemRatingRepo := repository.NewMenuItemRatingRepository(db)

	// Initialize services
	cuisineService := service.NewCuisineService(cuisineRepo)
	menuCategoryService := service.NewMenuCategoryService(menuCategoryRepo)
	reviewService := service.NewReviewService(reviewRepo)
	restaurantService := service.NewRestaurantService(restaurantRepo)
	catalogOutbox := outbox.NewClient(outbox.NewSQLRepository(db))
	restaurantService.SetOutbox(catalogOutbox)
	// Start outbox relay.
	catalogRelay := outbox.NewRelay(catalogOutbox, outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error {
		log.Printf("catalog outbox publish: type=%s aggregate=%s", e.EventType, e.AggregateID)
		return nil
	}), 5*time.Second, 100, 5)
	go catalogRelay.Run(context.Background())
	restaurantQueryService := service.NewRestaurantQueryService(restaurantRepo)
	busyService := service.NewRestaurantBusyService(service.NewInMemoryBusyStore())
	menuItemService := service.NewMenuItemService(menuItemRepo)
	menuVersionService := service.NewMenuVersionService(menuVersionRepo)
	promotionCampaignService := service.NewPromotionCampaignService(promotionCampaignRepo)
	promoBannerService := service.NewPromoBannerService(promoBannerRepo)
	inventoryAlertService := service.NewInventoryAlertService(inventoryAlertRepo)
	dynamicPricingService := service.NewDynamicPricingService(dynamicPricingRuleRepo)
	experimentExposureService := service.NewExperimentExposureService(experimentExposureRepo)
	campaignUsageService := service.NewCampaignUsageService(campaignUsageRepo)
	menuItemRatingService := service.NewMenuItemRatingService(menuItemRatingRepo)
	searchService := service.NewSearchService(restaurantRepo)
	personalizationService := service.NewPersonalizationService(restaurantRepo, menuItemRepo)

	// Initialize handlers
	cuisineHandler := handler.NewCuisineHandler(cuisineService)
	menuCategoryHandler := handler.NewMenuCategoryHandler(menuCategoryService)
	reviewHandler := handler.NewReviewHandler(reviewService)
	restaurantHandler := handler.NewRestaurantHandler(restaurantService, busyService, menuItemService)
	menuItemHandler := handler.NewMenuItemHandler(menuItemService)
	menuVersionHandler := handler.NewMenuVersionHandler(menuVersionService)
	promotionCampaignHandler := handler.NewPromotionCampaignHandler(promotionCampaignService)
	inventoryAlertHandler := handler.NewInventoryAlertHandler(inventoryAlertService)
	dynamicPricingHandler := handler.NewDynamicPricingHandler(dynamicPricingService)
	experimentExposureHandler := handler.NewExperimentExposureHandler(experimentExposureService)
	campaignUsageHandler := handler.NewCampaignUsageHandler(campaignUsageService)
	menuItemRatingHandler := handler.NewMenuItemRatingHandler(menuItemRatingService)
	healthHandler := handler.NewHealthHandler()
	searchHandler := handler.NewSearchHandler(searchService, personalizationService)
	promoBannerHandler := handler.NewPromoBannerHandler(promoBannerService)
	searchRecoHandler := handler.NewSearchRecoHandler(service.NewOptimizedSearchService(), service.NewRecommendationQueryService())
	menuOpsHandler := handler.NewMenuOpsHandler(menuItemService, restaurantQueryService)
	publicBrowseHandler := handler.NewPublicBrowseHandler(restaurantService, promoBannerService)
	adminRestaurantHandler := handler.NewAdminRestaurantHandler(restaurantService, reviewService)
	promoEvaluateHandler := handler.NewPromotionEvaluateHandler(promotionCampaignService)
	commissionHandler := handler.NewCommissionHandler(restaurantService)
	onboardingHandler := handler.NewOnboardingHandler(restaurantService)
	tenantHandler := handler.NewCatalogTenantHandler()
	internalRestaurantHandler := handler.NewInternalRestaurantHandler(restaurantService)

	// JWT authorization middleware
	authzValidator, authzEnabled := middleware.NewJWTValidatorFromEnv()
	authzFilter := middleware.NewAuthorizationFilter(authzValidator, authzEnabled, "catalog-default", "http")

// Setup router
	router := handler.NewRouter(
		healthHandler,
		cuisineHandler,
		menuCategoryHandler,
		reviewHandler,
		restaurantHandler,
		menuItemHandler,
		menuVersionHandler,
		promotionCampaignHandler,
		inventoryAlertHandler,
		dynamicPricingHandler,
		experimentExposureHandler,
		campaignUsageHandler,
		menuItemRatingHandler,
		searchHandler,
		promoBannerHandler,
		searchRecoHandler,
		menuOpsHandler,
		publicBrowseHandler,
		adminRestaurantHandler,
		promoEvaluateHandler,
		commissionHandler,
		onboardingHandler,
		tenantHandler,
		internalRestaurantHandler,
		authzFilter.Middleware(),
	)
	app := router.App()
// Resilience middleware
	authzMiddleware := resilience.NewResilienceMiddleware()
	app.Use(authzMiddleware.Middleware())

	// Prometheus metrics endpoint
	app.Get("/metrics", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		return c.SendString("# HELP service_up Service is up\n# TYPE service_up gauge\nservice_up{service=\"catalog\"} 1\n")
	})

	// Start server
	port := cfg.Port

	go func() {
		log.Printf("Catalog service starting on port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down catalog service...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Catalog service stopped")
}

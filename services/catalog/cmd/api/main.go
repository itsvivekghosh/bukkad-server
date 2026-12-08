package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/catalog/internal/handler"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

var db *database.Pool

func main() {
	ctx := context.Background()

	poolConfig := database.Config{
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            getEnvInt("DB_PORT", 5432),
		User:            getEnv("DB_USER", "bhukkad"),
		Password:        getEnv("DB_PASSWORD", "bhukkad"),
		Name:            getEnv("DB_NAME", "bhukkad"),
		SSLMode:         getEnv("DB_SSLMODE", "disable"),
		MaxConns:        20,
		MinConns:        5,
		MaxConnLifetime: 30 * time.Minute,
		MaxConnIdleTime: 5 * time.Minute,
	}
	var err error
	db, err = database.NewPool(ctx, poolConfig)
	if err != nil {
		slog.Error("db connect failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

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
	searchRepo := repository.NewSearchRepository(db)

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
	stockReservationRepo := repository.NewStockReservationRepository(db)

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Initialize Kafka producer (optional)
	kafkaProducer := kafka.NewProducer([]string{"localhost:9092"}, "catalog-events")

	// Initialize service with extended repositories
	deps := service.CatalogServiceDeps{
		MenuCategoryRepo:       menuCategoryRepo,
		PromotionRepo:          promotionRepo,
		ExperimentRepo:         experimentRepo,
		ReservationRepo:        reservationRepo,
		MenuVersionRepo:        menuVersionRepo,
		CustomizationChoiceRepo: customizationChoiceRepo,
		CustomizationOptionRepo: customizationOptionRepo,
		TenantRepo:             tenantRepo,
		StockReservationRepo:   stockReservationRepo,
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
		logger,
	)
	
	// Set extended repository for backward compatibility
	catalogService.SetExtendedRepository(extendedRepo)

	// Initialize auth service (stub for now)
	authSvc := &stubAuthService{}

	// Initialize tracer
	_, err = tracing.InitTracer(tracing.TracerConfig{
		ServiceName:    "catalog-service",
		ServiceVersion: "1.0.0",
		Environment:    "development",
	})
	if err != nil {
		slog.Error("failed to setup tracing", "error", err)
		os.Exit(1)
	}
	tracer := tracing.Tracer("catalog-service")

	// Initialize handler
	catalogHandler := handler.NewCatalogHandler(catalogService, authSvc, nil, tracer)

	app := fiber.New(fiber.Config{
		Prefork:     true,
		BodyLimit:   4 * 1024 * 1024,
		ReadTimeout: 30 * time.Second,
	})
	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	app.Use(cors.New())

	app.Get("/metrics", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4")
		return c.SendString("# Metrics endpoint\n")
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
	catalogHandler.RegisterRoutes(api)

	go func() {
		slog.Info("starting catalog", "port", "8101")
		if err := app.Listen(":8101"); err != nil {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down catalog")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	app.ShutdownWithContext(ctx)
}

// stubAuthService is a stub for auth service
type stubAuthService struct{}

func (s *stubAuthService) AuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error { return c.Next() }
}

func (s *stubAuthService) RequireAnyRoleMiddleware(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error { return c.Next() }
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

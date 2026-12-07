package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	gatewayHandler "github.com/bhukkad/gateway/internal/handler"
	"github.com/bhukkad/gateway/internal/repository"
	"github.com/bhukkad/gateway/internal/service"
	platformShutdown "github.com/bhukkad/platform/shutdown"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable"
	}

	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	// Initialize repository
	repo := repository.NewGatewayRepository(db)

	// Initialize service
	svc := service.NewGatewayService(repo)

	// Initialize handler
	h := gatewayHandler.NewGatewayHandler(svc)

	app := fiber.New(fiber.Config{
		Prefork:      true,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(cors.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Register routes via handler
	h.RegisterRoutes(app)

	// Initialize logger for graceful shutdown
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Initialize graceful shutdown
	gs := platformShutdown.NewGracefulShutdown(10*time.Second, logger)
	gs.AddShutdownFunc(func(ctx context.Context) error {
		slog.Info("Shutting down HTTP server...")
		return app.ShutdownWithContext(ctx)
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		slog.Info("Closing database connection...")
		db.Close()
		return nil
	})

	go func() {
		slog.Info("starting gateway server", "port", "8000")
		if err := app.Listen(":8000"); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	gs.WaitForSignal()
}
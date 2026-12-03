package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func main() {
	ctx := context.Background()

	dsn := "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable"
	var err error
	db, err = pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	app := fiber.New(fiber.Config{
		BodyLimit: 4 * 1024 * 1024,
	})

	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("NOT READY")
		}
		return c.SendString("OK")
	})

	api := app.Group("/api/v1")

	api.Get("/engagement", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "engagement", "status": "running"})
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8104"
	}

	slog.Info("starting server", "port", port)
	if err := app.Listen(":" + port); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}

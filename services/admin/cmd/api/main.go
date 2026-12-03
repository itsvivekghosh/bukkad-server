package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/kafka"
	"github.com/bhukkad/platform/observability/logging"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func main() {
	// Load configuration using platform config
	cfg, err := config.Load()
	if err != nil {
		zap.L().Fatal("Failed to load configuration", zap.Error(err))
	}

	// Override with admin-specific defaults
	if cfg.Server.Port == 8080 {
		cfg.Server.Port = 8084
	}

	// Initialize logging
	env := "development"
	if os.Getenv("ENV") == "production" {
		env = "production"
	}
	if err := logging.InitLogger(env); err != nil {
		zap.L().Fatal("Failed to initialize logger", zap.Error(err))
	}
	logger := logging.Logger

	// Initialize database
	dbPool, err := pgxpool.New(context.Background(), buildDSN(cfg.Database))
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer dbPool.Close()

	// Initialize Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host + ":" + strconv.Itoa(cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
		PoolSize: cfg.Redis.PoolSize,
	})
	defer redisClient.Close()

	// Initialize Kafka producer
	kafkaProducer := kafka.NewProducer(cfg.Kafka.Brokers, cfg.Kafka.Topic)
	defer kafkaProducer.Close()

	// Initialize tracer
	tracerProvider, err := tracing.InitTracer(tracing.TracerConfig{
		ServiceName:         "admin-service",
		ServiceVersion:      "1.0.0",
		Environment:         "development",
		OTLPEndpoint:        cfg.Tracing.OTLPEndpoint,
		SampleRate:          cfg.Tracing.SampleRate,
		EnableStdoutExporter: cfg.Tracing.EnableStdoutExporter,
	})
	if err != nil {
		logger.Fatal("Failed to initialize tracer", zap.Error(err))
	}
	defer tracerProvider.Shutdown(context.Background())

	// Initialize Fiber router
	router := fiber.New()
	router.Use(recover.New())

	// Health check
	router.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"service":   "admin",
			"timestamp": time.Now().UTC(),
		})
	})

	// Start server
	go func() {
		logger.Info("Starting HTTP server", zap.Int("port", cfg.Server.Port))
		if err := router.Listen(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tracerProvider.Shutdown(ctx)
	logger.Info("Server exited")
}

func buildDSN(cfg config.DatabaseConfig) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.SSLMode)
}
package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/tenant/internal/config"
	"github.com/bhukkad/tenant/internal/infrastructure/database"
	"github.com/bhukkad/tenant/internal/infrastructure/cache"
	"github.com/bhukkad/tenant/internal/infrastructure/messaging"
	"go.uber.org/zap"
	grpcgo "google.golang.org/grpc"
)

func main() {
	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Initialize Redis
	redisClient, err := cache.NewRedisClient(cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Initialize Kafka
	kafkaProducer, err := messaging.NewKafkaProducer(cfg.Kafka)
	if err != nil {
		logger.Fatal("Failed to create Kafka producer", zap.Error(err))
	}
	defer kafkaProducer.Close()

	// Initialize gRPC server
	grpcServer := grpcgo.NewServer()

	// Start gRPC server
	go func() {
		listener, err := net.Listen("tcp", ":9091")
		if err != nil {
			logger.Fatal("Failed to listen", zap.Error(err))
		}
		if err := grpcServer.Serve(listener); err != nil {
			logger.Fatal("Failed to start gRPC server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown
	_, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Close database connection
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("Failed to get sql.DB", zap.Error(err))
	} else {
		if err := sqlDB.Close(); err != nil {
			logger.Error("Failed to close database", zap.Error(err))
		}
	}

	logger.Info("Server exited")
}
package platform

import (
	"context"
	"time"

	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/errors"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/observability/logging"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/bhukkad/platform-go/v2/redis"
)

// Platform holds all platform components
type Platform struct {
	Database  *database.Pool
	Redis     *redis.Client
	Kafka     *kafka.Producer
	Auth      *auth.AuthService
	Metrics   *metrics.Metrics
	Tracer    *tracing.Tracer
	Logger    *logging.Logger
}

// NewPlatform creates a new platform instance
func NewPlatform() (*Platform, error) {
	// Initialize database
	ctx := context.Background()
	db, err := database.NewPoolFromConfig(context.Background(), database.Config{
		Host:            "localhost",
		Port:            5432,
		User:            "postgres",
		Password:        "postgres",
		Name:            "bhukkad",
		SSLMode:         "disable",
		MaxConns:        25,
		MinConns:        5,
	})
	if err != nil {
		return nil, err
	}

	// Initialize Redis
	redisClient, err := redis.New(ctx, redis.RedisConfig{
		Host:     "localhost",
		Port:       6379,
		Password:   "",
		DB:         0,
		PoolSize:   10,
	})
	if err != nil {
		return nil, err
	}

	// Initialize Kafka producer
	kafkaProducer, err := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "platform-events",
	})
	if err != nil {
		return nil, err
	}

	// Initialize metrics
	metricsInstance := metrics.New(metrics.Config{
		Enabled:   true,
		Path:      "/metrics",
		Port:      "9090",
		Namespace: "platform",
		Subsystem: "core",
	})

	// Initialize tracer
	tracer, err := tracing.New(tracing.Config{
		ServiceName:       "platform",
		Environment:       "development",
		ExporterType:      "stdout",
		Endpoint:          "",
		Insecure:          false,
		SampleRate:        0.1,
		BatchTimeout:      5 * time.Second,
		MaxExportBatchSize: 512,
	})
	if err != nil {
		return nil, err
	}

	// Initialize logger
	logger := logging.New(logging.Config{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		FilePath:   "",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
		Compress:   true,
	})

	return &Platform{
		Database: db,
		Redis:    redisClient,
		Kafka:    kafkaProducer,
		Metrics:  metricsInstance,
		Tracer:   tracer,
		Logger:   logger,
	}, nil
}

// Close closes all platform components
func (p *Platform) Close() error {
	var errs []error

	if p.Kafka != nil {
		if err := p.Kafka.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if p.Redis != nil {
		if err := p.Redis.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if p.Database != nil {
		p.Database.Close()
	}

	if p.Tracer != nil {
		if err := p.Tracer.Shutdown(context.Background()); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		multiErr := errors.NewMultiError()
		for _, err := range errs {
			multiErr.Add(err)
		}
		return multiErr.ErrorOrNil()
	}

	return nil
}

// HealthCheck performs health checks on all components
func (p *Platform) HealthCheck(ctx context.Context) error {
	if err := p.Database.HealthCheck(ctx); err != nil {
		return err
	}

	if err := p.Redis.HealthCheck(ctx); err != nil {
		return err
	}

	return nil
}
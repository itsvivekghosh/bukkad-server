package integration

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/bhukkad/commerce-go/internal/domain/order"
	"github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/internal/service/order"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/bhukkad/platform-go/v2/kafka"
	"github.com/bhukkad/platform-go/v2/redis"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestSuite manages test containers for integration tests
type TestSuite struct {
	PostgresContainer *postgres.PostgresContainer
	RedisContainer    *redis.RedisContainer
	KafkaContainer    *kafka.KafkaContainer

	DB     *sql.DB
	Pool   *pgxpool.Pool
	Redis  *redis.Client
	Kafka  *kafka.Producer

	OrderRepo    *order_repo.Repository
	OrderService *order_service.Service
}

func NewTestSuite(t *testing.T) *TestSuite {
	ctx := context.Background()

	// Start PostgreSQL container
	postgresContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("bhukkad_test"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)

	// Start Redis container
	redisContainer, err := redis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)

	// Start Kafka container
	kafkaContainer, err := kafka.Run(ctx,
		"confluentinc/cp-kafka:7.5.0",
		kafka.WithClusterName("test-cluster"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Kafka Server started").
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)

	// Get connection strings
	pgConnStr, err := postgresContainer.ConnectionString(ctx)
	require.NoError(t, err)

	redisAddr, err := redisContainer.ConnectionString(ctx)
	require.NoError(t, err)

	kafkaBrokers, err := kafkaContainer.Brokers(ctx)
	require.NoError(t, err)

	// Connect to PostgreSQL
	db, err := sql.Open("pgx", pgConnStr)
	require.NoError(t, err)

	// Create pgxpool
	poolConfig, err := pgxpool.ParseConfig(pgConnStr)
	require.NoError(t, err)
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	require.NoError(t, err)

	// Create database pool wrapper
	dbPool := &database.Pool{Pool: pool}

	// Connect to Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	require.NoError(t, redisClient.Ping(ctx).Err())

	// Create Kafka producer
	kafkaProducer, err := kafka.NewProducer(kafka.ProducerConfig{
		Brokers: kafkaBrokers,
		Topic:   "test-topic",
	})
	require.NoError(t, err)

	// Initialize repositories
	userRepo := order_repo.NewUserRepository(dbPool)
	sessionRepo := order_repo.NewSessionRepository(dbPool)
	clientRepo := order_repo.NewOAuth2ClientRepository(dbPool)
	emailVerRepo := order_repo.NewEmailVerificationRepository(dbPool)
	phoneVerRepo := order_repo.NewPhoneVerificationRepository(dbPool)
	passwordResRepo := order_repo.NewPasswordResetRepository(dbPool)
	deviceRepo := order_repo.NewDeviceRepository(dbPool)
	consentRepo := order_repo.NewConsentRepository(dbPool)
	authCodeRepo := order_repo.NewOAuth2AuthorizationCodeRepository(dbPool)
	accessTokenRepo := order_repo.NewOAuth2AccessTokenRepository(dbPool)

	// Initialize services
	identityService := order_service.NewIdentityService(
		userRepo, sessionRepo, clientRepo,
		authCodeRepo, accessTokenRepo,
		emailVerRepo, phoneVerRepo, passwordResRepo,
		deviceRepo, consentRepo,
		kafkaProducer, redisClient, nil,
	)

	// Initialize order repository and service
	orderRepo := order_repo.New(dbPool)
	orderService := order_service.NewService(orderRepo, nil, nil)

	return &TestSuite{
		PostgresContainer: postgresContainer,
		RedisContainer:    redisContainer,
		KafkaContainer:    kafkaContainer,
		DB:                db,
		Pool:              pool,
		Redis:             redisClient,
		Kafka:             kafkaProducer,
		OrderRepo:         orderRepo,
		OrderService:      orderService,
	}
}

func (s *TestSuite) Cleanup(t *testing.T) {
	ctx := context.Background()

	if s.Kafka != nil {
		s.Kafka.Close()
	}
	if s.Redis != nil {
		s.Redis.Close()
	}
	if s.Pool != nil {
		s.Pool.Close()
	}
	if s.DB != nil {
		s.DB.Close()
	}
	if s.KafkaContainer != nil {
		s.KafkaContainer.Terminate(ctx)
	}
	if s.RedisContainer != nil {
		s.RedisContainer.Terminate(ctx)
	}
	if s.PostgresContainer != nil {
		s.PostgresContainer.Terminate(ctx)
	}
}

func (s *TestSuite) GetPostgresDB() *database.Pool {
	return &database.Pool{Pool: s.Pool}
}

func (s *TestSuite) GetRedisClient() *redis.Client {
	return s.Redis
}

func (s *TestSuite) GetKafkaProducer() *kafka.Producer {
	return s.Kafka
}
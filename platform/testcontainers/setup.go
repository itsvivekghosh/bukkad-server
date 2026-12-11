package testcontainers

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcKafka "github.com/testcontainers/testcontainers-go/modules/kafka"
	tcPostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcRedis "github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestContainers holds all test containers for integration tests
type TestContainers struct {
	Postgres *tcPostgres.PostgresContainer
	Redis    *tcRedis.RedisContainer
	Kafka    *tcKafka.KafkaContainer

	PostgresPool *pgxpool.Pool
	RedisClient  *redis.Client
	KafkaReader  *kafka.Reader
	KafkaWriter  *kafka.Writer
	// MigrationDirs optionally lists directories containing *.sql files to
	// execute in lexical order from SetupSchema.
	MigrationDirs []string
}

// NewTestContainers creates and starts all test containers
func NewTestContainers(ctx context.Context, t *testing.T) *TestContainers {
	t.Helper()

	tc := &TestContainers{}

	// Start PostgreSQL container
	pgContainer, err := tcPostgres.Run(ctx,
		"postgres:16-alpine",
		tcPostgres.WithDatabase("bhukkad_test"),
		tcPostgres.WithUsername("test"),
		tcPostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	tc.Postgres = pgContainer

	// Start Redis container
	redisContainer, err := tcRedis.Run(ctx,
		"redis:7-alpine",
		testcontainers.WithEnv(map[string]string{"REDIS_PASSWORD": "test"}),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second),
		),
	)
	require.NoError(t, err)
	tc.Redis = redisContainer

	// Start Kafka container
	kafkaContainer, err := tcKafka.Run(ctx,
		"confluentinc/cp-kafka:7.5.0",
		testcontainers.WithEnv(map[string]string{
			"KAFKA_BROKER_ID":           "1",
			"KAFKA_ZOOKEEPER_CONNECT":   "zookeeper:2181",
			"KAFKA_ADVERTISED_LISTENERS": "PLAINTEXT://localhost:9092",
			"KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR": "1",
		}),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Kafka Server started").
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)
	tc.Kafka = kafkaContainer

	// Connect to PostgreSQL
	pgConnStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	pgPool, err := pgxpool.New(ctx, pgConnStr)
	require.NoError(t, err)
	require.NoError(t, pgPool.Ping(ctx))
	tc.PostgresPool = pgPool

	// Connect to Redis
	redisAddr, err := redisContainer.ConnectionString(ctx)
	require.NoError(t, err)
	redisClient := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "test",
		DB:       0,
	})
	require.NoError(t, redisClient.Ping(ctx).Err())
	tc.RedisClient = redisClient

	// Connect to Kafka
	brokers, err := kafkaContainer.Brokers(ctx)
	require.NoError(t, err)

	tc.KafkaReader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    "test-topic",
		GroupID:  "test-group",
		MinBytes: 1,
		MaxBytes: 10e6,
	})

	tc.KafkaWriter = &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    "test-topic",
		Balancer: &kafka.LeastBytes{},
	}

	return tc
}

// Cleanup stops all containers and closes connections
func (tc *TestContainers) Cleanup(ctx context.Context) {
	if tc.KafkaWriter != nil {
		tc.KafkaWriter.Close()
	}
	if tc.KafkaReader != nil {
		tc.KafkaReader.Close()
	}
	if tc.RedisClient != nil {
		tc.RedisClient.Close()
	}
	if tc.PostgresPool != nil {
		tc.PostgresPool.Close()
	}
	if tc.Kafka != nil {
		tc.Kafka.Terminate(ctx)
	}
	if tc.Redis != nil {
		tc.Redis.Terminate(ctx)
	}
	if tc.Postgres != nil {
		tc.Postgres.Terminate(ctx)
	}
}

// TruncateTables truncates all tables in the test database
func (tc *TestContainers) TruncateTables(ctx context.Context) {
	tables := []string{
		"users", "sessions", "tenants", "restaurants", "menu_items",
		"orders", "order_items", "payments", "wallets", "notifications",
		"posts", "comments", "likes", "referrals", "audit_logs",
	}
	for _, table := range tables {
		tc.PostgresPool.Exec(ctx, "TRUNCATE TABLE "+table+" CASCADE")
	}
}

// SetupSchema runs SQL migration files from MigrationDirs in lexical order.
func (tc *TestContainers) SetupSchema(ctx context.Context) error {
	if tc.PostgresPool == nil {
		return nil
	}
	var files []string
	for _, dir := range tc.MigrationDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".sql") {
				continue
			}
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(files)
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := tc.PostgresPool.Exec(ctx, string(content)); err != nil {
			return err
		}
	}
	return nil
}
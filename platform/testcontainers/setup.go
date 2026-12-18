package testcontainers

import (
	"context"
	"fmt"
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

// TestContainers holds whichever test containers were started. Use the
// granular constructors (NewPostgresOnly, ...) to avoid paying for
// Kafka when a test only needs PostgreSQL/Redis.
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

func disableRyuk() {
	// Ryuk (reaper) costs an extra image pull; every container here is
	// terminated explicitly in Cleanup. CI can re-enable by setting
	// TESTCONTAINERS_RYUK_DISABLED=false.
	if _, ok := os.LookupEnv("TESTCONTAINERS_RYUK_DISABLED"); !ok {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}
}

func (tc *TestContainers) startPostgres(ctx context.Context, t *testing.T) {
	t.Helper()
	pgContainer, err := tcPostgres.Run(ctx,
		"postgres:15-alpine",
		tcPostgres.WithDatabase("bhukkad_test"),
		tcPostgres.WithUsername("test"),
		tcPostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(envDuration("TESTCONTAINERS_STARTUP_TIMEOUT", 30*time.Second)),
		),
	)
	require.NoError(t, err)
	tc.Postgres = pgContainer

	pgConnStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	pgPool, err := pgxpool.New(ctx, pgConnStr)
	require.NoError(t, err)
	require.NoError(t, pgPool.Ping(ctx))
	tc.PostgresPool = pgPool
}

func (tc *TestContainers) startRedis(ctx context.Context, t *testing.T) {
	t.Helper()
	redisContainer, err := tcRedis.Run(ctx, "redis:7-alpine")
	require.NoError(t, err)
	tc.Redis = redisContainer

	// ConnectionString already carries host:port (mapped). No password:
	// the module starts redis without requirepass unless configured.
	addr, err := redisContainer.Host(ctx)
	require.NoError(t, err)
	port, err := redisContainer.MappedPort(ctx, "6379")
	require.NoError(t, err)

	redisClient := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", addr, port.Port()),
		DB:   0,
	})
	require.NoError(t, redisClient.Ping(ctx).Err())
	tc.RedisClient = redisClient
}

func (tc *TestContainers) startKafka(ctx context.Context, t *testing.T) {
	t.Helper()
	// NOTE: the testcontainers kafka module configures KRaft itself for
	// confluentinc/cp-kafka (listeners, controller quorum, storage
	// format). Do NOT set KAFKA_LISTENERS/KAFKA_ZOOKEEPER_CONNECT here:
	// overriding them breaks the module's advertised-listener wiring.
	kafkaContainer, err := tcKafka.Run(ctx,
		"confluentinc/cp-kafka:7.5.0",
		tcKafka.WithClusterID("bhukkad-test-cluster"),
	)
	require.NoError(t, err)
	tc.Kafka = kafkaContainer

	brokers, err := kafkaContainer.Brokers(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, brokers)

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
	tc.createTestTopic(ctx, t, brokers[0])
}

// createTestTopic explicitly creates the default test topic. The
// testcontainers Kafka module runs KRaft with topic auto-creation
// disabled, so writing to a non-existent topic fails with
// UNKNOWN_TOPIC_OR_PARTITION unless it is created first.
func (tc *TestContainers) createTestTopic(ctx context.Context, t *testing.T, broker string) {
	t.Helper()
	deadline := time.Now().Add(envDuration("TESTCONTAINERS_STARTUP_TIMEOUT", 30*time.Second))
	var lastErr error
	for time.Now().Before(deadline) {
		conn, err := kafka.DialContext(ctx, "tcp", broker)
		if err != nil {
			lastErr = err
			time.Sleep(time.Second)
			continue
		}
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		err = conn.CreateTopics(kafka.TopicConfig{
			Topic:             "test-topic",
			NumPartitions:     1,
			ReplicationFactor: 1,
		})
		_ = conn.Close()
		if err == nil {
			return
		}
		// TopicExists is acceptable — another test/helper already made it.
		if strings.Contains(err.Error(), "already exists") {
			return
		}
		lastErr = err
		time.Sleep(time.Second)
	}
	t.Logf("warning: could not create test-topic (%v); tests using KafkaWriter may fail", lastErr)
}

// NewTestContainers creates and starts all three containers (PostgreSQL,
// Redis, Kafka). Prefer the granular constructors in tests that do not
// need every dependency — Kafka alone takes most of the startup time.
func NewTestContainers(ctx context.Context, t *testing.T) *TestContainers {
	t.Helper()
	RequireDocker(t)
	disableRyuk()

	tc := &TestContainers{}
	tc.startPostgres(ctx, t)
	tc.startRedis(ctx, t)
	tc.startKafka(ctx, t)
	return tc
}

// NewPostgresOnly starts only PostgreSQL.
func NewPostgresOnly(ctx context.Context, t *testing.T) *TestContainers {
	t.Helper()
	RequireDocker(t)
	disableRyuk()
	tc := &TestContainers{}
	tc.startPostgres(ctx, t)
	return tc
}

// NewRedisOnly starts only Redis.
func NewRedisOnly(ctx context.Context, t *testing.T) *TestContainers {
	t.Helper()
	RequireDocker(t)
	disableRyuk()
	tc := &TestContainers{}
	tc.startRedis(ctx, t)
	return tc
}

// NewKafkaOnly starts only Kafka (KRaft mode, no Zookeeper).
func NewKafkaOnly(ctx context.Context, t *testing.T) *TestContainers {
	t.Helper()
	RequireDocker(t)
	disableRyuk()
	tc := &TestContainers{}
	tc.startKafka(ctx, t)
	return tc
}

// Cleanup stops all started containers and closes connections.
func (tc *TestContainers) Cleanup(ctx context.Context) {
	if tc == nil {
		return
	}
	if tc.KafkaWriter != nil {
		_ = tc.KafkaWriter.Close()
	}
	if tc.KafkaReader != nil {
		_ = tc.KafkaReader.Close()
	}
	if tc.RedisClient != nil {
		_ = tc.RedisClient.Close()
	}
	if tc.PostgresPool != nil {
		tc.PostgresPool.Close()
	}
	// Terminate in reverse startup order; errors are non-fatal here
	// (best-effort teardown) but containers must not leak on success paths.
	if tc.Kafka != nil {
		_ = tc.Kafka.Terminate(ctx)
	}
	if tc.Redis != nil {
		_ = tc.Redis.Terminate(ctx)
	}
	if tc.Postgres != nil {
		_ = tc.Postgres.Terminate(ctx)
	}
}

// TruncateTables truncates every user table in the test database
// (discovered dynamically — no hardcoded, possibly-missing table list).
func (tc *TestContainers) TruncateTables(ctx context.Context) {
	if tc.PostgresPool == nil {
		return
	}
	rows, err := tc.PostgresPool.Query(ctx, `
		SELECT tablename FROM pg_tables
		WHERE schemaname = 'public' AND tablename NOT LIKE 'pg_%'`)
	if err != nil {
		return
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err == nil {
			tables = append(tables, table)
		}
	}
	_ = rows.Err()
	// Close rows before running TRUNCATE on the same pool connection set.
	rows.Close()

	for _, table := range tables {
		// Table names come from pg_tables (trusted metadata), but quote
		// defensively with double quotes.
		quoted := `"` + strings.ReplaceAll(table, `"`, `""`) + `"`
		_, _ = tc.PostgresPool.Exec(ctx, "TRUNCATE TABLE "+quoted+" RESTART IDENTITY CASCADE")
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
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

package testutil

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	redislib "github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	tckafka "github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestSuite holds all test containers and clients
type TestSuite struct {
	PostgresContainer *tcpostgres.PostgresContainer
	RedisContainer    *tcredis.RedisContainer
	KafkaContainer    *tckafka.KafkaContainer

	DB     *sql.DB
	Pool   *PoolWrapper
	Redis  *redislib.Client
	Kafka  *kafka.Reader // Using kafka-go Reader as client

	PostgresDSN string
	RedisAddr   string
	KafkaBrokers string
}

// Transaction represents a database transaction
type Transaction interface {
	Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

// DatabasePool is a minimal interface for database pool
type DatabasePool interface {
	Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error)
	Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row
	Begin(ctx context.Context) (Transaction, error)
	Ping(ctx context.Context) error
	Close()
	Stat() *pgxpool.Stat
	HealthCheck(ctx context.Context) error
}

// PoolWrapper wraps a pgxpool.Pool to implement DatabasePool
type PoolWrapper struct {
	*pgxpool.Pool
}

func (p *PoolWrapper) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	return p.Pool.Exec(ctx, query, args...)
}

func (p *PoolWrapper) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
	return p.Pool.Query(ctx, query, args...)
}

func (p *PoolWrapper) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	return p.Pool.QueryRow(ctx, query, args...)
}

func (p *PoolWrapper) Begin(ctx context.Context) (Transaction, error) {
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	return &pgxTransaction{tx: tx}, nil
}

func (p *PoolWrapper) Ping(ctx context.Context) error {
	return p.Pool.Ping(ctx)
}

func (p *PoolWrapper) Close() {
	p.Pool.Close()
}

func (p *PoolWrapper) Stat() *pgxpool.Stat {
	return p.Pool.Stat()
}

func (p *PoolWrapper) Stats() *pgxpool.Stat {
	return p.Pool.Stat()
}

func (p *PoolWrapper) HealthCheck(ctx context.Context) error {
	return p.Pool.Ping(ctx)
}

type pgxTransaction struct {
	tx pgx.Tx
}

func (t *pgxTransaction) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	return t.tx.Exec(ctx, query, args...)
}

func (t *pgxTransaction) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
	return t.tx.Query(ctx, query, args...)
}

func (t *pgxTransaction) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	return t.tx.QueryRow(ctx, query, args...)
}

func (t *pgxTransaction) Commit(ctx context.Context) error {
	return t.tx.Commit(ctx)
}

func (t *pgxTransaction) Rollback(ctx context.Context) error {
	return t.tx.Rollback(ctx)
}

// NewTestSuite creates a new test suite with all containers.
// If Docker is unavailable, the test is skipped.
func NewTestSuite(t *testing.T) *TestSuite {
	t.Helper()

	// Skip if Docker is unavailable
	if !isDockerAvailable() {
		t.Skip("Docker is not available; skipping integration test")
	}

	// Start PostgreSQL container
	postgresContainer, err := tcpostgres.Run(context.Background(),
		"postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Skipf("Docker is not available; skipping integration test: %v", err)
	}

	// Start Redis container
	redisContainer, err := tcredis.Run(context.Background(),
		"redis:7-alpine",
		testcontainers.WithWaitStrategy(
			wait.ForLog("Ready to accept connections").
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("Failed to start redis container: %v", err)
	}

	// Start Kafka container
	kafkaContainer, err := tckafka.Run(context.Background(),
		"confluentinc/cp-kafka:7.5.0",
		tckafka.WithClusterID("test-cluster"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Kafka Server started").
				WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("Failed to start kafka container: %v", err)
	}

	// Get connection strings
	pgConnStr, err := postgresContainer.ConnectionString(context.Background())
	if err != nil {
		t.Fatalf("Failed to get postgres connection string: %v", err)
	}

	redisAddr, err := redisContainer.ConnectionString(context.Background())
	if err != nil {
		t.Fatalf("Failed to get redis connection string: %v", err)
	}

	kafkaBrokers, err := kafkaContainer.Brokers(context.Background())
	if err != nil {
		t.Fatalf("Failed to get kafka brokers: %v", err)
	}

	// Parse Redis address from connection string (format: redis://host:port)
	redisAddr = strings.TrimPrefix(redisAddr, "redis://")
	redisAddr = strings.TrimPrefix(redisAddr, "redis://")

	// Connect to PostgreSQL
	db, err := sql.Open("pgx", pgConnStr)
	if err != nil {
		t.Fatalf("Failed to open postgres connection: %v", err)
	}

	// Create pgxpool
	poolConfig, err := pgxpool.ParseConfig(pgConnStr)
	if err != nil {
		t.Fatalf("Failed to parse pgx config: %v", err)
	}
	poolConfig.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		t.Fatalf("Failed to create pgx pool: %v", err)
	}

	// Connect to Redis
	redisClient := redislib.NewClient(&redislib.Options{
		Addr: redisAddr,
	})
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		t.Fatalf("Failed to ping redis: %v", err)
	}

	// Create Kafka client (simplified - using segmentio/kafka-go)
	// For now, we'll just return the brokers string
	// In real implementation, you'd create a proper kafka client

	suite := &TestSuite{
		PostgresContainer: postgresContainer,
		RedisContainer:    redisContainer,
		KafkaContainer:    kafkaContainer,
		DB:                db,
		Pool:              &PoolWrapper{Pool: pool},
		Redis:             redislib.NewClient(&redislib.Options{
			Addr: redisAddr,
		}),
		PostgresDSN: pgConnStr,
		RedisAddr: redisAddr,
		KafkaBrokers: kafkaBrokers[0],
	}

	// Run migrations if needed
	if err := runMigrations(&PoolWrapper{Pool: pool}); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return suite
}

// Cleanup terminates all containers
func (s *TestSuite) Cleanup(t *testing.T) {
	ctx := context.Background()
	if s.KafkaContainer != nil {
		s.KafkaContainer.Terminate(context.Background())
	}
	if s.RedisContainer != nil {
		s.RedisContainer.Terminate(ctx)
	}
	if s.PostgresContainer != nil {
		s.PostgresContainer.Terminate(ctx)
	}
	if s.Pool != nil {
		s.Pool.Close()
	}
	if s.DB != nil {
		s.DB.Close()
	}
	if s.Redis != nil {
		s.Redis.Close()
	}
}

// GetDatabasePool returns a database pool for use with repositories
func (s *TestSuite) GetDatabasePool() *PoolWrapper {
	return s.Pool
}

func (s *TestSuite) GetRedisClient() *redislib.Client {
	return s.Redis
}

func (s *TestSuite) GetKafkaBrokers() string {
	return s.KafkaBrokers
}

// runMigrations runs database migrations
func runMigrations(pool *PoolWrapper) error {
	ctx := context.Background()
	
	// Create outbox_events table
	_, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS outbox_events (
			id UUID PRIMARY KEY,
			aggregate_id VARCHAR(255) NOT NULL,
			aggregate_type VARCHAR(100) NOT NULL,
			event_type VARCHAR(100) NOT NULL,
			payload JSONB NOT NULL,
			metadata JSONB,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			processed_at TIMESTAMPTZ,
			retry_count INT NOT NULL DEFAULT 0,
			last_error TEXT
		);
		CREATE INDEX IF NOT EXISTS idx_outbox_unprocessed ON outbox_events (created_at) WHERE processed_at IS NULL;
		CREATE INDEX IF NOT EXISTS idx_outbox_aggregate ON outbox_events (aggregate_id, aggregate_type);
	`)
	if err != nil {
		return fmt.Errorf("failed to create outbox_events table: %w", err)
	}

	// Create saga_instances table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS saga_instances (
			id UUID PRIMARY KEY,
			saga_name VARCHAR(255) NOT NULL,
			state VARCHAR(50) NOT NULL,
			current_step INT NOT NULL DEFAULT 0,
			payload JSONB NOT NULL,
			step_outputs JSONB NOT NULL DEFAULT '[]',
			error TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			completed_at TIMESTAMPTZ
		);
		CREATE INDEX IF NOT EXISTS idx_saga_state ON saga_instances (state);
		CREATE INDEX IF NOT EXISTS idx_saga_created ON saga_instances (created_at);
	`)
	if err != nil {
		return fmt.Errorf("failed to create saga_instances table: %w", err)
	}

	// Create users table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			phone VARCHAR(50) UNIQUE,
			password_hash TEXT NOT NULL,
			first_name VARCHAR(100),
			last_name VARCHAR(100),
			roles TEXT[] NOT NULL DEFAULT '{}',
			scopes TEXT[] NOT NULL DEFAULT '{}',
			tenant_id UUID NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT true,
			email_verified BOOLEAN NOT NULL DEFAULT false,
			phone_verified BOOLEAN NOT NULL DEFAULT false,
			mfa_enabled BOOLEAN NOT NULL DEFAULT false,
			mfa_secret TEXT,
			last_login_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			deleted_at TIMESTAMPTZ
		);
		CREATE INDEX IF NOT EXISTS idx_users_email ON users (email) WHERE deleted_at IS NULL;
		CREATE INDEX IF NOT EXISTS idx_users_phone ON users (phone) WHERE deleted_at IS NULL;
		CREATE INDEX IF NOT EXISTS idx_users_tenant ON users (tenant_id) WHERE deleted_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Create sessions table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS sessions (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			refresh_token TEXT NOT NULL UNIQUE,
			user_agent TEXT,
			ip INET,
			device_id VARCHAR(255),
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			revoked_at TIMESTAMPTZ
		);
		CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions (user_id) WHERE revoked_at IS NULL;
		CREATE INDEX IF NOT EXISTS idx_sessions_refresh ON sessions (refresh_token) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create sessions table: %w", err)
	}

	// Create oauth2_clients table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_clients (
			id UUID PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			secret TEXT NOT NULL,
			redirect_uris TEXT[] NOT NULL,
			scopes TEXT[] NOT NULL,
			grant_types TEXT[] NOT NULL,
			is_active BOOLEAN NOT NULL DEFAULT true,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_clients table: %w", err)
	}

	// Create verification tokens tables
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS email_verification_tokens (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			email VARCHAR(255) NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_email_ver_token ON email_verification_tokens (token);

		CREATE TABLE IF NOT EXISTS phone_verification_tokens (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL,
			phone VARCHAR(50) NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_phone_ver_token ON phone_verification_tokens (token);

		CREATE TABLE IF NOT EXISTS password_reset_tokens (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_pwd_reset_token ON password_reset_tokens (token);
	`)
	if err != nil {
		return fmt.Errorf("failed to create verification tables: %w", err)
	}

	// Create devices table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_devices_user ON devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	// Create oauth2_authorization_codes table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_authorization_codes (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			code TEXT NOT NULL UNIQUE,
			redirect_uri TEXT NOT NULL,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_code ON oauth2_authorization_codes (code) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_auth_client ON oauth2_authorization_codes (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_authorization_codes table: %w", err)
	}

	// Create oauth2_access_tokens table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS oauth2_access_tokens (
			id UUID PRIMARY KEY,
			client_id UUID NOT NULL REFERENCES oauth2_clients(id),
			user_id UUID NOT NULL REFERENCES users(id),
			token TEXT NOT NULL UNIQUE,
			scopes TEXT[] NOT NULL,
			expires_at TIMESTAMPTZ NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_token ON oauth2_access_tokens (token) ;
		CREATE INDEX IF NOT EXISTS idx_oauth2_access_client ON oauth2_access_tokens (client_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create oauth2_access_tokens table: %w", err)
	}

	// Create devices table for identity service
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS identity_devices (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			device_id VARCHAR(255) NOT NULL,
			name VARCHAR(255),
			platform VARCHAR(50),
			push_token TEXT,
			last_active_at TIMESTAMPTZ,
			is_trusted BOOLEAN NOT NULL DEFAULT false,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_identity_devices_user ON identity_devices (user_id);
	`)
	if err != nil {
		return fmt.Errorf("failed to create identity_devices table: %w", err)
	}

	// Create consents table
	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS consents (
			id UUID PRIMARY KEY,
			user_id UUID NOT NULL REFERENCES users(id),
			type VARCHAR(100) NOT NULL,
			granted BOOLEAN NOT NULL,
			version VARCHAR(50) NOT NULL,
			ip_address INET,
			user_agent TEXT,
			granted_at TIMESTAMPTZ,
			revoked_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_consents_user ON consents (user_id) WHERE revoked_at IS NULL;
	`)
	if err != nil {
		return fmt.Errorf("failed to create consents table: %w", err)
	}

	return nil
}

// MockRedis for testing without Redis container
type MockRedis struct {
	data map[string]string
	mu   sync.RWMutex
}

func NewMockRedis() *MockRedis {
	return &MockRedis{
		data: make(map[string]string),
	}
}

func (m *MockRedis) Get(ctx context.Context, key string) *redislib.StringCmd {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.data[key]
	cmd := redislib.NewStringCmd(ctx, "get", key)
	if ok {
		cmd.SetVal(val)
	} else {
		cmd.SetErr(redislib.Nil)
	}
	return cmd
}

func (m *MockRedis) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redislib.StatusCmd {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = fmt.Sprintf("%v", value)
	cmd := redislib.NewStatusCmd(ctx, "set", key, value)
	cmd.SetVal("OK")
	return cmd
}

func (m *MockRedis) Del(ctx context.Context, keys ...string) *redislib.IntCmd {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, key := range keys {
		if _, ok := m.data[key]; ok {
			delete(m.data, key)
			count++
		}
	}
	args := make([]interface{}, 1+len(keys))
	args[0] = "del"
	for i, key := range keys {
		args[i+1] = key
	}
	cmd := redislib.NewIntCmd(ctx, args...)
	cmd.SetVal(int64(count))
	return cmd
}

func (m *MockRedis) Exists(ctx context.Context, keys ...string) *redislib.IntCmd {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, key := range keys {
		if _, ok := m.data[key]; ok {
			count++
		}
	}
	args := make([]interface{}, 1+len(keys))
	args[0] = "exists"
	for i, key := range keys {
		args[i+1] = key
	}
	cmd := redislib.NewIntCmd(ctx, args...)
	cmd.SetVal(int64(count))
	return cmd
}

func (m *MockRedis) Expire(ctx context.Context, key string, expiration time.Duration) *redislib.BoolCmd {
	m.mu.Lock()
	defer m.mu.Unlock()
	cmd := redislib.NewBoolCmd(ctx, "expire", key, expiration)
	cmd.SetVal(true)
	return cmd
}

func (m *MockRedis) Close() error {
	return nil
}

func (m *MockRedis) Ping(ctx context.Context) error {
	return nil
}
// isDockerAvailable checks if Docker is available for Testcontainers.
func isDockerAvailable() bool {
	// Check if docker socket exists (common locations)
	if _, err := os.Stat("/var/run/docker.sock"); err == nil {
		return true
	}
	// Check DOCKER_HOST env var
	if os.Getenv("DOCKER_HOST") != "" {
		return true
	}
	return false
}

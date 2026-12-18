package config

import (
	"os"
	"testing"
	"time"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/stretchr/testify/require"
)

func TestConfigAddress(t *testing.T) {
	cfg := &Config{Server: ServerConfig{Host: "127.0.0.1", Port: "9090"}}
	require.Equal(t, "127.0.0.1:9090", cfg.Address())
}

func TestLoadDefaults(t *testing.T) {
	for _, k := range []string{
		"APP_NAME", "APP_ENVIRONMENT", "APP_VERSION", "SERVER_HOST", "SERVER_PORT",
		"SERVER_READ_TIMEOUT", "SERVER_WRITE_TIMEOUT", "SERVER_IDLE_TIMEOUT",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME",
		"DB_CONN_MAX_LIFETIME", "DB_CONN_MAX_IDLE_TIME", "DB_MIGRATION_PATH", "REDIS_HOST", "REDIS_PORT",
		"REDIS_PASSWORD", "REDIS_DB", "REDIS_POOL_SIZE", "REDIS_MIN_IDLE_CONNS",
		"KAFKA_BROKERS", "KAFKA_TOPIC", "JWT_SECRET", "JWT_ISSUER", "JWT_AUDIENCE",
		"JWT_EXPIRY", "JWT_REFRESH_EXPIRY", "LOG_LEVEL", "LOG_FORMAT", "LOG_OUTPUT",
		"SERVICE_NAME", "SERVICE_VERSION", "ENVIRONMENT", "METRICS_ENABLED",
		"METRICS_PATH", "METRICS_PORT", "TRACING_ENABLED", "TRACING_SERVICE_NAME",
		"TRACING_EXPORTER", "TRACING_ENDPOINT", "TRACING_SAMPLE_RATE",
		"FIBER_BODY_LIMIT", "FIBER_READ_TIMEOUT", "FIBER_WRITE_TIMEOUT",
		"FIBER_IDLE_TIMEOUT", "FIBER_REQUEST_TIMEOUT", "FIBER_PREFORK",
	} {
		os.Unsetenv(k)
	}
	
	// Set required environment variables
	t.Setenv("DB_PASSWORD", "test-password")
	t.Setenv("REDIS_PASSWORD", "test-redis-password")
	t.Setenv("JWT_SECRET", "test-jwt-secret")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "commerce-service", cfg.App.Name)
	require.Equal(t, "development", cfg.App.Environment)
	require.Equal(t, "1.0.0", cfg.App.Version)
	require.Equal(t, "0.0.0.0", cfg.Server.Host)
	require.Equal(t, "8080", cfg.Server.Port)
	require.Equal(t, 30*time.Second, cfg.Server.ReadTimeout)
	require.Equal(t, 120*time.Second, cfg.Server.IdleTimeout)
	require.Equal(t, "localhost", cfg.Database.Host)
	require.Equal(t, 5432, cfg.Database.Port)
	require.Equal(t, "postgres", cfg.Database.User)
	require.Equal(t, "bhukkad", cfg.Database.Name)
	require.Equal(t, "disable", cfg.Database.SSLMode)
	require.Equal(t, 1000, cfg.Database.MaxOpenConns)
	require.Equal(t, 5*time.Minute, cfg.Database.ConnMaxLifetime)
	require.Equal(t, "migrations", cfg.Database.MigrationPath)
	require.Equal(t, "localhost", cfg.Redis.Host)
	require.Equal(t, 6379, cfg.Redis.Port)
	require.Equal(t, 500, cfg.Redis.PoolSize)
	require.Equal(t, 100, cfg.Redis.MinIdleConns)
	require.Equal(t, []string{"localhost:9092"}, cfg.Kafka.Brokers)
	require.Equal(t, "commerce-events", cfg.Kafka.Topic)
	require.Equal(t, "test-jwt-secret", cfg.Auth.JWTSecret)
	require.Equal(t, 3600, cfg.Auth.JWTExpiry)
	require.Equal(t, 86400, cfg.Auth.RefreshExpiry)
	require.Equal(t, "info", cfg.Logging.Level)
	require.Equal(t, "json", cfg.Logging.Format)
	require.Equal(t, "stdout", cfg.Logging.Output)
	require.True(t, cfg.Metrics.Enabled)
	require.Equal(t, "/metrics", cfg.Metrics.Path)
	require.Equal(t, "9090", cfg.Metrics.Port)
	require.True(t, cfg.Tracing.Enabled)
	require.Equal(t, 0.01, cfg.Tracing.SampleRate)
	require.Equal(t, 4*1024*1024, cfg.Fiber.BodyLimit)
	require.Equal(t, 25*time.Second, cfg.Fiber.RequestTimeout)
	require.True(t, cfg.Fiber.Prefork)
}

func TestLoadEnvOverridesAndInvalidValues(t *testing.T) {
	t.Setenv("APP_NAME", "custom")
	t.Setenv("APP_ENVIRONMENT", "production")
	t.Setenv("APP_VERSION", "9.9.9")
	t.Setenv("SERVER_HOST", "127.0.0.1")
	t.Setenv("SERVER_PORT", "1234")
	t.Setenv("SERVER_READ_TIMEOUT", "7s")
	t.Setenv("SERVER_WRITE_TIMEOUT", "not-a-duration")
	t.Setenv("SERVER_IDLE_TIMEOUT", "45s")
	t.Setenv("DB_HOST", "db")
	t.Setenv("DB_PORT", "6000")
	t.Setenv("DB_USER", "u")
	t.Setenv("DB_PASSWORD", "p")
	t.Setenv("DB_NAME", "n")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("DB_MAX_OPEN_CONNS", "11")
	t.Setenv("DB_MAX_IDLE_CONNS", "22")
	t.Setenv("DB_CONN_MAX_LIFETIME", "9h")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "8h")
	t.Setenv("DB_MIGRATION_PATH", "migrations/v2")
	t.Setenv("REDIS_HOST", "redis")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "secret")
	t.Setenv("REDIS_DB", "3")
	t.Setenv("REDIS_POOL_SIZE", "42")
	t.Setenv("REDIS_MIN_IDLE_CONNS", "7")
	t.Setenv("KAFKA_BROKERS", "k1:9092,k2:9092")
	t.Setenv("KAFKA_TOPIC", "topic")
	t.Setenv("JWT_SECRET", "jwt")
	t.Setenv("JWT_ISSUER", "issuer")
	t.Setenv("JWT_AUDIENCE", "audience")
	t.Setenv("JWT_EXPIRY", "120")
	t.Setenv("JWT_REFRESH_EXPIRY", "240")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "console")
	t.Setenv("LOG_OUTPUT", "stderr")
	t.Setenv("SERVICE_NAME", "svc")
	t.Setenv("SERVICE_VERSION", "v2")
	t.Setenv("ENVIRONMENT", "staging")
	t.Setenv("METRICS_ENABLED", "0")
	t.Setenv("METRICS_PATH", "/prom")
	t.Setenv("METRICS_PORT", "9191")
	t.Setenv("TRACING_ENABLED", "1")
	t.Setenv("TRACING_SERVICE_NAME", "trace")
	t.Setenv("TRACING_EXPORTER", "otlp")
	t.Setenv("TRACING_ENDPOINT", "http://otlp")
	t.Setenv("TRACING_SAMPLE_RATE", "0.5")
	t.Setenv("FIBER_BODY_LIMIT", "1024")
	t.Setenv("FIBER_READ_TIMEOUT", "1s")
	t.Setenv("FIBER_WRITE_TIMEOUT", "2s")
	t.Setenv("FIBER_IDLE_TIMEOUT", "3s")
	t.Setenv("FIBER_REQUEST_TIMEOUT", "4s")
	t.Setenv("FIBER_PREFORK", "false")

	cfg, err := Load()
	require.NoError(t, err)
	require.Equal(t, "custom", cfg.App.Name)
	require.Equal(t, "production", cfg.App.Environment)
	require.Equal(t, "9.9.9", cfg.App.Version)
	require.Equal(t, "127.0.0.1", cfg.Server.Host)
	require.Equal(t, "1234", cfg.Server.Port)
	require.Equal(t, 7*time.Second, cfg.Server.ReadTimeout)
	require.Equal(t, 30*time.Second, cfg.Server.WriteTimeout)
	require.Equal(t, 45*time.Second, cfg.Server.IdleTimeout)
	require.Equal(t, "db", cfg.Database.Host)
	require.Equal(t, 6000, cfg.Database.Port)
	require.Equal(t, "u", cfg.Database.User)
	require.Equal(t, "p", cfg.Database.Password)
	require.Equal(t, "n", cfg.Database.Name)
	require.Equal(t, "require", cfg.Database.SSLMode)
	require.Equal(t, 11, cfg.Database.MaxOpenConns)
	require.Equal(t, 22, cfg.Database.MaxIdleConns)
	require.Equal(t, 9*time.Hour, cfg.Database.ConnMaxLifetime)
	require.Equal(t, 8*time.Hour, cfg.Database.ConnMaxIdleTime)
	require.Equal(t, "migrations/v2", cfg.Database.MigrationPath)
	require.Equal(t, "redis", cfg.Redis.Host)
	require.Equal(t, 6380, cfg.Redis.Port)
	require.Equal(t, "secret", cfg.Redis.Password)
	require.Equal(t, 3, cfg.Redis.DB)
	require.Equal(t, 42, cfg.Redis.PoolSize)
	require.Equal(t, 7, cfg.Redis.MinIdleConns)
	require.Equal(t, []string{"k1:9092", "k2:9092"}, cfg.Kafka.Brokers)
	require.Equal(t, "topic", cfg.Kafka.Topic)
	require.Equal(t, "jwt", cfg.Auth.JWTSecret)
	require.Equal(t, "issuer", cfg.Auth.Issuer)
	require.Equal(t, "audience", cfg.Auth.Audience)
	require.Equal(t, 120, cfg.Auth.JWTExpiry)
	require.Equal(t, 240, cfg.Auth.RefreshExpiry)
	require.Equal(t, "debug", cfg.Logging.Level)
	require.Equal(t, "console", cfg.Logging.Format)
	require.Equal(t, "stderr", cfg.Logging.Output)
	require.Equal(t, "svc", cfg.Logging.Service)
	require.Equal(t, "v2", cfg.Logging.Version)
	require.Equal(t, "staging", cfg.Logging.Environment)
	require.False(t, cfg.Metrics.Enabled)
	require.Equal(t, "/prom", cfg.Metrics.Path)
	require.Equal(t, "9191", cfg.Metrics.Port)
	require.True(t, cfg.Tracing.Enabled)
	require.Equal(t, "trace", cfg.Tracing.ServiceName)
	require.Equal(t, "otlp", cfg.Tracing.Exporter)
	require.Equal(t, "http://otlp", cfg.Tracing.Endpoint)
	require.Equal(t, 0.5, cfg.Tracing.SampleRate)
	require.Equal(t, 1024, cfg.Fiber.BodyLimit)
	require.Equal(t, 1*time.Second, cfg.Fiber.ReadTimeout)
	require.Equal(t, 2*time.Second, cfg.Fiber.WriteTimeout)
	require.Equal(t, 3*time.Second, cfg.Fiber.IdleTimeout)
	require.Equal(t, 4*time.Second, cfg.Fiber.RequestTimeout)
	require.False(t, cfg.Fiber.Prefork)
}

func TestLoadInvalidConfig(t *testing.T) {
	// Unset env vars to trigger defaults, then validate will pass with defaults
	// To test invalid config, we need to create a config with empty required fields
	// Since Load() uses defaults, we test Validate directly
	err := (&Config{}).Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "database host is required")
}

func TestValidate(t *testing.T) {
	require.NoError(t, (&Config{Database: DatabaseConfig{Host: "h", User: "u", Name: "n", Password: "p"}, Redis: RedisConfig{Password: "p"}, Auth: AuthConfig{JWTSecret: "secret"}}).Validate())
	err := (&Config{}).Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "database host is required")
	// Validate returns first error only
	err = (&Config{Database: DatabaseConfig{User: "u", Name: "n", Password: "p"}, Redis: RedisConfig{Password: "p"}, Auth: AuthConfig{JWTSecret: "secret"}}).Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "database host is required")
	err = (&Config{Database: DatabaseConfig{Host: "h", Name: "n", Password: "p"}, Redis: RedisConfig{Password: "p"}, Auth: AuthConfig{JWTSecret: "secret"}}).Validate()
	require.Error(t, err)
	require.Contains(t, err.Error(), "database user is required")
}

func TestDatabaseConfigConversion(t *testing.T) {
	src := database.Config{
		Host: "h", Port: 5432, User: "u", Password: "p", Name: "n", SSLMode: "require",
		MaxConns: 10, MinConns: 5, MaxConnLifetime: time.Hour, MaxConnIdleTime: 30 * time.Minute,
	}
	got := DatabaseConfigFromApp(src)
	require.Equal(t, src, got)
	def := DefaultDatabaseConfig()
	require.Equal(t, "localhost", def.Host)
	require.Equal(t, 5432, def.Port)
	require.Equal(t, int32(1000), def.MaxConns)
	require.Equal(t, int32(200), def.MinConns)
	require.Equal(t, time.Hour, def.MaxConnLifetime)
	require.Equal(t, 30*time.Minute, def.MaxConnIdleTime)
}

func TestNewFiberConfigFromApp(t *testing.T) {
	got := NewFiberConfigFromApp(FiberConfig{
		BodyLimit:      1234,
		ReadTimeout:    3 * time.Second,
		WriteTimeout:   2500 * time.Millisecond,
		IdleTimeout:    4 * time.Second,
		RequestTimeout: 999 * time.Millisecond,
	})
	require.Equal(t, 1234, got.BodyLimit)
	require.Equal(t, 3000, got.ReadTimeout)
	require.Equal(t, 2500, got.WriteTimeout)
	require.Equal(t, 4000, got.IdleTimeout)
	require.Equal(t, 999, got.RequestTimeout)
}

func TestLoggerConfigConversion(t *testing.T) {
	in := LoggingConfig{Level: "debug", Format: "console", Output: "stderr", Service: "s", Version: "v", Environment: "e"}
	got := LoggerConfigFromApp(in)
	require.Equal(t, "debug", got.Level)
	require.Equal(t, "console", got.Format)
	require.Equal(t, "stderr", got.Output)
	def := DefaultLoggerConfig()
	require.Equal(t, "info", def.Level)
	require.Equal(t, "json", def.Format)
	require.Equal(t, "stdout", def.Output)
}
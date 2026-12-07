package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Load loads configuration from environment variables.
func Load() (*Config, error) {
	cfg := &Config{
		App: AppConfig{
			Name:        getEnv("APP_NAME", "commerce-service"),
			Environment: getEnv("APP_ENVIRONMENT", "development"),
			Version:     getEnv("APP_VERSION", "1.0.0"),
		},
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  getDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getDuration("SERVER_IDLE_TIMEOUT", 120*time.Second),
		},
		Database: DatabaseConfig{
			Host: getEnv("DB_HOST", "localhost"), Port: getInt("DB_PORT", 5432),
			User: getEnv("DB_USER", "postgres"), Password: getEnv("DB_PASSWORD", "postgres"),
			Name: getEnv("DB_NAME", "bhukkad"), SSLMode: getEnv("DB_SSLMODE", "disable"),
			MaxOpenConns: getInt("DB_MAX_OPEN_CONNS", 500), MaxIdleConns: getInt("DB_MAX_IDLE_CONNS", 100),
			ConnMaxLifetime: getDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
			ConnMaxIdleTime: getDuration("DB_CONN_MAX_IDLE_TIME", 1*time.Minute),
			MigrationPath:   getEnv("DB_MIGRATION_PATH", "migrations"),
		},
		Redis: RedisConfig{
			Host: getEnv("REDIS_HOST", "localhost"), Port: getInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""), DB: getInt("REDIS_DB", 0),
			PoolSize: getInt("REDIS_POOL_SIZE", 200), MinIdleConns: getInt("REDIS_MIN_IDLE_CONNS", 50),
		},
		Kafka: KafkaConfig{
			Brokers: []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
			Topic:   getEnv("KAFKA_TOPIC", "commerce-events"),
		},
		Auth: AuthConfig{
			JWTSecret: getEnv("JWT_SECRET", "change-me"), Issuer: getEnv("JWT_ISSUER", "commerce"),
			Audience: getEnv("JWT_AUDIENCE", "commerce-api"), JWTExpiry: getInt("JWT_EXPIRY", 3600),
			RefreshExpiry: getInt("JWT_REFRESH_EXPIRY", 86400),
		},
		Logging: LoggingConfig{
			Level: getEnv("LOG_LEVEL", "info"), Format: getEnv("LOG_FORMAT", "json"),
			Output: getEnv("LOG_OUTPUT", "stdout"), Service: getEnv("SERVICE_NAME", "commerce"),
			Version: getEnv("SERVICE_VERSION", "1.0.0"), Environment: getEnv("ENVIRONMENT", "development"),
		},
		Metrics: MetricsConfig{
			Enabled: getBool("METRICS_ENABLED", true), Path: getEnv("METRICS_PATH", "/metrics"),
			Port: getEnv("METRICS_PORT", "9090"),
		},
		Tracing: TracingConfig{
			Enabled: getBool("TRACING_ENABLED", true), ServiceName: getEnv("TRACING_SERVICE_NAME", "commerce"),
			Exporter: getEnv("TRACING_EXPORTER", "stdout"), Endpoint: getEnv("TRACING_ENDPOINT", ""),
			SampleRate: getFloat("TRACING_SAMPLE_RATE", 0.01),
		},
		Fiber: FiberConfig{
			BodyLimit: getInt("FIBER_BODY_LIMIT", 4*1024*1024),
			ReadTimeout: getDuration("FIBER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getDuration("FIBER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout: getDuration("FIBER_IDLE_TIMEOUT", 120*time.Second),
			RequestTimeout: getDuration("FIBER_REQUEST_TIMEOUT", 25*time.Second),
			Prefork: getBool("FIBER_PREFORK", true),
		},
	}
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Database.Host == "" { return fmt.Errorf("database host is required") }
	if c.Database.User == "" { return fmt.Errorf("database user is required") }
	if c.Database.Name == "" { return fmt.Errorf("database name is required") }
	return nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" { return v }
	return def
}
func getInt(key string, def int) int {
	if v := os.Getenv(key); v != "" { if r, err := strconv.Atoi(v); err == nil { return r } }
	return def
}
func getBool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" { return v == "true" || v == "1" }
	return def
}
func getFloat(key string, def float64) float64 {
	if v := os.Getenv(key); v != "" { if r, err := strconv.ParseFloat(v, 64); err == nil { return r } }
	return def
}
func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" { if d, err := time.ParseDuration(v); err == nil { return d } }
	return def
}

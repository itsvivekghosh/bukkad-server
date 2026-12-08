package config

import (
	"fmt"
	"os"
	"time"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
)

type Config struct {
	App      AppConfig      `json:"app"`
	Database database.Config `json:"database"`
	Redis    RedisConfig    `json:"redis"`
	Server   ServerConfig   `json:"server"`
	Logger   LoggerConfig   `json:"logger"`
	Fiber    FiberConfig    `json:"fiber"`
	Tracing  TracingConfig  `json:"tracing"`
	Metrics  MetricsConfig  `json:"metrics"`
}

type AppConfig struct { Name string `json:"name" env:"APP_NAME"`; Environment string `json:"environment" env:"APP_ENVIRONMENT"`; Version string `json:"version" env:"APP_VERSION"` }
type ServerConfig struct { Host string `json:"host" env:"SERVER_HOST"`; Port int `json:"port" env:"SERVER_PORT"`; ReadTimeout time.Duration `json:"read_timeout" env:"SERVER_READ_TIMEOUT"`; WriteTimeout time.Duration `json:"write_timeout" env:"SERVER_WRITE_TIMEOUT"`; IdleTimeout time.Duration `json:"idle_timeout" env:"SERVER_IDLE_TIMEOUT"` }
type LoggerConfig struct { Level string `json:"level" env:"LOG_LEVEL"`; Format string `json:"format" env:"LOG_FORMAT"`; Output string `json:"output" env:"LOG_OUTPUT"` }
type FiberConfig struct { Prefork bool `json:"prefork" env:"FIBER_PREFORK"`; BodyLimit int `json:"body_limit" env:"FIBER_BODY_LIMIT"`; ReadTimeout time.Duration `json:"read_timeout" env:"FIBER_READ_TIMEOUT"`; WriteTimeout time.Duration `json:"write_timeout" env:"FIBER_WRITE_TIMEOUT"`; IdleTimeout time.Duration `json:"idle_timeout" env:"FIBER_IDLE_TIMEOUT"`; RequestTimeout time.Duration `json:"request_timeout" env:"FIBER_REQUEST_TIMEOUT"` }
type TracingConfig struct { Enabled bool `json:"enabled" env:"TRACING_ENABLED"`; ExporterType string `json:"exporter_type" env:"TRACING_EXPORTER_TYPE"`; Endpoint string `json:"endpoint" env:"TRACING_ENDPOINT"`; SampleRate float64 `json:"sample_rate" env:"TRACING_SAMPLE_RATE"` }
type MetricsConfig struct { Enabled bool `json:"enabled" env:"METRICS_ENABLED"`; Path string `json:"path" env:"METRICS_PATH"`; Port string `json:"port" env:"METRICS_PORT"`; Namespace string `json:"namespace" env:"METRICS_NAMESPACE"`; Subsystem string `json:"subsystem" env:"METRICS_SUBSYSTEM"` }
type RedisConfig struct { Host string `json:"host" env:"REDIS_HOST"`; Port int `json:"port" env:"REDIS_PORT"`; Password string `json:"password" env:"REDIS_PASSWORD"`; DB int `json:"db" env:"REDIS_DB"`; PoolSize int `json:"pool_size" env:"REDIS_POOL_SIZE"`; MinIdleConns int `json:"min_idle_conns" env:"REDIS_MIN_IDLE_CONNS"` }

func Load() (*Config, error) {
	cfg := &Config{
		App: AppConfig{Name: "catalog-service", Environment: getEnv("APP_ENVIRONMENT", "development"), Version: "1.0.0"},
		Database: database.Config{
			Host: getEnv("DB_HOST", "localhost"), Port: getEnvAsInt("DB_PORT", 5432),
			User: getEnv("DB_USER", "postgres"), Password: getEnv("DB_PASSWORD", "postgres"),
			Name: getEnv("DB_NAME", "bhukkad"), SSLMode: getEnv("DB_SSLMODE", "disable"),
			MaxConns: getEnvAsInt32("DB_MAX_CONNS", 500), MinConns: getEnvAsInt32("DB_MIN_CONNS", 100),
			MaxConnLifetime: getEnvAsDuration("DB_MAX_CONN_LIFETIME", 5*time.Minute),
			MaxConnIdleTime: getEnvAsDuration("DB_MAX_CONN_IDLE_TIME", 1*time.Minute),
		},
		Redis: RedisConfig{
			Host: getEnv("REDIS_HOST", "localhost"), Port: getEnvAsInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""), DB: getEnvAsInt("REDIS_DB", 0),
			PoolSize: getEnvAsInt("REDIS_POOL_SIZE", 200), MinIdleConns: getEnvAsInt("REDIS_MIN_IDLE_CONNS", 50),
		},
		Server: ServerConfig{Host: getEnv("SERVER_HOST", "0.0.0.0"), Port: getEnvAsInt("SERVER_PORT", 8080), ReadTimeout: getEnvAsDuration("SERVER_READ_TIMEOUT", 30*time.Second), WriteTimeout: getEnvAsDuration("SERVER_WRITE_TIMEOUT", 30*time.Second), IdleTimeout: getEnvAsDuration("SERVER_IDLE_TIMEOUT", 120*time.Second)},
		Logger: LoggerConfig{Level: getEnv("LOG_LEVEL", "info"), Format: getEnv("LOG_FORMAT", "json"), Output: getEnv("LOG_OUTPUT", "stdout")},
		Fiber: FiberConfig{Prefork: getEnvAsBool("FIBER_PREFORK", true), BodyLimit: getEnvAsInt("FIBER_BODY_LIMIT", 4*1024*1024), ReadTimeout: getEnvAsDuration("FIBER_READ_TIMEOUT", 30*time.Second), WriteTimeout: getEnvAsDuration("FIBER_WRITE_TIMEOUT", 30*time.Second), IdleTimeout: getEnvAsDuration("FIBER_IDLE_TIMEOUT", 120*time.Second), RequestTimeout: getEnvAsDuration("FIBER_REQUEST_TIMEOUT", 25*time.Second)},
		Tracing: TracingConfig{Enabled: getEnvAsBool("TRACING_ENABLED", true), ExporterType: getEnv("TRACING_EXPORTER_TYPE", "stdout"), Endpoint: getEnv("TRACING_ENDPOINT", "localhost:4317"), SampleRate: getEnvAsFloat("TRACING_SAMPLE_RATE", 0.01)},
		Metrics: MetricsConfig{Enabled: getEnvAsBool("METRICS_ENABLED", true), Path: getEnv("METRICS_PATH", "/metrics"), Port: getEnv("METRICS_PORT", "9090"), Namespace: getEnv("METRICS_NAMESPACE", "catalog"), Subsystem: getEnv("METRICS_SUBSYSTEM", "http")},
	}
	if err := cfg.Validate(); err != nil { return nil, fmt.Errorf("invalid configuration: %w", err) }
	return cfg, nil
}
func (c *Config) Validate() error { if c.Database.Host == "" { return fmt.Errorf("database host is required") }; if c.Database.User == "" { return fmt.Errorf("database user is required") }; if c.Database.Name == "" { return fmt.Errorf("database name is required") }; if c.Server.Port <= 0 || c.Server.Port > 65535 { return fmt.Errorf("invalid server port") }; return nil }
func (c *Config) Address() string { return c.Server.Host + ":" + itoa(c.Server.Port) }
func (c *Config) IsProduction() bool { return c.App.Environment == "production" }
func getEnv(key, defaultVal string) string { if v := os.Getenv(key); v != "" { return v }; return defaultVal }
func getEnvAsInt(key string, defaultVal int) int { if v := os.Getenv(key); v != "" { var r int; fmt.Sscanf(v, "%d", &r); return r }; return defaultVal }
func getEnvAsInt32(key string, defaultVal int32) int32 { if v := os.Getenv(key); v != "" { var r int32; fmt.Sscanf(v, "%d", &r); return r }; return defaultVal }
func getEnvAsBool(key string, defaultVal bool) bool { if v := os.Getenv(key); v != "" { return v == "true" || v == "1" }; return defaultVal }
func getEnvAsDuration(key string, defaultVal time.Duration) time.Duration { if v := os.Getenv(key); v != "" { if d, err := time.ParseDuration(v); err == nil { return d } }; return defaultVal }
func getEnvAsFloat(key string, defaultVal float64) float64 { if v := os.Getenv(key); v != "" { var r float64; fmt.Sscanf(v, "%f", &r); return r }; return defaultVal }
func itoa(i int) string { if i == 0 { return "0" }; var buf [12]byte; pos := len(buf); neg := i < 0; if neg { i = -i }; for i > 0 { pos--; buf[pos] = byte('0' + i%10); i /= 10 }; if neg { pos--; buf[pos] = '-' }; return string(buf[pos:]) }

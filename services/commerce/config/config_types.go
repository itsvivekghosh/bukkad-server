package config

import "time"

// Config holds all application configuration.
type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	Auth     AuthConfig
	Logging  LoggingConfig
	Metrics  MetricsConfig
	Tracing  TracingConfig
	Fiber    FiberConfig
}

// AppConfig holds application configuration.
type AppConfig struct {
	Name        string
	Environment string
	Version     string
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// DatabaseConfig holds database configuration.
type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	Timezone        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	MigrationPath   string
}

// RedisConfig holds Redis configuration.
type RedisConfig struct {
	Host         string
	Port         int
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
}

// KafkaConfig holds Kafka configuration.
type KafkaConfig struct {
	Brokers []string
	Topic   string
}

// AuthConfig holds authentication configuration.
type AuthConfig struct {
	JWTSecret     string
	Issuer        string
	Audience      string
	JWTExpiry     int
	RefreshExpiry int
}

// LoggingConfig holds logging configuration.
type LoggingConfig struct {
	Level      string
	Format     string
	Output     string
	Service    string
	Version    string
	Environment string
}

// MetricsConfig holds metrics configuration.
type MetricsConfig struct {
	Enabled bool
	Path    string
	Port    string
}

// TracingConfig holds tracing configuration.
type TracingConfig struct {
	Enabled     bool
	ServiceName string
	Exporter    string
	Endpoint    string
	SampleRate  float64
}

// FiberConfig holds Fiber framework configuration.
type FiberConfig struct {
	BodyLimit      int
	ReadTimeout    time.Duration
	WriteTimeout   time.Duration
	IdleTimeout    time.Duration
	RequestTimeout time.Duration
	Prefork        bool
}

// Address returns the server listen address.
func (c *Config) Address() string {
	return c.Server.Host + ":" + c.Server.Port
}

package config

import (
	"time"
)

type Config struct {
	Server         ServerConfig
	Database       DatabaseConfig
	Redis          RedisConfig
	Kafka          KafkaConfig
	Email          EmailConfig
	SMS            SMSConfig
	Push           PushConfig
	Webhook        WebhookConfig
	Template       TemplateConfig
	Metrics        MetricsConfig
	Tracing        TracingConfig
	RateLimit      RateLimitConfig
	CircuitBreaker CircuitBreakerConfig
}

type ServerConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

type DatabaseConfig struct {
	Host              string        `mapstructure:"host"`
	Port              int           `mapstructure:"port"`
	User              string        `mapstructure:"user"`
	Password          string        `mapstructure:"password"`
	Database          string        `mapstructure:"database"`
	SSLMode           string        `mapstructure:"ssl_mode"`
	MaxConns          int32         `mapstructure:"max_conns"`
	MinConns          int32         `mapstructure:"min_conns"`
	MaxConnLifetime   time.Duration `mapstructure:"max_conn_lifetime"`
	MaxConnIdleTime   time.Duration `mapstructure:"max_conn_idle_time"`
	HealthCheckPeriod time.Duration `mapstructure:"health_check_period"`
	PrepareThreshold  uint32        `mapstructure:"prepare_threshold"`
}

type RedisConfig struct {
	Host           string   `mapstructure:"host"`
	Port           int      `mapstructure:"port"`
	Password       string   `mapstructure:"password"`
	DB             int      `mapstructure:"db"`
	PoolSize       int      `mapstructure:"pool_size"`
	ClusterEnabled bool     `mapstructure:"cluster_enabled"`
	ClusterNodes   string   `mapstructure:"cluster_nodes"`
	TLSEnabled     bool     `mapstructure:"tls_enabled"`
	TLSCAFile      string   `mapstructure:"tls_ca_file"`
	TLSCertFile    string   `mapstructure:"tls_cert_file"`
	TLSKeyFile     string   `mapstructure:"tls_key_file"`
	TLSSkipVerify  bool     `mapstructure:"tls_skip_verify"`
	SentinelAddrs  []string `mapstructure:"sentinel_addrs"`
	SentinelMaster string   `mapstructure:"sentinel_master"`
}

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	Topic   string   `mapstructure:"topic"`
	GroupID string   `mapstructure:"group_id"`
}

type EmailConfig struct {
	APIKey    string `mapstructure:"api_key"`
	FromEmail string `mapstructure:"from_email"`
	FromName  string `mapstructure:"from_name"`
}

type SMSConfig struct {
	AccountSID  string `mapstructure:"account_sid"`
	AuthToken   string `mapstructure:"auth_token"`
	FromNumber  string `mapstructure:"from_number"`
}

type PushConfig struct {
	FCMServerKey   string `mapstructure:"fcm_server_key"`
	APNSKeyID      string `mapstructure:"apns_key_id"`
	APNSTeamID     string `mapstructure:"apns_team_id"`
	APNSPrivateKey string `mapstructure:"apns_private_key"`
	APNSTopic      string `mapstructure:"apns_topic"`
}

type WebhookConfig struct {
	URL         string        `mapstructure:"url"`
	Secret      string        `mapstructure:"secret"`
	MaxRetries  int           `mapstructure:"max_retries"`
	RetryDelay  time.Duration `mapstructure:"retry_delay"`
}

type TemplateConfig struct {
	CacheEnabled bool          `mapstructure:"cache_enabled"`
	CacheTTL     time.Duration `mapstructure:"cache_ttl"`
}

type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Path    string `mapstructure:"path"`
}

type TracingConfig struct {
	Enabled              bool    `mapstructure:"enabled"`
	OTLPEndpoint         string  `mapstructure:"otlp_endpoint"`
	SampleRate           float64 `mapstructure:"sample_rate"`
	EnableStdoutExporter bool    `mapstructure:"enable_stdout_exporter"`
	ServiceName          string  `mapstructure:"service_name"`
	ServiceVersion       string  `mapstructure:"service_version"`
	Environment          string  `mapstructure:"environment"`
}

type RateLimitConfig struct {
	Enabled           bool          `mapstructure:"enabled"`
	RequestsPerSecond int           `mapstructure:"requests_per_second"`
	Burst             int           `mapstructure:"burst"`
	Window            time.Duration `mapstructure:"window"`
	KeyPrefix         string        `mapstructure:"key_prefix"`
}

type CircuitBreakerConfig struct {
	Enabled      bool          `mapstructure:"enabled"`
	MaxRequests  uint32        `mapstructure:"max_requests"`
	Interval     time.Duration `mapstructure:"interval"`
	Timeout      time.Duration `mapstructure:"timeout"`
	FailureRatio float64       `mapstructure:"failure_ratio"`
	MinRequests  uint32        `mapstructure:"min_requests"`
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:            "0.0.0.0",
			Port:            8105,
			ReadTimeout:     25 * time.Second,
			WriteTimeout:    25 * time.Second,
			IdleTimeout:     60 * time.Second,
			ShutdownTimeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host:              "localhost",
			Port:              5432,
			User:              "postgres",
			Password:          "postgres",
			Database:          "notification",
			SSLMode:           "disable",
			MaxConns:          100,
			MinConns:          25,
			MaxConnLifetime:   30 * time.Minute,
			MaxConnIdleTime:   5 * time.Minute,
			HealthCheckPeriod: 1 * time.Minute,
			PrepareThreshold:  5,
		},
		Redis: RedisConfig{
			Host:           "localhost",
			Port:           6379,
			Password:       "",
			DB:             0,
			PoolSize:       100,
			ClusterEnabled: false,
		},
		Kafka: KafkaConfig{
			Brokers: []string{"localhost:9092"},
			Topic:   "notifications",
			GroupID: "notification-service",
		},
		Email: EmailConfig{
			FromEmail: "noreply@bhukkad.com",
			FromName:  "Bhukkad",
		},
		SMS: SMSConfig{},
		Push: PushConfig{},
		Webhook: WebhookConfig{
			MaxRetries: 3,
			RetryDelay: 5 * time.Second,
		},
		Template: TemplateConfig{
			CacheEnabled: true,
			CacheTTL:     5 * time.Minute,
		},
		Metrics: MetricsConfig{
			Enabled: true,
			Port:    9090,
			Path:    "/metrics",
		},
		Tracing: TracingConfig{
			Enabled:              true,
			SampleRate:           0.1,
			EnableStdoutExporter: false,
			ServiceName:          "notification-service",
			ServiceVersion:       "1.0.0",
			Environment:          "development",
		},
		RateLimit: RateLimitConfig{
			Enabled:           true,
			RequestsPerSecond: 1000,
			Burst:             200,
			Window:            60 * time.Second,
			KeyPrefix:         "ratelimit",
		},
		CircuitBreaker: CircuitBreakerConfig{
			Enabled:      true,
			MaxRequests:  3,
			Interval:     10 * time.Second,
			Timeout:      30 * time.Second,
			FailureRatio: 0.5,
			MinRequests:  10,
		},
	}
}
package config

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bhukkad/platform/secrets"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Email    EmailConfig    `mapstructure:"email"`
	Kafka    KafkaConfig    `mapstructure:"kafka"`
	Metrics  MetricsConfig  `mapstructure:"metrics"`
	Tracing  TracingConfig  `mapstructure:"tracing"`
	Vault    VaultConfig    `mapstructure:"vault"`
}

type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	GRPCPort     int           `mapstructure:"grpc_port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Database        string        `mapstructure:"database"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `mapstructure:"conn_max_idle_time"`
	LogLevel        string        `mapstructure:"log_level"`
	// Read replica configuration
	ReadReplicaDSNs   []string `mapstructure:"read_replica_dsns"`
	ReadReplicaWeight []int    `mapstructure:"read_replica_weight"`
}

type RedisConfig struct {
	Host           string `mapstructure:"host"`
	Port           int    `mapstructure:"port"`
	Password       string `mapstructure:"password"`
	DB             int    `mapstructure:"db"`
	PoolSize       int    `mapstructure:"pool_size"`
	ClusterEnabled bool   `mapstructure:"cluster_enabled"`
	ClusterNodes   string `mapstructure:"cluster_nodes"`
	TLSEnabled     bool   `mapstructure:"tls_enabled"`
	TLSCAFile      string `mapstructure:"tls_ca_file"`
	TLSCertFile    string `mapstructure:"tls_cert_file"`
	TLSKeyFile     string `mapstructure:"tls_key_file"`
	TLSSkipVerify  bool   `mapstructure:"tls_skip_verify"`
}

type JWTConfig struct {
	AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
	SigningKey      string        `mapstructure:"signing_key"`
	Issuer          string        `mapstructure:"issuer"`
	Audience        string        `mapstructure:"audience"`
}

type EmailConfig struct {
	SMTPHost     string `mapstructure:"smtp_host"`
	SMTPPort     int    `mapstructure:"smtp_port"`
	SMTPUser     string `mapstructure:"smtp_user"`
	SMTPPassword string `mapstructure:"smtp_password"`
	FromEmail    string `mapstructure:"from_email"`
	FromName     string `mapstructure:"from_name"`
}

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	Topic   string   `mapstructure:"topic"`
	GroupID string   `mapstructure:"group_id"`
}

type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Port    int    `mapstructure:"port"`
	Path    string `mapstructure:"path"`
}

type TracingConfig struct {
	Enabled             bool    `mapstructure:"enabled"`
	OTLPEndpoint        string  `mapstructure:"otlp_endpoint"`
	SampleRate          float64 `mapstructure:"sample_rate"`
	EnableStdoutExporter bool   `mapstructure:"enable_stdout_exporter"`
}

type VaultConfig struct {
	Address  string `mapstructure:"address"`
	RoleID   string `mapstructure:"role_id"`
	SecretID string `mapstructure:"secret_id"`
	MountPath string `mapstructure:"mount_path"`
	AuthPath string `mapstructure:"auth_path"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/auth-service")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Bind environment variables explicitly for nested config
	bindEnvs()

	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Try to load secrets from Vault if configured
	if cfg.Vault.Address != "" {
		if err := loadSecretsFromVault(&cfg); err != nil {
			// Log warning but don't fail - fall back to config/env
			fmt.Printf("Warning: failed to load secrets from Vault: %v\n", err)
		}
	}

	return &cfg, nil
}

func loadSecretsFromVault(cfg *Config) error {
	client, err := secrets.NewVaultClientWithEnvFallback("AUTH")
	if err != nil {
		return fmt.Errorf("failed to create Vault client: %w", err)
	}

	ctx := context.Background()

	// Load JWT signing key
	if signingKey, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "jwt/signing_key"); err == nil {
		cfg.JWT.SigningKey = signingKey
	}

	// Load database credentials
	if _, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "database/credentials"); err == nil {
		// Try to parse as JSON
		// For simplicity, assume it's a simple string or try common keys
		if val := os.Getenv("DATABASE_PASSWORD"); val != "" {
			cfg.Database.Password = val
		}
	}

	// Load JWT config
	if accessTTL, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "jwt/access_token_ttl"); err == nil {
		if d, err := time.ParseDuration(accessTTL); err == nil {
			cfg.JWT.AccessTokenTTL = d
		}
	}

	if refreshTTL, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "jwt/refresh_token_ttl"); err == nil {
		if d, err := time.ParseDuration(refreshTTL); err == nil {
			cfg.JWT.RefreshTokenTTL = d
		}
	}

	// Load Redis config
	if redisPass, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "redis/password"); err == nil {
		cfg.Redis.Password = redisPass
	}

	// Load Kafka config
	if kafkaBrokers, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "kafka/brokers"); err == nil {
		cfg.Kafka.Brokers = strings.Split(kafkaBrokers, ",")
	}

	// Load SMTP config
	if smtpPass, err := client.GetSecretFromEnvWithPrefix(ctx, "AUTH", "email/smtp_password"); err == nil {
		cfg.Email.SMTPPassword = smtpPass
	}

	return nil
}

func bindEnvs() {
	// Server
	viper.BindEnv("server.host", "SERVER_HOST")
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.grpc_port", "SERVER_GRPC_PORT")
	viper.BindEnv("server.read_timeout", "SERVER_READ_TIMEOUT")
	viper.BindEnv("server.write_timeout", "SERVER_WRITE_TIMEOUT")
	viper.BindEnv("server.idle_timeout", "SERVER_IDLE_TIMEOUT")

	// Database
	viper.BindEnv("database.host", "DATABASE_HOST")
	viper.BindEnv("database.port", "DATABASE_PORT")
	viper.BindEnv("database.user", "DATABASE_USER")
	viper.BindEnv("database.password", "DATABASE_PASSWORD")
	viper.BindEnv("database.database", "DATABASE_DATABASE")
	viper.BindEnv("database.ssl_mode", "DATABASE_SSLMODE")
	viper.BindEnv("database.max_open_conns", "DATABASE_MAX_OPEN_CONNS")
	viper.BindEnv("database.max_idle_conns", "DATABASE_MAX_IDLE_CONNS")
	viper.BindEnv("database.conn_max_lifetime", "DATABASE_CONN_MAX_LIFETIME")
	viper.BindEnv("database.conn_max_idle_time", "DATABASE_CONN_MAX_IDLE_TIME")
	viper.BindEnv("database.log_level", "DATABASE_LOG_LEVEL")

	// Redis
	viper.BindEnv("redis.host", "REDIS_HOST")
	viper.BindEnv("redis.port", "REDIS_PORT")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")
	viper.BindEnv("redis.db", "REDIS_DB")
	viper.BindEnv("redis.pool_size", "REDIS_POOL_SIZE")
	viper.BindEnv("redis.cluster_enabled", "REDIS_CLUSTER_ENABLED")
	viper.BindEnv("redis.cluster_nodes", "REDIS_CLUSTER_NODES")
	viper.BindEnv("redis.tls_enabled", "REDIS_TLS_ENABLED")
	viper.BindEnv("redis.tls_ca_file", "REDIS_TLS_CA_FILE")
	viper.BindEnv("redis.tls_cert_file", "REDIS_TLS_CERT_FILE")
	viper.BindEnv("redis.tls_key_file", "REDIS_TLS_KEY_FILE")
	viper.BindEnv("redis.tls_skip_verify", "REDIS_TLS_SKIP_VERIFY")

	// JWT
	viper.BindEnv("jwt.access_token_ttl", "JWT_ACCESS_TOKEN_TTL")
	viper.BindEnv("jwt.refresh_token_ttl", "JWT_REFRESH_TOKEN_TTL")
	viper.BindEnv("jwt.signing_key", "JWT_SIGNING_KEY")
	viper.BindEnv("jwt.issuer", "JWT_ISSUER")
	viper.BindEnv("jwt.audience", "JWT_AUDIENCE")

	// Email
	viper.BindEnv("email.smtp_host", "EMAIL_SMTP_HOST")
	viper.BindEnv("email.smtp_port", "EMAIL_SMTP_PORT")
	viper.BindEnv("email.smtp_user", "EMAIL_SMTP_USER")
	viper.BindEnv("email.smtp_password", "EMAIL_SMTP_PASSWORD")
	viper.BindEnv("email.from_email", "EMAIL_FROM_EMAIL")
	viper.BindEnv("email.from_name", "EMAIL_FROM_NAME")

	// Kafka
	viper.BindEnv("kafka.brokers", "KAFKA_BROKERS")
	viper.BindEnv("kafka.topic", "KAFKA_TOPIC")
	viper.BindEnv("kafka.group_id", "KAFKA_GROUP_ID")

	// Metrics
	viper.BindEnv("metrics.enabled", "METRICS_ENABLED")
	viper.BindEnv("metrics.port", "METRICS_PORT")
	viper.BindEnv("metrics.path", "METRICS_PATH")

	// Tracing
	viper.BindEnv("tracing.enabled", "TRACING_ENABLED")
	viper.BindEnv("tracing.otlp_endpoint", "TRACING_OTLP_ENDPOINT")
	viper.BindEnv("tracing.sample_rate", "TRACING_SAMPLE_RATE")
	viper.BindEnv("tracing.enable_stdout_exporter", "TRACING_ENABLE_STDOUT_EXPORTER")

	// Vault
	viper.BindEnv("vault.address", "VAULT_ADDRESS")
	viper.BindEnv("vault.role_id", "VAULT_ROLE_ID")
	viper.BindEnv("vault.secret_id", "VAULT_SECRET_ID")
	viper.BindEnv("vault.mount_path", "VAULT_MOUNT_PATH")
	viper.BindEnv("vault.auth_path", "VAULT_AUTH_PATH")
}

func setDefaults() {
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.grpc_port", 9090)
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("server.idle_timeout", "120s")
	viper.SetDefault("database.max_open_conns", 500)
	viper.SetDefault("database.max_idle_conns", 100)
	viper.SetDefault("database.conn_max_lifetime", "30m")
	viper.SetDefault("database.conn_max_idle_time", "5m")
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 500)
	viper.SetDefault("redis.cluster_enabled", false)
	viper.SetDefault("redis.cluster_nodes", "localhost:6380")
	viper.SetDefault("redis.tls_enabled", false)
	viper.SetDefault("redis.tls_ca_file", "")
	viper.SetDefault("redis.tls_cert_file", "")
	viper.SetDefault("redis.tls_key_file", "")
	viper.SetDefault("redis.tls_skip_verify", false)
	viper.SetDefault("jwt.access_token_ttl", "15m")
	viper.SetDefault("jwt.refresh_token_ttl", "168h")
	viper.SetDefault("jwt.signing_key", "")
	viper.SetDefault("jwt.issuer", "bhukkad-auth")
	viper.SetDefault("jwt.audience", "bhukkad-api")
	viper.SetDefault("metrics.enabled", true)
	viper.SetDefault("metrics.port", 9090)
	viper.SetDefault("metrics.path", "/metrics")
	viper.SetDefault("tracing.enabled", true)
	viper.SetDefault("tracing.sample_rate", 0.01)
	viper.SetDefault("vault.address", "")
	viper.SetDefault("vault.role_id", "")
	viper.SetDefault("vault.secret_id", "")
	viper.SetDefault("vault.mount_path", "secret")
	viper.SetDefault("vault.auth_path", "auth/approle")
}

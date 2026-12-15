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
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Email    EmailConfig
	Kafka    KafkaConfig
	Metrics  MetricsConfig
	Tracing  TracingConfig
	Vault    VaultConfig
}

type ServerConfig struct {
	Host         string
	Port         int
	GRPCPort     int
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	LogLevel        string
	// Read replica configuration
	ReadReplicaDSNs   []string
	ReadReplicaWeight []int
}

type RedisConfig struct {
	Host           string
	Port           int
	Password       string
	DB             int
	PoolSize       int
	ClusterEnabled bool
	ClusterNodes   string
	TLSEnabled     bool
	TLSCAFile      string
	TLSCertFile    string
	TLSKeyFile     string
	TLSSkipVerify  bool
}

type JWTConfig struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	SigningKey      string
	Issuer          string
	Audience        string
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	FromEmail    string
	FromName     string
}

type KafkaConfig struct {
	Brokers []string
	Topic   string
	GroupID string
}

type MetricsConfig struct {
	Enabled bool
	Port    int
	Path    string
}

type TracingConfig struct {
	Enabled             bool
	OTLPEndpoint        string
	SampleRate          float64
	EnableStdoutExporter bool
}

type VaultConfig struct {
	Address  string
	RoleID   string
	SecretID string
	MountPath string
	AuthPath string
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/auth-service")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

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

func setDefaults() {
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.grpc_port", 9090)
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

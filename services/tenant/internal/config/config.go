package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Kafka    KafkaConfig
	Metrics  MetricsConfig
	Tracing  TracingConfig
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
	Enabled              bool
	OTLPEndpoint         string
	SampleRate           float64
	EnableStdoutExporter bool
	ServiceName          string
	ServiceVersion       string
	Environment          string
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/tenant-service")
	viper.AutomaticEnv()
	// Without the replacer, DATABASE_HOST / REDIS_HOST env vars never bind
	// to database.host / redis.host and the service always dials localhost
	// (fatal in Docker, where the DB/Redis are sibling containers).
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

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.grpc_port", 9091)
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "bhukkad")
	viper.SetDefault("database.password", "bhukkad_pass")
	viper.SetDefault("database.database", "bhukkad")
	viper.SetDefault("database.ssl_mode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 100)
	viper.SetDefault("redis.cluster_enabled", false)
	viper.SetDefault("redis.cluster_nodes", "localhost:6380")
	viper.SetDefault("redis.tls_enabled", false)
	viper.SetDefault("redis.tls_ca_file", "")
	viper.SetDefault("redis.tls_cert_file", "")
	viper.SetDefault("redis.tls_key_file", "")
	viper.SetDefault("redis.tls_skip_verify", false)
	viper.SetDefault("jwt.access_token_ttl", "15m")
	viper.SetDefault("jwt.refresh_token_ttl", "168h")
	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.topic", "tenant-events")
	viper.SetDefault("kafka.group_id", "tenant-service")
	viper.SetDefault("metrics.enabled", true)
	viper.SetDefault("metrics.port", 9090)
	viper.SetDefault("metrics.path", "/metrics")
	viper.SetDefault("tracing.enabled", true)
	viper.SetDefault("tracing.sample_rate", 0.1)
	viper.SetDefault("tracing.enable_stdout_exporter", false)
	viper.SetDefault("tracing.service_name", "")
	viper.SetDefault("tracing.service_version", "1.0.0")
	viper.SetDefault("tracing.environment", "development")
}
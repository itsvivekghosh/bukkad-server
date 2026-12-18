package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
	"google.golang.org/grpc"
)

// LoggingConfig holds logging configuration.
type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
	Output string `mapstructure:"output"`
}

type Config struct {
	Server         ServerConfig
	Database       DatabaseConfig
	Redis          RedisConfig
	JWT            JWTConfig
	Vault          VaultConfig
	Kafka          KafkaConfig
	Metrics        MetricsConfig
	Tracing        TracingConfig
	Logging        LoggingConfig
	RateLimit      RateLimitConfig
	CircuitBreaker CircuitBreakerConfig
}

type ServerConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	GRPCPort        int           `mapstructure:"grpc_port"`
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

type JWTConfig struct {
	JWKSURL    string        `mapstructure:"jwks_url"`
	Issuer     string        `mapstructure:"issuer"`
	Audience   string        `mapstructure:"audience"`
	AccessTTL  time.Duration `mapstructure:"access_ttl"`
	RefreshTTL time.Duration `mapstructure:"refresh_ttl"`
	PrivateKey string        `mapstructure:"private_key"`
	KeyID      string        `mapstructure:"key_id"`
}

type VaultConfig struct {
	Address   string `mapstructure:"address"`
	RoleID    string `mapstructure:"role_id"`
	SecretID  string `mapstructure:"secret_id"`
	MountPath string `mapstructure:"mount_path"`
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

// GRPCClientConfig holds gRPC client configuration for inter-service communication
type GRPCClientConfig struct {
	Services           map[string]ServiceEndpointConfig `mapstructure:"services"`
	DefaultDialOptions []grpc.DialOption                `mapstructure:"-"`
}

// ServiceEndpointConfig holds configuration for a service endpoint
type ServiceEndpointConfig struct {
	Target              string        `mapstructure:"target"`
	MaxConns            int           `mapstructure:"max_conns"`
	MinConns            int           `mapstructure:"min_conns"`
	HealthCheckInterval time.Duration `mapstructure:"health_check_interval"`
	IdleTimeout         time.Duration `mapstructure:"idle_timeout"`
	UsePool             bool          `mapstructure:"use_pool"`
}

func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("/etc/app")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	setDefaults(v)

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Override with environment variables
	overrideFromEnv(&cfg)

	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.port", 8080)
	v.SetDefault("server.grpc_port", 9090)
	v.SetDefault("server.read_timeout", "30s")
	v.SetDefault("server.write_timeout", "30s")
	v.SetDefault("server.idle_timeout", "120s")
	v.SetDefault("server.shutdown_timeout", "10s")

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.password", "postgres")
	v.SetDefault("database.database", "bhukkad")
	v.SetDefault("database.ssl_mode", "disable")
	v.SetDefault("database.max_conns", 100)
	v.SetDefault("database.min_conns", 25)
	v.SetDefault("database.max_conn_lifetime", "30m")
	v.SetDefault("database.max_conn_idle_time", "5m")
	v.SetDefault("database.health_check_period", "1m")
	v.SetDefault("database.prepare_threshold", 0)

	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.pool_size", 100)
	v.SetDefault("redis.cluster_enabled", false)
	v.SetDefault("redis.cluster_nodes", "localhost:6380")
	v.SetDefault("redis.tls_enabled", false)
	v.SetDefault("redis.tls_ca_file", "")
	v.SetDefault("redis.tls_cert_file", "")
	v.SetDefault("redis.tls_key_file", "")
	v.SetDefault("redis.tls_skip_verify", false)

	v.SetDefault("jwt.jwks_url", "")
	v.SetDefault("jwt.issuer", "bhukkad-auth")
	v.SetDefault("jwt.audience", "bhukkad-api")
	v.SetDefault("jwt.access_ttl", "15m")
	v.SetDefault("jwt.refresh_ttl", "168h")

	v.SetDefault("vault.address", "")
	v.SetDefault("vault.role_id", "")
	v.SetDefault("vault.secret_id", "")
	v.SetDefault("vault.mount_path", "secret")

	v.SetDefault("kafka.brokers", []string{"localhost:9092"})
	v.SetDefault("kafka.topic", "bhukkad")
	v.SetDefault("kafka.group_id", "bhukkad")

	v.SetDefault("metrics.enabled", true)
	v.SetDefault("metrics.port", 9090)
	v.SetDefault("metrics.path", "/metrics")

	v.SetDefault("tracing.enabled", true)
	v.SetDefault("tracing.sample_rate", 0.1)
	v.SetDefault("tracing.enable_stdout_exporter", false)
	v.SetDefault("tracing.service_name", "")
	v.SetDefault("tracing.service_version", "1.0.0")
	v.SetDefault("tracing.environment", "development")

	v.SetDefault("ratelimit.enabled", true)
	v.SetDefault("ratelimit.requests_per_second", 100)
	v.SetDefault("ratelimit.burst", 200)
	v.SetDefault("ratelimit.window", "60s")
	v.SetDefault("ratelimit.key_prefix", "ratelimit")

	v.SetDefault("circuitbreaker.enabled", true)
	v.SetDefault("circuitbreaker.max_requests", 3)
	v.SetDefault("circuitbreaker.interval", "10s")
	v.SetDefault("circuitbreaker.timeout", "30s")
	v.SetDefault("circuitbreaker.failure_ratio", 0.5)
	v.SetDefault("circuitbreaker.min_requests", 10)

	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")
	v.SetDefault("logging.output", "stdout")
}

func overrideFromEnv(cfg *Config) {
	if host := os.Getenv("DB_HOST"); host != "" {
		cfg.Database.Host = host
	}
	if port := os.Getenv("DB_PORT"); port != "" {
		fmt.Sscanf(port, "%d", &cfg.Database.Port)
	}
	if user := os.Getenv("DB_USER"); user != "" {
		cfg.Database.User = user
	}
	if password := os.Getenv("DB_PASSWORD"); password != "" {
		cfg.Database.Password = password
	}
	if db := os.Getenv("DB_NAME"); db != "" {
		cfg.Database.Database = db
	}

	if host := os.Getenv("REDIS_HOST"); host != "" {
		cfg.Redis.Host = host
	}
	if port := os.Getenv("REDIS_PORT"); port != "" {
		fmt.Sscanf(port, "%d", &cfg.Redis.Port)
	}
	if password := os.Getenv("REDIS_PASSWORD"); password != "" {
		cfg.Redis.Password = password
	}
	if clusterEnabled := os.Getenv("REDIS_CLUSTER_ENABLED"); clusterEnabled != "" {
		cfg.Redis.ClusterEnabled = clusterEnabled == "true"
	}
	if clusterNodes := os.Getenv("REDIS_CLUSTER_NODES"); clusterNodes != "" {
		cfg.Redis.ClusterNodes = clusterNodes
	}
	if tlsEnabled := os.Getenv("REDIS_TLS_ENABLED"); tlsEnabled != "" {
		cfg.Redis.TLSEnabled = tlsEnabled == "true"
	}
	if tlsCAFile := os.Getenv("REDIS_TLS_CA_FILE"); tlsCAFile != "" {
		cfg.Redis.TLSCAFile = tlsCAFile
	}
	if tlsCertFile := os.Getenv("REDIS_TLS_CERT_FILE"); tlsCertFile != "" {
		cfg.Redis.TLSCertFile = tlsCertFile
	}
	if tlsKeyFile := os.Getenv("REDIS_TLS_KEY_FILE"); tlsKeyFile != "" {
		cfg.Redis.TLSKeyFile = tlsKeyFile
	}
	if sentinelAddrs := os.Getenv("REDIS_SENTINEL_ADDRS"); sentinelAddrs != "" {
		cfg.Redis.SentinelAddrs = strings.Split(sentinelAddrs, ",")
		for i := range cfg.Redis.SentinelAddrs {
			cfg.Redis.SentinelAddrs[i] = strings.TrimSpace(cfg.Redis.SentinelAddrs[i])
		}
	}
	if sentinelMaster := os.Getenv("REDIS_SENTINEL_MASTER"); sentinelMaster != "" {
		cfg.Redis.SentinelMaster = sentinelMaster
	}
	if tlsSkipVerify := os.Getenv("REDIS_TLS_SKIP_VERIFY"); tlsSkipVerify != "" {
		cfg.Redis.TLSSkipVerify = tlsSkipVerify == "true"
	}

	if url := os.Getenv("JWKS_URL"); url != "" {
		cfg.JWT.JWKSURL = url
	}
	if issuer := os.Getenv("JWT_ISSUER"); issuer != "" {
		cfg.JWT.Issuer = issuer
	}
	if audience := os.Getenv("JWT_AUDIENCE"); audience != "" {
		cfg.JWT.Audience = audience
	}

	if addr := os.Getenv("VAULT_ADDR"); addr != "" {
		cfg.Vault.Address = addr
	}
	if roleID := os.Getenv("VAULT_ROLE_ID"); roleID != "" {
		cfg.Vault.RoleID = roleID
	}
	if secretID := os.Getenv("VAULT_SECRET_ID"); secretID != "" {
		cfg.Vault.SecretID = secretID
	}

	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		cfg.Kafka.Brokers = strings.Split(brokers, ",")
	}

	if endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"); endpoint != "" {
		cfg.Tracing.OTLPEndpoint = endpoint
	} else if endpoint := os.Getenv("OTEL_ENDPOINT"); endpoint != "" {
		cfg.Tracing.OTLPEndpoint = endpoint
	}

	if serviceName := os.Getenv("OTEL_SERVICE_NAME"); serviceName != "" {
		cfg.Tracing.ServiceName = serviceName
	}
	if serviceVersion := os.Getenv("OTEL_SERVICE_VERSION"); serviceVersion != "" {
		cfg.Tracing.ServiceVersion = serviceVersion
	}
	if environment := os.Getenv("OTEL_ENVIRONMENT"); environment != "" {
		cfg.Tracing.Environment = environment
	}
	if sampleRate := os.Getenv("OTEL_SAMPLE_RATE"); sampleRate != "" {
		fmt.Sscanf(sampleRate, "%f", &cfg.Tracing.SampleRate)
	}
	if stdoutExporter := os.Getenv("OTEL_STDOUT_EXPORTER"); stdoutExporter != "" {
		cfg.Tracing.EnableStdoutExporter = stdoutExporter == "true"
	}

	if enabled := os.Getenv("RATE_LIMIT_ENABLED"); enabled != "" {
		cfg.RateLimit.Enabled = enabled == "true"
	}
	if rps := os.Getenv("RATE_LIMIT_RPS"); rps != "" {
		fmt.Sscanf(rps, "%d", &cfg.RateLimit.RequestsPerSecond)
	}
	if burst := os.Getenv("RATE_LIMIT_BURST"); burst != "" {
		fmt.Sscanf(burst, "%d", &cfg.RateLimit.Burst)
	}
	if window := os.Getenv("RATE_LIMIT_WINDOW"); window != "" {
		if d, err := time.ParseDuration(window); err == nil {
			cfg.RateLimit.Window = d
		}
	}
	if prefix := os.Getenv("RATE_LIMIT_KEY_PREFIX"); prefix != "" {
		cfg.RateLimit.KeyPrefix = prefix
	}

	if enabled := os.Getenv("CB_ENABLED"); enabled != "" {
		cfg.CircuitBreaker.Enabled = enabled == "true"
	}
	if maxRequests := os.Getenv("CB_MAX_REQUESTS"); maxRequests != "" {
		fmt.Sscanf(maxRequests, "%d", &cfg.CircuitBreaker.MaxRequests)
	}
	if interval := os.Getenv("CB_INTERVAL"); interval != "" {
		if d, err := time.ParseDuration(interval); err == nil {
			cfg.CircuitBreaker.Interval = d
		}
	}
	if timeout := os.Getenv("CB_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cfg.CircuitBreaker.Timeout = d
		}
	}
	if failureRatio := os.Getenv("CB_FAILURE_RATIO"); failureRatio != "" {
		fmt.Sscanf(failureRatio, "%f", &cfg.CircuitBreaker.FailureRatio)
	}
	if minRequests := os.Getenv("CB_MIN_REQUESTS"); minRequests != "" {
		fmt.Sscanf(minRequests, "%d", &cfg.CircuitBreaker.MinRequests)
	}
}

func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}

// GetEnv gets an environment variable with a fallback
func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func GetDatabaseDSN(cfg DatabaseConfig) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.SSLMode)
}

// LoadInto loads configuration into an existing struct
func LoadInto(configPath string, target interface{}) error {
	v := viper.New()
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("/etc/app")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if configPath != "" {
		v.SetConfigFile(configPath)
		if err := v.ReadInConfig(); err != nil {
			if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
				return err
			}
		}
	} else {
		v.SetConfigName("config")
		if err := v.ReadInConfig(); err != nil {
			if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
				return err
			}
		}
	}

	return v.Unmarshal(target)
}

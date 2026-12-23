package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Kafka    KafkaConfig
	JWT      JWTConfig
	Tracing  TracingConfig
	LogLevel string `mapstructure:"log_level"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"sslmode"`
	MaxConns        int32         `mapstructure:"max_conns"`
	MinConns        int32         `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	MigrationPath   string        `mapstructure:"migration_path"`
	ReadReplicaDSNs []string      `mapstructure:"read_replica_dsns"`
	ReadReplicaWeight []int      `mapstructure:"read_replica_weight"`
	ReadMaxConns    int32         `mapstructure:"read_max_conns"`
	ReadMinConns    int32         `mapstructure:"read_min_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	Topic   string   `mapstructure:"topic"`
}

type JWTConfig struct {
	JWKSURL  string `mapstructure:"jwks_url"`
	Issuer   string `mapstructure:"issuer"`
	Audience string `mapstructure:"audience"`
}

type TracingConfig struct {
	ServiceName          string  `mapstructure:"service_name"`
	ServiceVersion       string  `mapstructure:"service_version"`
	Environment          string  `mapstructure:"environment"`
	OTLPEndpoint         string  `mapstructure:"otlp_endpoint"`
	SampleRate           float64 `mapstructure:"sample_rate"`
	EnableStdoutExporter bool    `mapstructure:"enable_stdout_exporter"`
}

func LoadPlatformConfig() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("/etc/commerce-go")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "app")
	v.SetDefault("database.name", "commerce")
	v.SetDefault("database.sslmode", "require")
	v.SetDefault("database.max_conns", 50)
	v.SetDefault("database.min_conns", 10)
	v.SetDefault("database.max_conn_lifetime", "1h")
	v.SetDefault("database.migration_path", "migrations")
	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.db", 0)
	v.SetDefault("kafka.brokers", []string{"localhost:9092"})
	v.SetDefault("kafka.topic", "commerce-events")
	v.SetDefault("jwt.jwks_url", "http://localhost:8080/.well-known/jwks.json")
	v.SetDefault("jwt.issuer", "bhukkad-auth")
	v.SetDefault("jwt.audience", "bhukkad-api")
	v.SetDefault("log_level", "info")
	v.SetDefault("server.port", "8082")
	v.SetDefault("server.host", "0.0.0.0")

	// Explicitly bind environment variables to ensure they're picked up by unmarshal
	v.BindEnv("database.host", "DATABASE_HOST")
	v.BindEnv("database.port", "DATABASE_PORT")
	v.BindEnv("database.user", "DATABASE_USER")
	v.BindEnv("database.password", "DATABASE_PASSWORD")
	v.BindEnv("database.name", "DATABASE_NAME")
	v.BindEnv("database.sslmode", "DATABASE_SSLMODE")
	v.BindEnv("database.max_conns", "DATABASE_MAX_CONNS")
	v.BindEnv("database.min_conns", "DATABASE_MIN_CONNS")
	v.BindEnv("database.max_conn_lifetime", "DATABASE_MAX_CONN_LIFETIME")
	v.BindEnv("database.migration_path", "DATABASE_MIGRATION_PATH")
	v.BindEnv("server.port", "PORT")
	v.BindEnv("server.host", "HOST")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Override with environment variables as fallback
	overrideFromEnv(&cfg)

	return &cfg, nil
}

func overrideFromEnv(cfg *Config) {
	if host := os.Getenv("DATABASE_HOST"); host != "" {
		cfg.Database.Host = host
	}
	if port := os.Getenv("DATABASE_PORT"); port != "" {
		fmt.Sscanf(port, "%d", &cfg.Database.Port)
	}
	if user := os.Getenv("DATABASE_USER"); user != "" {
		cfg.Database.User = user
	}
	if password := os.Getenv("DATABASE_PASSWORD"); password != "" {
		cfg.Database.Password = password
	}
	if name := os.Getenv("DATABASE_NAME"); name != "" {
		cfg.Database.Name = name
	}
	if sslmode := os.Getenv("DATABASE_SSLMODE"); sslmode != "" {
		cfg.Database.SSLMode = sslmode
	}
}

func setDefaults() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "app")
	// No default password: DB_PASSWORD must be set via env var
	viper.SetDefault("database.name", "commerce")
	// Require TLS by default; override with DB_SSLMODE=disable only for local dev
	viper.SetDefault("database.sslmode", "require")
	viper.SetDefault("database.max_conns", 50)
	viper.SetDefault("database.min_conns", 10)
	viper.SetDefault("database.max_conn_lifetime", "1h")
	viper.SetDefault("database.migration_path", "migrations")
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	// No default password: REDIS_PASSWORD must be set via env var
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.topic", "commerce-events")
	viper.SetDefault("jwt.jwks_url", "http://localhost:8080/.well-known/jwks.json")
	viper.SetDefault("jwt.issuer", "bhukkad-auth")
	viper.SetDefault("jwt.audience", "bhukkad-api")
	viper.SetDefault("log_level", "info")
}

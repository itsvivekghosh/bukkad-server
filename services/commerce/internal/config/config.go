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
	// Read replicas
	ReadReplicaDSNs   []string `mapstructure:"read_replica_dsns"`
	ReadReplicaWeight []int    `mapstructure:"read_replica_weight"`
	ReadMaxConns      int32    `mapstructure:"read_max_conns"`
	ReadMinConns      int32    `mapstructure:"read_min_conns"`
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

	// Set defaults
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "app")
	v.SetDefault("database.password", "app_pass")
	v.SetDefault("database.name", "commerce")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.max_conns", 500)
	v.SetDefault("database.min_conns", 100)
	v.SetDefault("database.max_conn_lifetime", "1h")
	v.SetDefault("database.migration_path", "migrations")
	v.SetDefault("redis.host", "localhost")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.password", "")
	v.SetDefault("redis.db", 0)
	v.SetDefault("kafka.brokers", []string{"localhost:9092"})
	v.SetDefault("kafka.topic", "commerce-events")
	v.SetDefault("jwt.jwks_url", "http://localhost:8080/.well-known/jwks.json")
	v.SetDefault("jwt.issuer", "bhukkad-auth")
	v.SetDefault("jwt.audience", "bhukkad-api")
	v.SetDefault("tracing.service_name", "commerce-service")
	v.SetDefault("tracing.service_version", "1.0.0")
	v.SetDefault("tracing.environment", "development")
	v.SetDefault("tracing.otlp_endpoint", "")
	v.SetDefault("tracing.sample_rate", 0.1)
	v.SetDefault("tracing.enable_stdout_exporter", false)
	v.SetDefault("log_level", "info")

	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "app")
	viper.SetDefault("database.password", "app_pass")
	viper.SetDefault("database.name", "commerce")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_conns", 500)
	viper.SetDefault("database.min_conns", 100)
	viper.SetDefault("database.max_conn_lifetime", "1h")
	viper.SetDefault("database.migration_path", "migrations")
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.topic", "commerce-events")
	viper.SetDefault("jwt.jwks_url", "http://localhost:8080/.well-known/jwks.json")
	viper.SetDefault("jwt.issuer", "bhukkad-auth")
	viper.SetDefault("jwt.audience", "bhukkad-api")
	viper.SetDefault("log_level", "info")
}
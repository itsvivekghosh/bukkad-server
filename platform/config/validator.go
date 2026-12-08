package config

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	ErrInvalidConfig = errors.New("invalid configuration")
)

type Validator struct {
	validators []func(*Config) error
}

func NewValidator() *Validator {
	return &Validator{
		validators: []func(*Config) error{
			validateServer,
			validateDatabase,
			validateRedis,
			validateJWT,
			validateKafka,
			validateMetrics,
			validateTracing,
		},
	}
}

func (v *Validator) Validate(cfg *Config) error {
	for _, validator := range v.validators {
		if err := validator(cfg); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidConfig, err)
		}
	}
	return nil
}

func validateServer(cfg *Config) error {
	if cfg.Server.Host == "" {
		return errors.New("server host is required")
	}
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return errors.New("server port must be between 1 and 65535")
	}
	if cfg.Server.GRPCPort <= 0 || cfg.Server.GRPCPort > 65535 {
		return errors.New("server grpc_port must be between 1 and 65535")
	}
	if cfg.Server.Port == cfg.Server.GRPCPort {
		return errors.New("server port and grpc_port must be different")
	}
	if cfg.Server.ReadTimeout <= 0 {
		return errors.New("server read_timeout must be positive")
	}
	if cfg.Server.WriteTimeout <= 0 {
		return errors.New("server write_timeout must be positive")
	}
	if cfg.Server.IdleTimeout <= 0 {
		return errors.New("server idle_timeout must be positive")
	}
	if cfg.Server.ShutdownTimeout <= 0 {
		return errors.New("server shutdown_timeout must be positive")
	}
	return nil
}

func validateDatabase(cfg *Config) error {
	if cfg.Database.Host == "" {
		return errors.New("database host is required")
	}
	if cfg.Database.Port <= 0 || cfg.Database.Port > 65535 {
		return errors.New("database port must be between 1 and 65535")
	}
	if cfg.Database.User == "" {
		return errors.New("database user is required")
	}
	if cfg.Database.Database == "" {
		return errors.New("database name is required")
	}
	if cfg.Database.SSLMode != "disable" && cfg.Database.SSLMode != "require" && cfg.Database.SSLMode != "verify-ca" && cfg.Database.SSLMode != "verify-full" {
		return errors.New("database ssl_mode must be one of: disable, require, verify-ca, verify-full")
	}
	if cfg.Database.MaxConns <= 0 {
		return errors.New("database max_conns must be positive")
	}
	if cfg.Database.MinConns < 0 {
		return errors.New("database min_conns must be non-negative")
	}
	if cfg.Database.MinConns > cfg.Database.MaxConns {
		return errors.New("database min_conns cannot exceed max_conns")
	}
	if cfg.Database.MaxConnLifetime <= 0 {
		return errors.New("database max_conn_lifetime must be positive")
	}
	if cfg.Database.MaxConnIdleTime <= 0 {
		return errors.New("database max_conn_idle_time must be positive")
	}
	if cfg.Database.HealthCheckPeriod <= 0 {
		return errors.New("database health_check_period must be positive")
	}
	return nil
}

func validateRedis(cfg *Config) error {
	if cfg.Redis.Host == "" {
		return errors.New("redis host is required")
	}
	if cfg.Redis.Port <= 0 || cfg.Redis.Port > 65535 {
		return errors.New("redis port must be between 1 and 65535")
	}
	if cfg.Redis.DB < 0 || cfg.Redis.DB > 15 {
		return errors.New("redis db must be between 0 and 15")
	}
	if cfg.Redis.PoolSize <= 0 {
		return errors.New("redis pool_size must be positive")
	}
	return nil
}

func validateJWT(cfg *Config) error {
	if cfg.JWT.Issuer == "" {
		return errors.New("jwt issuer is required")
	}
	if cfg.JWT.Audience == "" {
		return errors.New("jwt audience is required")
	}
	if cfg.JWT.AccessTTL <= 0 {
		return errors.New("jwt access_ttl must be positive")
	}
	if cfg.JWT.RefreshTTL <= 0 {
		return errors.New("jwt refresh_ttl must be positive")
	}
	if cfg.JWT.AccessTTL >= cfg.JWT.RefreshTTL {
		return errors.New("jwt access_ttl must be less than refresh_ttl")
	}
	return nil
}

func validateKafka(cfg *Config) error {
	if len(cfg.Kafka.Brokers) == 0 {
		return errors.New("kafka brokers list cannot be empty")
	}
	for _, broker := range cfg.Kafka.Brokers {
		parsed, err := url.Parse("tcp://" + broker)
		if err != nil {
			return fmt.Errorf("invalid kafka broker address: %s", broker)
		}
		// Check that broker has a port
		if parsed.Port() == "" {
			return fmt.Errorf("kafka broker must include port: %s", broker)
		}
	}
	if cfg.Kafka.Topic == "" {
		return errors.New("kafka topic is required")
	}
	if cfg.Kafka.GroupID == "" {
		return errors.New("kafka group_id is required")
	}
	return nil
}

func validateMetrics(cfg *Config) error {
	if cfg.Metrics.Enabled {
		if cfg.Metrics.Port <= 0 || cfg.Metrics.Port > 65535 {
			return errors.New("metrics port must be between 1 and 65535")
		}
		if cfg.Metrics.Path == "" {
			return errors.New("metrics path is required")
		}
		if !strings.HasPrefix(cfg.Metrics.Path, "/") {
			return errors.New("metrics path must start with /")
		}
	}
	return nil
}

func validateTracing(cfg *Config) error {
	if cfg.Tracing.Enabled {
		if cfg.Tracing.OTLPEndpoint != "" {
			if _, err := url.Parse(cfg.Tracing.OTLPEndpoint); err != nil {
				return fmt.Errorf("invalid tracing otlp_endpoint: %v", err)
			}
		}
		if cfg.Tracing.SampleRate < 0 || cfg.Tracing.SampleRate > 1 {
			return errors.New("tracing sample_rate must be between 0 and 1")
		}
	}
	return nil
}

var (
	envVarRegex = regexp.MustCompile(`^\$\{([A-Z_][A-Z0-9_]*)\}$`)
)

func ValidateEnvVars() error {
	// Check for required environment variables
	requiredEnvVars := []string{
		"DB_HOST",
		"DB_USER",
		"DB_PASSWORD",
		"DB_NAME",
		"REDIS_HOST",
		"JWT_ISSUER",
		"JWT_AUDIENCE",
	}

	for _, envVar := range requiredEnvVars {
		if value := getEnv(envVar); value == "" {
			return fmt.Errorf("required environment variable %s is not set", envVar)
		}
	}
	return nil
}

func getEnv(key string) string {
	return ""
}
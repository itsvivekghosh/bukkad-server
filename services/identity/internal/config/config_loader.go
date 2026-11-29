package config

import (
	"time"

	"com.bhukkad/platform-lib/config"
)

// IdentityConfig holds the main identity service configuration.
type IdentityConfig struct {
	Port              string        `mapstructure:"port" env:"IDENTITY_PORT"`
	ReadTimeout       time.Duration `mapstructure:"read-timeout" env:"IDENTITY_READ_TIMEOUT"`
	WriteTimeout      time.Duration `mapstructure:"write-timeout" env:"IDENTITY_WRITE_TIMEOUT"`
	IdleTimeout       time.Duration `mapstructure:"idle-timeout" env:"IDENTITY_IDLE_TIMEOUT"`
	DATABASE_URL      string        `mapstructure:"database-url" env:"DATABASE_URL"`
	REDIS_URL         string        `mapstructure:"redis-url" env:"REDIS_URL"`
	JWT_SECRET        string        `mapstructure:"jwt-secret" env:"JWT_SECRET"`
	JWT_ISSUER        string        `mapstructure:"jwt-issuer" env:"JWT_ISSUER"`
	JWT_AUDIENCE      string        `mapstructure:"jwt-audience" env:"JWT_AUDIENCE"`
	AccessTTLMinutes  int           `mapstructure:"access-ttl-minutes" env:"ACCESS_TTL_MINUTES"`
	RefreshTTLDays    int           `mapstructure:"refresh-ttl-days" env:"REFRESH_TTL_DAYS"`
	KAFKA_BROKERS     []string      `mapstructure:"kafka-brokers" env:"KAFKA_BROKERS"`
	OUTBOX_ENABLED    bool          `mapstructure:"outbox-enabled" env:"OUTBOX_ENABLED"`
}

func NewIdentityConfig() *IdentityConfig {
	return &IdentityConfig{
		Port:            "8080",
		ReadTimeout:     30 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     120 * time.Second,
		DATABASE_URL:    "postgres://bhukkad:bhukkad@localhost:5432/identity?sslmode=disable",
		REDIS_URL:       "redis://localhost:6379",
		JWT_SECRET:      "",
		JWT_ISSUER:      "bhukkad-identity",
		JWT_AUDIENCE:    "bhukkad-api",
		AccessTTLMinutes: 15,
		RefreshTTLDays:  30,
		KAFKA_BROKERS:   []string{"localhost:9092"},
		OUTBOX_ENABLED:  true,
	}
}

// Load loads identity config from YAML file (optional) and env vars.
func Load(filePath string) (*IdentityConfig, error) {
	cfg := NewIdentityConfig()
	if err := config.Load(filePath, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string) *IdentityConfig {
	cfg, err := Load(filePath)
	if err != nil {
		panic(err)
	}
	return cfg
}

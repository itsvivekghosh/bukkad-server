package config

import (
	"time"

	"com.bhukkad/platform-lib/config"
)

// AdminConfig holds the main admin service configuration.
type AdminConfig struct {
	Port            string        `mapstructure:"port" env:"ADMIN_PORT"`
	ReadTimeout     time.Duration `mapstructure:"read-timeout" env:"ADMIN_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"write-timeout" env:"ADMIN_WRITE_TIMEOUT"`
	IdleTimeout     time.Duration `mapstructure:"idle-timeout" env:"ADMIN_IDLE_TIMEOUT"`
	DATABASE_URL    string        `mapstructure:"database-url" env:"DATABASE_URL"`
	REDIS_URL       string        `mapstructure:"redis-url" env:"REDIS_URL"`
	KAFKA_BROKERS   []string      `mapstructure:"kafka-brokers" env:"KAFKA_BROKERS"`
	OUTBOX_ENABLED  bool          `mapstructure:"outbox-enabled" env:"OUTBOX_ENABLED"`
}

func NewAdminConfig() *AdminConfig {
	return &AdminConfig{
		Port:            "8084",
		ReadTimeout:     30 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     120 * time.Second,
		DATABASE_URL:    "postgres://bhukkad:bhukkad@localhost:5432/admin?sslmode=disable",
		REDIS_URL:       "redis://localhost:6379",
		KAFKA_BROKERS:   []string{"localhost:9092"},
		OUTBOX_ENABLED:  true,
	}
}

// Load loads admin config from YAML file (optional) and env vars.
func Load(filePath string) (*AdminConfig, error) {
	cfg := NewAdminConfig()
	if err := config.Load(filePath, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string) *AdminConfig {
	cfg, err := Load(filePath)
	if err != nil {
		panic(err)
	}
	return cfg
}

package config

import (
	"time"

	"com.bhukkad/platform-lib/config"
)

// EngagementConfig holds the main engagement service configuration.
type EngagementConfig struct {
	Port            string        `mapstructure:"port" env:"ENGAGEMENT_PORT"`
	ReadTimeout     time.Duration `mapstructure:"read-timeout" env:"ENGAGEMENT_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"write-timeout" env:"ENGAGEMENT_WRITE_TIMEOUT"`
	IdleTimeout     time.Duration `mapstructure:"idle-timeout" env:"ENGAGEMENT_IDLE_TIMEOUT"`
	DATABASE_URL    string        `mapstructure:"database-url" env:"DATABASE_URL"`
	REDIS_URL       string        `mapstructure:"redis-url" env:"REDIS_URL"`
	KAFKA_BROKERS   []string      `mapstructure:"kafka-brokers" env:"KAFKA_BROKERS"`
	OUTBOX_ENABLED  bool          `mapstructure:"outbox-enabled" env:"OUTBOX_ENABLED"`
}

func NewEngagementConfig() *EngagementConfig {
	return &EngagementConfig{
		Port:            "8083",
		ReadTimeout:     30 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     120 * time.Second,
		DATABASE_URL:    "postgres://bhukkad:bhukkad@localhost:5432/engagement?sslmode=disable",
		REDIS_URL:       "redis://localhost:6379",
		KAFKA_BROKERS:   []string{"localhost:9092"},
		OUTBOX_ENABLED:  true,
	}
}

// Load loads engagement config from YAML file (optional) and env vars.
func Load(filePath string) (*EngagementConfig, error) {
	cfg := NewEngagementConfig()
	if err := config.Load(filePath, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string) *EngagementConfig {
	cfg, err := Load(filePath)
	if err != nil {
		panic(err)
	}
	return cfg
}

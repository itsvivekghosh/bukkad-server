package config

import (
	"time"

	"github.com/bhukkad/platform/config"
)

// CommerceConfig holds the main commerce service configuration.
type CommerceConfig struct {
	Port            string        `mapstructure:"port" env:"COMMERCE_PORT"`
	ReadTimeout     time.Duration `mapstructure:"read-timeout" env:"COMMERCE_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"write-timeout" env:"COMMERCE_WRITE_TIMEOUT"`
	IdleTimeout     time.Duration `mapstructure:"idle-timeout" env:"COMMERCE_IDLE_TIMEOUT"`
	DATABASE_URL    string        `mapstructure:"database-url" env:"DATABASE_URL"`
	REDIS_URL       string        `mapstructure:"redis-url" env:"REDIS_URL"`
	KAFKA_BROKERS   []string      `mapstructure:"kafka-brokers" env:"KAFKA_BROKERS"`
	RAZORPAY_KEY    string        `mapstructure:"razorpay-key" env:"RAZORPAY_KEY"`
	RAZORPAY_SECRET string        `mapstructure:"razorpay-secret" env:"RAZORPAY_SECRET"`
	OUTBOX_ENABLED  bool          `mapstructure:"outbox-enabled" env:"OUTBOX_ENABLED"`
}

func NewCommerceConfig() *CommerceConfig {
	return &CommerceConfig{
		Port:            "8082",
		ReadTimeout:     30 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     120 * time.Second,
		DATABASE_URL:    "postgres://bhukkad:bhukkad@localhost:5432/commerce?sslmode=disable",
		REDIS_URL:       "redis://localhost:6379",
		KAFKA_BROKERS:   []string{"localhost:9092"},
		OUTBOX_ENABLED:  true,
	}
}

// Load loads commerce config from YAML file (optional) and env vars.
func Load(filePath string) (*CommerceConfig, error) {
	cfg := NewCommerceConfig()
	if err := config.LoadInto(filePath, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string) *CommerceConfig {
	cfg, err := Load(filePath)
	if err != nil {
		panic(err)
	}
	return cfg
}

package config

import (
	"time"

	"com.bhukkad/platform-lib/config"
)

// CatalogConfig holds the main catalog service configuration.
type CatalogConfig struct {
	Port            string        `mapstructure:"port" env:"CATALOG_PORT"`
	ReadTimeout     time.Duration `mapstructure:"read-timeout" env:"CATALOG_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"write-timeout" env:"CATALOG_WRITE_TIMEOUT"`
	IdleTimeout     time.Duration `mapstructure:"idle-timeout" env:"CATALOG_IDLE_TIMEOUT"`
	DATABASE_URL    string        `mapstructure:"database-url" env:"DATABASE_URL"`
	REDIS_URL       string        `mapstructure:"redis-url" env:"REDIS_URL"`
	ELASTICSEARCH_URL string     `mapstructure:"elasticsearch-url" env:"ELASTICSEARCH_URL"`
	KAFKA_BROKERS   []string      `mapstructure:"kafka-brokers" env:"KAFKA_BROKERS"`
	OUTBOX_ENABLED  bool          `mapstructure:"outbox-enabled" env:"OUTBOX_ENABLED"`
}

func NewCatalogConfig() *CatalogConfig {
	return &CatalogConfig{
		Port:                "8081",
		ReadTimeout:         30 * time.Second,
		WriteTimeout:        30 * time.Second,
		IdleTimeout:         120 * time.Second,
		DATABASE_URL:        "postgres://bhukkad:bhukkad@localhost:5432/catalog?sslmode=disable",
		REDIS_URL:           "redis://localhost:6379",
		ELASTICSEARCH_URL:   "http://localhost:9200",
		KAFKA_BROKERS:       []string{"localhost:9092"},
		OUTBOX_ENABLED:      true,
	}
}

// Load loads catalog config from YAML file (optional) and env vars.
func Load(filePath string) (*CatalogConfig, error) {
	cfg := NewCatalogConfig()
	if err := config.Load(filePath, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// MustLoad loads config or panics.
func MustLoad(filePath string) *CatalogConfig {
	cfg, err := Load(filePath)
	if err != nil {
		panic(err)
	}
	return cfg
}

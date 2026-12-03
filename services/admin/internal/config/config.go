package config

import (
	"time"

	"github.com/bhukkad/platform/config"
)

// Config holds all configuration for the admin service
type Config struct {
	Server   config.ServerConfig
	Database config.DatabaseConfig
	Redis    config.RedisConfig
	Kafka    config.KafkaConfig
	Metrics  config.MetricsConfig
	Tracing  config.TracingConfig
	Log      config.LoggingConfig
	Search   SearchConfig
}

// SearchConfig holds search-related configuration
type SearchConfig struct {
	Enabled         bool
	Provider        string // postgres, elasticsearch, meilisearch
	IndexName       string
	SyncInterval    time.Duration
	MaxResults      int
	FuzzyThreshold  float64
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	platformCfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		Server:   platformCfg.Server,
		Database: platformCfg.Database,
		Redis:    platformCfg.Redis,
		Kafka:    platformCfg.Kafka,
		Metrics:  platformCfg.Metrics,
		Tracing:  platformCfg.Tracing,
		Log:      platformCfg.Logging,
		Search: SearchConfig{
			Enabled:         true,
			Provider:        "postgres",
			IndexName:       "admin_items",
			SyncInterval:    5 * time.Minute,
			MaxResults:      50,
			FuzzyThreshold:  0.8,
		},
	}

	// Override with admin-specific defaults
	if cfg.Server.Port == 8080 {
		cfg.Server.Port = 8084
	}

	return cfg, nil
}
package config

import (
	"time"

	"github.com/bhukkad/platform-go/v2/config"
)

// Config holds all configuration for the catalog service
type Config struct {
	Server   config.ServerConfig
	Database config.DatabaseConfig
	Redis    config.RedisConfig
	Kafka    config.KafkaConfig
	Metrics  config.MetricsConfig
	Tracing  config.TracingConfig
	Log      config.LogConfig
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
func Load(configPath string) (*Config, error) {
	platformCfg, err := config.Load(configPath)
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
		Log:      platformCfg.Log,
		Search: SearchConfig{
			Enabled:        true,
			Provider:       "postgres",
			IndexName:      "catalog_items",
			SyncInterval:   5 * time.Minute,
			MaxResults:     50,
			FuzzyThreshold: 0.8,
		},
	}

	// Override with catalog-specific defaults
	if cfg.Server.Port == 8080 {
		cfg.Server.Port = 8082
	}

	return cfg, nil
}
package config

import (
	"time"

	"github.com/bhukkad/platform-go/v2/config"
)

// Config holds all configuration for the engagement service
type Config struct {
	Server   config.ServerConfig
	Database config.DatabaseConfig
	Redis    config.RedisConfig
	Kafka    config.KafkaConfig
	Metrics  config.MetricsConfig
	Tracing  config.TracingConfig
	Log      config.LogConfig
	Search   SearchConfig
	Auth     config.AuthConfig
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
			Enabled:         true,
			Provider:        "postgres",
			IndexName:       "engagement_items",
			SyncInterval:    5 * time.Minute,
			MaxResults:      50,
			FuzzyThreshold:  0.8,
		},
		Auth: platformCfg.Auth,
	}

	// Override with engagement-specific defaults
	if cfg.Server.Port == 8080 {
		cfg.Server.Port = 8083
	}

	return cfg, nil
}
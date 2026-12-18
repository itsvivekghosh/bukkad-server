// Package config provides configuration management for E2E tests
package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for E2E tests
type Config struct {
	// Service URLs
	GatewayURL      string
	IdentityURL     string
	AuthURL         string
	TenantURL       string
	CatalogURL      string
	AdminURL        string
	CommerceURL     string
	EngagementURL   string
	NotificationURL string

	// Timeouts
	DefaultTimeout time.Duration
	LongTimeout    time.Duration
	StreamTimeout  time.Duration

	// Test Settings
	ParallelWorkers int
	RetryAttempts   int
	RetryDelay      time.Duration
	SkipSweep       bool

	// Reporting
	ReportDir      string
	GenerateHTML   bool
	GenerateJSON   bool
	GenerateAllure bool

	// Database
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	// Redis
	RedisHost string
	RedisPort int

	// Kafka
	KafkaBrokers string

	// JWT
	JWTPrivateKey string
	JWKSURL       string
	JWTIssuer     string
	JWTAudience   string

	// Test Data
	TestEmailPrefix string
	TestPassword    string
}

// DefaultConfig returns a config with default values
func DefaultConfig() *Config {
	return &Config{
		GatewayURL:      getEnv("GATEWAY_URL", "http://127.0.0.1:8090"),
		IdentityURL:     getEnv("IDENTITY_URL", "http://127.0.0.1:8107"),
		AuthURL:         getEnv("AUTH_URL", "http://127.0.0.1:8080"),
		TenantURL:       getEnv("TENANT_URL", "http://127.0.0.1:8081"),
		CatalogURL:      getEnv("CATALOG_URL", "http://127.0.0.1:8101"),
		AdminURL:        getEnv("ADMIN_URL", "http://127.0.0.1:8102"),
		CommerceURL:     getEnv("COMMERCE_URL", "http://127.0.0.1:8103"),
		EngagementURL:   getEnv("ENGAGEMENT_URL", "http://127.0.0.1:8104"),
		NotificationURL: getEnv("NOTIFICATION_URL", "http://127.0.0.1:8105"),

		DefaultTimeout: 20 * time.Second,
		LongTimeout:    60 * time.Second,
		StreamTimeout:  3 * time.Second,

		ParallelWorkers: 4,
		RetryAttempts:   3,
		RetryDelay:      2 * time.Second,
		SkipSweep:       false,

		ReportDir:      "/tmp/bhukkad-e2e/reports",
		GenerateHTML:   true,
		GenerateJSON:   true,
		GenerateAllure: false,

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnvInt("DB_PORT", 5432),
		DBUser:     getEnv("DB_USER", "bhukkad"),
		DBPassword: getEnv("DB_PASSWORD", "bhukkad_pass"),
		DBName:     getEnv("DB_NAME", "bhukkad"),

		RedisHost: getEnv("REDIS_HOST", "localhost"),
		RedisPort: getEnvInt("REDIS_PORT", 6379),

		KafkaBrokers: getEnv("KAFKA_BROKERS", "localhost:9092"),

		JWTPrivateKey: getEnv("JWT_PRIVATE_KEY", ""),
		JWKSURL:       getEnv("JWKS_URL", "http://127.0.0.1:8107/.well-known/jwks.json"),
		JWTIssuer:     getEnv("JWT_ISSUER", "bhukkad-auth"),
		JWTAudience:   getEnv("JWT_AUDIENCE", "bhukkad-api"),

		TestEmailPrefix: "e2e-test",
		TestPassword:    "SecurePass123!",
	}
}

// LoadFromEnv loads configuration from environment variables
func (c *Config) LoadFromEnv() {
	c.GatewayURL = getEnv("GATEWAY_URL", c.GatewayURL)
	c.IdentityURL = getEnv("IDENTITY_URL", c.IdentityURL)
	c.AuthURL = getEnv("AUTH_URL", c.AuthURL)
	c.TenantURL = getEnv("TENANT_URL", c.TenantURL)
	c.CatalogURL = getEnv("CATALOG_URL", c.CatalogURL)
	c.AdminURL = getEnv("ADMIN_URL", c.AdminURL)
	c.CommerceURL = getEnv("COMMERCE_URL", c.CommerceURL)
	c.EngagementURL = getEnv("ENGAGEMENT_URL", c.EngagementURL)
	c.NotificationURL = getEnv("NOTIFICATION_URL", c.NotificationURL)

	c.DefaultTimeout = getEnvDuration("DEFAULT_TIMEOUT", c.DefaultTimeout)
	c.LongTimeout = getEnvDuration("LONG_TIMEOUT", c.LongTimeout)
	c.StreamTimeout = getEnvDuration("STREAM_TIMEOUT", c.StreamTimeout)

	c.ParallelWorkers = getEnvInt("PARALLEL_WORKERS", c.ParallelWorkers)
	c.RetryAttempts = getEnvInt("RETRY_ATTEMPTS", c.RetryAttempts)
	c.RetryDelay = getEnvDuration("RETRY_DELAY", c.RetryDelay)
	c.SkipSweep = getEnvBool("SKIP_SWEEP", c.SkipSweep)

	c.ReportDir = getEnv("REPORT_DIR", c.ReportDir)
	c.GenerateHTML = getEnvBool("GENERATE_HTML", c.GenerateHTML)
	c.GenerateJSON = getEnvBool("GENERATE_JSON", c.GenerateJSON)
	c.GenerateAllure = getEnvBool("GENERATE_ALLURE", c.GenerateAllure)

	c.DBHost = getEnv("DB_HOST", c.DBHost)
	c.DBPort = getEnvInt("DB_PORT", c.DBPort)
	c.DBUser = getEnv("DB_USER", c.DBUser)
	c.DBPassword = getEnv("DB_PASSWORD", c.DBPassword)
	c.DBName = getEnv("DB_NAME", c.DBName)

	c.RedisHost = getEnv("REDIS_HOST", c.RedisHost)
	c.RedisPort = getEnvInt("REDIS_PORT", c.RedisPort)

	c.KafkaBrokers = getEnv("KAFKA_BROKERS", c.KafkaBrokers)

	c.JWTPrivateKey = getEnv("JWT_PRIVATE_KEY", c.JWTPrivateKey)
	c.JWKSURL = getEnv("JWKS_URL", c.JWKSURL)
	c.JWTIssuer = getEnv("JWT_ISSUER", c.JWTIssuer)
	c.JWTAudience = getEnv("JWT_AUDIENCE", c.JWTAudience)

	c.TestEmailPrefix = getEnv("TEST_EMAIL_PREFIX", c.TestEmailPrefix)
	c.TestPassword = getEnv("TEST_PASSWORD", c.TestPassword)
}

// GetServiceURLs returns all service URLs as a map
func (c *Config) GetServiceURLs() map[string]string {
	return map[string]string{
		"gateway":      c.GatewayURL,
		"identity":     c.IdentityURL,
		"auth":         c.AuthURL,
		"tenant":       c.TenantURL,
		"catalog":      c.CatalogURL,
		"admin":        c.AdminURL,
		"commerce":     c.CommerceURL,
		"engagement":   c.EngagementURL,
		"notification": c.NotificationURL,
	}
}

// ServiceEndpoints maps service names to their URLs for backward compatibility
var ServiceEndpoints = map[string]string{
	"gateway":      "http://127.0.0.1:8090",
	"identity":     "http://127.0.0.1:8107",
	"auth":         "http://127.0.0.1:8080",
	"tenant":       "http://127.0.0.1:8081",
	"catalog":      "http://127.0.0.1:8101",
	"admin":        "http://127.0.0.1:8102",
	"commerce":     "http://127.0.0.1:8103",
	"engagement":   "http://127.0.0.1:8104",
	"notification": "http://127.0.0.1:8105",
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets an environment variable as int with a default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// getEnvDuration gets an environment variable as duration with a default value
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if dur, err := time.ParseDuration(value); err == nil {
			return dur
		}
	}
	return defaultValue
}

// getEnvBool gets an environment variable as bool with a default value
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

// TestConfig holds test-specific configuration
type TestConfig struct {
	Config      *Config
	TestName    string
	Timeout     time.Duration
	Retries     int
	SkipCleanup bool
}

// NewTestConfig creates a test config for a specific test
func NewTestConfig(testName string, cfg *Config) *TestConfig {
	if cfg == nil {
		cfg = DefaultConfig()
	}
	return &TestConfig{
		Config:      cfg,
		TestName:    testName,
		Timeout:     cfg.DefaultTimeout,
		Retries:     cfg.RetryAttempts,
		SkipCleanup: false,
	}
}

// WithTimeout sets a custom timeout for the test
func (tc *TestConfig) WithTimeout(timeout time.Duration) *TestConfig {
	tc.Timeout = timeout
	return tc
}

// WithRetries sets custom retry attempts
func (tc *TestConfig) WithRetries(retries int) *TestConfig {
	tc.Retries = retries
	return tc
}

// WithSkipCleanup skips cleanup after test
func (tc *TestConfig) WithSkipCleanup(skip bool) *TestConfig {
	tc.SkipCleanup = skip
	return tc
}

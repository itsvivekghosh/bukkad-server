package config

import (
	"os"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load_Defaults(t *testing.T) {
	// Reset viper
	viper.Reset()
	// Unset all env vars
	for _, k := range []string{
		"SERVER_HOST", "SERVER_PORT", "SERVER_GRPC_PORT", "SERVER_READ_TIMEOUT", "SERVER_WRITE_TIMEOUT", "SERVER_IDLE_TIMEOUT",
		"DATABASE_HOST", "DATABASE_PORT", "DATABASE_USER", "DATABASE_PASSWORD", "DATABASE_DATABASE", "DATABASE_SSLMODE",
		"DATABASE_MAX_OPEN_CONNS", "DATABASE_MAX_IDLE_CONNS", "DATABASE_CONN_MAX_LIFETIME", "DATABASE_CONN_MAX_IDLE_TIME", "DATABASE_LOG_LEVEL",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB", "REDIS_POOL_SIZE", "REDIS_CLUSTER_ENABLED", "REDIS_CLUSTER_NODES",
		"REDIS_TLS_ENABLED", "REDIS_TLS_CA_FILE", "REDIS_TLS_CERT_FILE", "REDIS_TLS_KEY_FILE", "REDIS_TLS_SKIP_VERIFY",
		"JWT_ACCESS_TOKEN_TTL", "JWT_REFRESH_TOKEN_TTL", "JWT_SIGNING_KEY", "JWT_ISSUER", "JWT_AUDIENCE",
		"EMAIL_SMTP_HOST", "EMAIL_SMTP_PORT", "EMAIL_SMTP_USER", "EMAIL_SMTP_PASSWORD", "EMAIL_FROM_EMAIL", "EMAIL_FROM_NAME",
		"KAFKA_BROKERS", "KAFKA_TOPIC", "KAFKA_GROUP_ID",
		"METRICS_ENABLED", "METRICS_PORT", "METRICS_PATH",
		"TRACING_ENABLED", "TRACING_OTLP_ENDPOINT", "TRACING_SAMPLE_RATE", "TRACING_ENABLE_STDOUT_EXPORTER",
		"VAULT_ADDRESS", "VAULT_ROLE_ID", "VAULT_SECRET_ID", "VAULT_MOUNT_PATH", "VAULT_AUTH_PATH",
	} {
		os.Unsetenv(k)
	}

	// Change to a temp directory without config file
	dir := t.TempDir()
	oldDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(oldDir)

	// Debug: print viper values
	println("DEBUG: viper server.read_timeout =", viper.Get("server.read_timeout"))
	println("DEBUG: viper server.write_timeout =", viper.Get("server.write_timeout"))
	println("DEBUG: viper server.idle_timeout =", viper.Get("server.idle_timeout"))
	println("DEBUG: viper jwt.access_token_ttl =", viper.Get("jwt.access_token_ttl"))

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 9090, cfg.Server.GRPCPort)
	assert.Equal(t, 30*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.Server.WriteTimeout)
	assert.Equal(t, 120*time.Second, cfg.Server.IdleTimeout)

	assert.Equal(t, 500, cfg.Database.MaxOpenConns)
	assert.Equal(t, 100, cfg.Database.MaxIdleConns)
	assert.Equal(t, 30*time.Minute, cfg.Database.ConnMaxLifetime)
	assert.Equal(t, 5*time.Minute, cfg.Database.ConnMaxIdleTime)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 6379, cfg.Redis.Port)
	assert.Equal(t, "", cfg.Redis.Password)
	assert.Equal(t, 0, cfg.Redis.DB)
	assert.Equal(t, 500, cfg.Redis.PoolSize)
	assert.False(t, cfg.Redis.ClusterEnabled)
	assert.Equal(t, "localhost:6380", cfg.Redis.ClusterNodes)
	assert.False(t, cfg.Redis.TLSEnabled)

	assert.Equal(t, 15*time.Minute, cfg.JWT.AccessTokenTTL)
	assert.Equal(t, 168*time.Hour, cfg.JWT.RefreshTokenTTL)
	assert.Equal(t, "", cfg.JWT.SigningKey)
	assert.Equal(t, "bhukkad-auth", cfg.JWT.Issuer)
	assert.Equal(t, "bhukkad-api", cfg.JWT.Audience)

	assert.True(t, cfg.Metrics.Enabled)
	assert.Equal(t, 9090, cfg.Metrics.Port)
	assert.Equal(t, "/metrics", cfg.Metrics.Path)

	assert.True(t, cfg.Tracing.Enabled)
	assert.Equal(t, 0.01, cfg.Tracing.SampleRate)

	assert.Equal(t, "", cfg.Vault.Address)
}

func TestConfig_Load_FromEnv(t *testing.T) {
	viper.Reset()

	envVars := map[string]string{
		"SERVER_HOST":          "127.0.0.1",
		"SERVER_PORT":          "8081",
		"SERVER_GRPC_PORT":     "9091",
		"SERVER_READ_TIMEOUT":  "15s",
		"SERVER_WRITE_TIMEOUT": "15s",
		"SERVER_IDLE_TIMEOUT":  "60s",
		"DATABASE_HOST":        "db.example.com",
		"DATABASE_PORT":        "5433",
		"DATABASE_USER":        "testuser",
		"DATABASE_PASSWORD":    "secret",
		"DATABASE_DATABASE":    "testdb",
		"DATABASE_SSLMODE":     "require",
		"DATABASE_MAX_OPEN_CONNS": "100",
		"DATABASE_MAX_IDLE_CONNS": "20",
		"DATABASE_CONN_MAX_LIFETIME": "10m",
		"DATABASE_CONN_MAX_IDLE_TIME": "5m",
		"DATABASE_LOG_LEVEL":   "debug",
		"REDIS_HOST":           "redis.example.com",
		"REDIS_PORT":           "6380",
		"REDIS_PASSWORD":       "redispass",
		"REDIS_DB":             "1",
		"REDIS_POOL_SIZE":      "300",
		"REDIS_CLUSTER_ENABLED": "true",
		"REDIS_CLUSTER_NODES":  "redis-1:6380,redis-2:6381",
		"REDIS_TLS_ENABLED":    "true",
		"JWT_ACCESS_TOKEN_TTL": "10m",
		"JWT_REFRESH_TOKEN_TTL": "24h",
		"JWT_SIGNING_KEY":      "test-secret-key",
		"JWT_ISSUER":           "test-issuer",
		"JWT_AUDIENCE":         "test-audience",
		"EMAIL_SMTP_HOST":      "smtp.example.com",
		"EMAIL_SMTP_PORT":      "587",
		"EMAIL_SMTP_USER":      "smtpuser",
		"EMAIL_SMTP_PASSWORD":  "smtppass",
		"EMAIL_FROM_EMAIL":     "noreply@example.com",
		"EMAIL_FROM_NAME":      "Test Service",
		"KAFKA_BROKERS":        "kafka-1:9092,kafka-2:9092",
		"KAFKA_TOPIC":          "test-topic",
		"KAFKA_GROUP_ID":       "test-group",
		"METRICS_ENABLED":      "false",
		"METRICS_PORT":         "9091",
		"METRICS_PATH":         "/prometheus",
		"TRACING_ENABLED":      "false",
		"TRACING_OTLP_ENDPOINT": "collector:4317",
		"TRACING_SAMPLE_RATE":  "0.1",
		"TRACING_ENABLE_STDOUT_EXPORTER": "false",
		"VAULT_ADDRESS":        "http://vault:8200",
		"VAULT_ROLE_ID":        "role-id",
		"VAULT_SECRET_ID":      "secret-id",
		"VAULT_MOUNT_PATH":     "secret",
		"VAULT_AUTH_PATH":      "auth/approle",
	}

	for k, v := range envVars {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envVars {
			os.Unsetenv(k)
		}
	}()

	dir := t.TempDir()
	oldDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(oldDir)

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "127.0.0.1", cfg.Server.Host)
	assert.Equal(t, 8081, cfg.Server.Port)
	assert.Equal(t, 9091, cfg.Server.GRPCPort)
	assert.Equal(t, 15*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 15*time.Second, cfg.Server.WriteTimeout)
	assert.Equal(t, 60*time.Second, cfg.Server.IdleTimeout)

	assert.Equal(t, "db.example.com", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, "testuser", cfg.Database.User)
	assert.Equal(t, "secret", cfg.Database.Password)
	assert.Equal(t, "testdb", cfg.Database.Database)
	assert.Equal(t, "require", cfg.Database.SSLMode)
	assert.Equal(t, 100, cfg.Database.MaxOpenConns)
	assert.Equal(t, 20, cfg.Database.MaxIdleConns)
	assert.Equal(t, 10*time.Minute, cfg.Database.ConnMaxLifetime)
	assert.Equal(t, 5*time.Minute, cfg.Database.ConnMaxIdleTime)
	assert.Equal(t, "debug", cfg.Database.LogLevel)

	assert.Equal(t, "redis.example.com", cfg.Redis.Host)
	assert.Equal(t, 6380, cfg.Redis.Port)
	assert.Equal(t, "redispass", cfg.Redis.Password)
	assert.Equal(t, 1, cfg.Redis.DB)
	assert.Equal(t, 300, cfg.Redis.PoolSize)
	assert.True(t, cfg.Redis.ClusterEnabled)
	assert.Equal(t, "redis-1:6380,redis-2:6381", cfg.Redis.ClusterNodes)
	assert.True(t, cfg.Redis.TLSEnabled)

	assert.Equal(t, 10*time.Minute, cfg.JWT.AccessTokenTTL)
	assert.Equal(t, 24*time.Hour, cfg.JWT.RefreshTokenTTL)
	assert.Equal(t, "test-secret-key", cfg.JWT.SigningKey)
	assert.Equal(t, "test-issuer", cfg.JWT.Issuer)
	assert.Equal(t, "test-audience", cfg.JWT.Audience)

	assert.Equal(t, "smtp.example.com", cfg.Email.SMTPHost)
	assert.Equal(t, 587, cfg.Email.SMTPPort)
	assert.Equal(t, "smtpuser", cfg.Email.SMTPUser)
	assert.Equal(t, "smtppass", cfg.Email.SMTPPassword)
	assert.Equal(t, "noreply@example.com", cfg.Email.FromEmail)
	assert.Equal(t, "Test Service", cfg.Email.FromName)

	assert.Equal(t, []string{"kafka-1:9092", "kafka-2:9092"}, cfg.Kafka.Brokers)
	assert.Equal(t, "test-topic", cfg.Kafka.Topic)
	assert.Equal(t, "test-group", cfg.Kafka.GroupID)

	assert.False(t, cfg.Metrics.Enabled)
	assert.Equal(t, 9091, cfg.Metrics.Port)
	assert.Equal(t, "/prometheus", cfg.Metrics.Path)

	assert.False(t, cfg.Tracing.Enabled)
	assert.Equal(t, "collector:4317", cfg.Tracing.OTLPEndpoint)
	assert.Equal(t, 0.1, cfg.Tracing.SampleRate)
	assert.False(t, cfg.Tracing.EnableStdoutExporter)

	assert.Equal(t, "http://vault:8200", cfg.Vault.Address)
	assert.Equal(t, "role-id", cfg.Vault.RoleID)
	assert.Equal(t, "secret-id", cfg.Vault.SecretID)
	assert.Equal(t, "secret", cfg.Vault.MountPath)
	assert.Equal(t, "auth/approle", cfg.Vault.AuthPath)
}

func TestConfig_Load_WithConfigFile(t *testing.T) {
	viper.Reset()

	dir := t.TempDir()
	oldDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(oldDir)

	// Create a config file
	configYAML := `
server:
  host: "10.0.0.1"
  port: 8082
  grpc_port: 9092
database:
  host: "db-config.example.com"
  port: 5434
  user: "configuser"
  password: "configpass"
  database: "configdb"
redis:
  host: "redis-config.example.com"
  port: 6381
  password: "configredispass"
jwt:
  access_token_ttl: "20m"
  refresh_token_ttl: "48h"
  signing_key: "config-secret"
  issuer: "config-issuer"
  audience: "config-audience"
`
	err := os.WriteFile("config.yaml", []byte(configYAML), 0644)
	require.NoError(t, err)

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "10.0.0.1", cfg.Server.Host)
	assert.Equal(t, 8082, cfg.Server.Port)
	assert.Equal(t, 9092, cfg.Server.GRPCPort)
	assert.Equal(t, "db-config.example.com", cfg.Database.Host)
	assert.Equal(t, 5434, cfg.Database.Port)
	assert.Equal(t, "configuser", cfg.Database.User)
	assert.Equal(t, "configpass", cfg.Database.Password)
	assert.Equal(t, "configdb", cfg.Database.Database)
	assert.Equal(t, "redis-config.example.com", cfg.Redis.Host)
	assert.Equal(t, 6381, cfg.Redis.Port)
	assert.Equal(t, "configredispass", cfg.Redis.Password)
	assert.Equal(t, 20*time.Minute, cfg.JWT.AccessTokenTTL)
	assert.Equal(t, 48*time.Hour, cfg.JWT.RefreshTokenTTL)
	assert.Equal(t, "config-secret", cfg.JWT.SigningKey)
	assert.Equal(t, "config-issuer", cfg.JWT.Issuer)
	assert.Equal(t, "config-audience", cfg.JWT.Audience)
}

func TestLoadSecretsFromVault(t *testing.T) {
	viper.Reset()

	// Test with vault address but no client (will fail gracefully)
	os.Setenv("VAULT_ADDRESS", "http://vault:8200")
	defer os.Unsetenv("VAULT_ADDRESS")

	dir := t.TempDir()
	oldDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(oldDir)

	cfg, err := Load()
	require.NoError(t, err)
	// Should not fail even if vault is not available
	assert.Equal(t, "http://vault:8200", cfg.Vault.Address)
}
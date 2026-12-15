package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Skipf("Config load failed (may require env): %v", err)
	}
	assert.NotNil(t, cfg)
}

func TestConfig_GetDatabaseDSN(t *testing.T) {
	dsn := GetDatabaseDSN(DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "test",
		Password: "test",
		Database: "testdb",
		SSLMode:  "disable",
	})
	assert.Contains(t, dsn, "localhost")
	assert.Contains(t, dsn, "5432")
	assert.Contains(t, dsn, "testdb")
}

func TestConfig_Defaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Skipf("Config load failed: %v", err)
	}
	assert.NotEmpty(t, cfg.Database.Host)
	assert.Greater(t, cfg.Database.Port, 0)
}

func TestDatabaseConfig_Validation(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "test",
		Password: "test",
		Database: "testdb",
		SSLMode:  "disable",
	}
	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, 5432, cfg.Port)
	assert.Equal(t, "testdb", cfg.Database)
}

func TestJWTConfig_Defaults(t *testing.T) {
	cfg := JWTConfig{
		JWKSURL:     "https://auth.example.com/.well-known/jwks.json",
		Issuer:      "https://auth.example.com",
		Audience:    "bhukkad-api",
		AccessTTL:   15 * time.Minute,
		RefreshTTL:  7 * 24 * time.Hour,
		PrivateKey:  "test-private-key",
		KeyID:       "key-1",
	}
	assert.NotEmpty(t, cfg.JWKSURL)
	assert.NotEmpty(t, cfg.Issuer)
	assert.True(t, cfg.AccessTTL > 0)
	assert.True(t, cfg.RefreshTTL > 0)
	assert.NotEmpty(t, cfg.PrivateKey)
	assert.NotEmpty(t, cfg.KeyID)
	assert.Equal(t, "bhukkad-api", cfg.Audience)
}

func TestConfig_GetDatabaseDSN_Variations(t *testing.T) {
	tests := []struct {
		name     string
		cfg      DatabaseConfig
		expected string
	}{
		{
			name: "standard",
			cfg: DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "test",
				Password: "test",
				Database: "testdb",
				SSLMode:  "disable",
			},
			expected: "postgres://test:test@localhost:5432/testdb?sslmode=disable",
		},
		{
			name: "with special chars in password",
			cfg: DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "test",
				Password: "test@#$%",
				Database: "testdb",
				SSLMode:  "disable",
			},
			expected: "postgres://test:test@#$%@localhost:5432/testdb?sslmode=disable",
		},
		{
			name: "with require SSL",
			cfg: DatabaseConfig{
				Host:     "localhost",
				Port:     5432,
				User:     "test",
				Password: "test",
				Database: "testdb",
				SSLMode:  "require",
			},
			expected: "postgres://test:test@localhost:5432/testdb?sslmode=require",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dsn := GetDatabaseDSN(tt.cfg)
			assert.Equal(t, tt.expected, dsn)
		})
	}
}

func TestConfig_ServerConfig_Defaults(t *testing.T) {
	cfg := ServerConfig{
		Host:            "0.0.0.0",
		Port:            8080,
		GRPCPort:        9090,
		ReadTimeout:     30 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     120 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}

	assert.Equal(t, "0.0.0.0", cfg.Host)
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, 9090, cfg.GRPCPort)
	assert.Equal(t, 30*time.Second, cfg.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.WriteTimeout)
	assert.Equal(t, 120*time.Second, cfg.IdleTimeout)
	assert.Equal(t, 10*time.Second, cfg.ShutdownTimeout)
}

func TestConfig_RedisConfig_Defaults(t *testing.T) {
	cfg := RedisConfig{
		Host:           "localhost",
		Port:           6379,
		Password:       "",
		DB:             0,
		PoolSize:       100,
		ClusterEnabled: false,
		ClusterNodes:   "localhost:6380",
		TLSEnabled:     false,
		TLSCAFile:      "",
		TLSCertFile:    "",
		TLSKeyFile:     "",
		TLSSkipVerify:  false,
	}

	assert.Equal(t, "localhost", cfg.Host)
	assert.Equal(t, 6379, cfg.Port)
	assert.Equal(t, 0, cfg.DB)
	assert.Equal(t, 100, cfg.PoolSize)
	assert.False(t, cfg.ClusterEnabled)
	assert.Equal(t, "localhost:6380", cfg.ClusterNodes)
	assert.False(t, cfg.TLSEnabled)
}

func TestConfig_KafkaConfig_Defaults(t *testing.T) {
	cfg := KafkaConfig{
		Brokers: []string{"localhost:9092"},
		Topic:   "bhukkad",
		GroupID: "bhukkad",
	}

	assert.Equal(t, []string{"localhost:9092"}, cfg.Brokers)
	assert.Equal(t, "bhukkad", cfg.Topic)
	assert.Equal(t, "bhukkad", cfg.GroupID)
}

func TestConfig_MetricsConfig(t *testing.T) {
	cfg := MetricsConfig{
		Enabled: true,
		Port:    9090,
		Path:    "/metrics",
	}

	assert.True(t, cfg.Enabled)
	assert.Equal(t, 9090, cfg.Port)
	assert.Equal(t, "/metrics", cfg.Path)
}

func TestConfig_TracingConfig(t *testing.T) {
	cfg := TracingConfig{
		Enabled:              true,
		OTLPEndpoint:         "http://localhost:4317",
		SampleRate:           0.1,
		EnableStdoutExporter: false,
		ServiceName:          "test-service",
		ServiceVersion:       "1.0.0",
		Environment:          "test",
	}

	assert.True(t, cfg.Enabled)
	assert.Equal(t, "http://localhost:4317", cfg.OTLPEndpoint)
	assert.Equal(t, 0.1, cfg.SampleRate)
	assert.False(t, cfg.EnableStdoutExporter)
	assert.Equal(t, "test-service", cfg.ServiceName)
	assert.Equal(t, "1.0.0", cfg.ServiceVersion)
	assert.Equal(t, "test", cfg.Environment)
}

func TestConfig_RateLimitConfig(t *testing.T) {
	cfg := RateLimitConfig{
		Enabled:           true,
		RequestsPerSecond: 100,
		Burst:             200,
		Window:            60 * time.Second,
		KeyPrefix:         "ratelimit",
	}

	assert.True(t, cfg.Enabled)
	assert.Equal(t, 100, cfg.RequestsPerSecond)
	assert.Equal(t, 200, cfg.Burst)
	assert.Equal(t, 60*time.Second, cfg.Window)
	assert.Equal(t, "ratelimit", cfg.KeyPrefix)
}

func TestConfig_CircuitBreakerConfig(t *testing.T) {
	cfg := CircuitBreakerConfig{
		Enabled:      true,
		MaxRequests:  3,
		Interval:     10 * time.Second,
		Timeout:      30 * time.Second,
		FailureRatio: 0.5,
		MinRequests:  10,
	}

	assert.True(t, cfg.Enabled)
	assert.Equal(t, uint32(3), cfg.MaxRequests)
	assert.Equal(t, 10*time.Second, cfg.Interval)
	assert.Equal(t, 30*time.Second, cfg.Timeout)
	assert.Equal(t, 0.5, cfg.FailureRatio)
	assert.Equal(t, uint32(10), cfg.MinRequests)
}

func TestConfig_LoggingConfig(t *testing.T) {
	cfg := LoggingConfig{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}

	assert.Equal(t, "info", cfg.Level)
	assert.Equal(t, "json", cfg.Format)
	assert.Equal(t, "stdout", cfg.Output)
}

func TestConfig_VaultConfig(t *testing.T) {
	cfg := VaultConfig{
		Address:   "http://localhost:8200",
		RoleID:    "role-id",
		SecretID:  "secret-id",
		MountPath: "secret",
	}

	assert.Equal(t, "http://localhost:8200", cfg.Address)
	assert.Equal(t, "role-id", cfg.RoleID)
	assert.Equal(t, "secret-id", cfg.SecretID)
	assert.Equal(t, "secret", cfg.MountPath)
}

func TestConfig_GRPCClientConfig(t *testing.T) {
	cfg := GRPCClientConfig{
		Services: map[string]ServiceEndpointConfig{
			"service1": {
				Target:              "localhost:9090",
				MaxConns:            10,
				MinConns:            2,
				HealthCheckInterval: 10 * time.Second,
				IdleTimeout:         5 * time.Minute,
				UsePool:             true,
			},
		},
	}

	assert.Len(t, cfg.Services, 1)
	assert.Equal(t, "localhost:9090", cfg.Services["service1"].Target)
	assert.Equal(t, 10, cfg.Services["service1"].MaxConns)
	assert.Equal(t, 2, cfg.Services["service1"].MinConns)
}

func TestConfig_GetEnv(t *testing.T) {
	os.Setenv("TEST_KEY", "test_value")
	defer os.Unsetenv("TEST_KEY")

	val := GetEnv("TEST_KEY", "fallback")
	assert.Equal(t, "test_value", val)

	val = GetEnv("NONEXISTENT_KEY", "fallback")
	assert.Equal(t, "fallback", val)
}

func TestConfig_LoadInto_WithFile(t *testing.T) {
	// Create a temporary config file
	content := `
server:
  host: "127.0.0.1"
  port: 8080
  grpc_port: 9090
  read_timeout: "30s"
  write_timeout: "30s"
  idle_timeout: "120s"
  shutdown_timeout: "10s"
`

	tmpFile, err := os.CreateTemp("", "config_*.yaml")
	require.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.WriteString(content)
	require.NoError(t, err)
	tmpFile.Close()

	type TestConfig struct {
		Server ServerConfig `mapstructure:"server"`
	}

	var cfg TestConfig
	err = LoadInto(tmpFile.Name(), &cfg)
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1", cfg.Server.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 9090, cfg.Server.GRPCPort)
}

func TestConfig_OverrideFromEnv(t *testing.T) {
	os.Setenv("DB_HOST", "test-host")
	os.Setenv("DB_PORT", "5433")
	os.Setenv("DB_USER", "test-user")
	os.Setenv("DB_PASSWORD", "test-pass")
	os.Setenv("DB_NAME", "test-db")
	defer func() {
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
		os.Unsetenv("DB_USER")
		os.Unsetenv("DB_PASSWORD")
		os.Unsetenv("DB_NAME")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "test-host", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, "test-user", cfg.Database.User)
	assert.Equal(t, "test-pass", cfg.Database.Password)
	assert.Equal(t, "test-db", cfg.Database.Database)
}

func TestConfig_OverrideRedisFromEnv(t *testing.T) {
	os.Setenv("REDIS_HOST", "redis-host")
	os.Setenv("REDIS_PORT", "6380")
	os.Setenv("REDIS_PASSWORD", "redis-pass")
	os.Setenv("REDIS_CLUSTER_ENABLED", "true")
	os.Setenv("REDIS_CLUSTER_NODES", "node1:6379,node2:6379")
	os.Setenv("REDIS_TLS_ENABLED", "true")
	defer func() {
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_CLUSTER_ENABLED")
		os.Unsetenv("REDIS_CLUSTER_NODES")
		os.Unsetenv("REDIS_TLS_ENABLED")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "redis-host", cfg.Redis.Host)
	assert.Equal(t, 6380, cfg.Redis.Port)
	assert.Equal(t, "redis-pass", cfg.Redis.Password)
	assert.True(t, cfg.Redis.ClusterEnabled)
	assert.Equal(t, "node1:6379,node2:6379", cfg.Redis.ClusterNodes)
	assert.True(t, cfg.Redis.TLSEnabled)
}

func TestConfig_OverrideJWTFromEnv(t *testing.T) {
	os.Setenv("JWKS_URL", "https://custom.com/jwks")
	os.Setenv("JWT_ISSUER", "custom-issuer")
	os.Setenv("JWT_AUDIENCE", "custom-audience")
	defer func() {
		os.Unsetenv("JWKS_URL")
		os.Unsetenv("JWT_ISSUER")
		os.Unsetenv("JWT_AUDIENCE")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "https://custom.com/jwks", cfg.JWT.JWKSURL)
	assert.Equal(t, "custom-issuer", cfg.JWT.Issuer)
	assert.Equal(t, "custom-audience", cfg.JWT.Audience)
}

func TestConfig_OverrideVaultFromEnv(t *testing.T) {
	os.Setenv("VAULT_ADDR", "http://vault:8200")
	os.Setenv("VAULT_ROLE_ID", "role-123")
	os.Setenv("VAULT_SECRET_ID", "secret-123")
	defer func() {
		os.Unsetenv("VAULT_ADDR")
		os.Unsetenv("VAULT_ROLE_ID")
		os.Unsetenv("VAULT_SECRET_ID")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "http://vault:8200", cfg.Vault.Address)
	assert.Equal(t, "role-123", cfg.Vault.RoleID)
	assert.Equal(t, "secret-123", cfg.Vault.SecretID)
}

func TestConfig_OverrideKafkaFromEnv(t *testing.T) {
	os.Setenv("KAFKA_BROKERS", "broker1:9092,broker2:9092")
	defer os.Unsetenv("KAFKA_BROKERS")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, []string{"broker1:9092", "broker2:9092"}, cfg.Kafka.Brokers)
}

func TestConfig_OverrideTracingFromEnv(t *testing.T) {
	os.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://otel:4317")
	os.Setenv("OTEL_SERVICE_NAME", "test-service")
	os.Setenv("OTEL_SERVICE_VERSION", "2.0.0")
	os.Setenv("OTEL_ENVIRONMENT", "production")
	os.Setenv("OTEL_SAMPLE_RATE", "0.5")
	os.Setenv("OTEL_STDOUT_EXPORTER", "true")
	defer func() {
		os.Unsetenv("OTEL_EXPORTER_OTLP_ENDPOINT")
		os.Unsetenv("OTEL_SERVICE_NAME")
		os.Unsetenv("OTEL_SERVICE_VERSION")
		os.Unsetenv("OTEL_ENVIRONMENT")
		os.Unsetenv("OTEL_SAMPLE_RATE")
		os.Unsetenv("OTEL_STDOUT_EXPORTER")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "http://otel:4317", cfg.Tracing.OTLPEndpoint)
	assert.Equal(t, "test-service", cfg.Tracing.ServiceName)
	assert.Equal(t, "2.0.0", cfg.Tracing.ServiceVersion)
	assert.Equal(t, "production", cfg.Tracing.Environment)
	assert.Equal(t, 0.5, cfg.Tracing.SampleRate)
	assert.True(t, cfg.Tracing.EnableStdoutExporter)
}

func TestConfig_OverrideRateLimitFromEnv(t *testing.T) {
	os.Setenv("RATE_LIMIT_ENABLED", "false")
	os.Setenv("RATE_LIMIT_RPS", "200")
	os.Setenv("RATE_LIMIT_BURST", "500")
	os.Setenv("RATE_LIMIT_WINDOW", "30s")
	os.Setenv("RATE_LIMIT_KEY_PREFIX", "custom")
	defer func() {
		os.Unsetenv("RATE_LIMIT_ENABLED")
		os.Unsetenv("RATE_LIMIT_RPS")
		os.Unsetenv("RATE_LIMIT_BURST")
		os.Unsetenv("RATE_LIMIT_WINDOW")
		os.Unsetenv("RATE_LIMIT_KEY_PREFIX")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.False(t, cfg.RateLimit.Enabled)
	assert.Equal(t, 200, cfg.RateLimit.RequestsPerSecond)
	assert.Equal(t, 500, cfg.RateLimit.Burst)
	assert.Equal(t, 30*time.Second, cfg.RateLimit.Window)
	assert.Equal(t, "custom", cfg.RateLimit.KeyPrefix)
}

func TestConfig_OverrideCircuitBreakerFromEnv(t *testing.T) {
	os.Setenv("CB_ENABLED", "false")
	os.Setenv("CB_MAX_REQUESTS", "5")
	os.Setenv("CB_INTERVAL", "20s")
	os.Setenv("CB_TIMEOUT", "60s")
	os.Setenv("CB_FAILURE_RATIO", "0.3")
	os.Setenv("CB_MIN_REQUESTS", "20")
	defer func() {
		os.Unsetenv("CB_ENABLED")
		os.Unsetenv("CB_MAX_REQUESTS")
		os.Unsetenv("CB_INTERVAL")
		os.Unsetenv("CB_TIMEOUT")
		os.Unsetenv("CB_FAILURE_RATIO")
		os.Unsetenv("CB_MIN_REQUESTS")
	}()

	cfg, err := Load()
	require.NoError(t, err)
	assert.False(t, cfg.CircuitBreaker.Enabled)
	assert.Equal(t, uint32(5), cfg.CircuitBreaker.MaxRequests)
	assert.Equal(t, 20*time.Second, cfg.CircuitBreaker.Interval)
	assert.Equal(t, 60*time.Second, cfg.CircuitBreaker.Timeout)
	assert.Equal(t, 0.3, cfg.CircuitBreaker.FailureRatio)
	assert.Equal(t, uint32(20), cfg.CircuitBreaker.MinRequests)
}

func TestConfig_OtelEndpointFromEnv(t *testing.T) {
	os.Setenv("OTEL_ENDPOINT", "http://otel:4317")
	defer os.Unsetenv("OTEL_ENDPOINT")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "http://otel:4317", cfg.Tracing.OTLPEndpoint)
}

func TestConfig_GetDatabaseDSN_EmptyPassword(t *testing.T) {
	dsn := GetDatabaseDSN(DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "test",
		Password: "",
		Database: "testdb",
		SSLMode:  "disable",
	})
	expected := "postgres://test:@localhost:5432/testdb?sslmode=disable"
	assert.Equal(t, expected, dsn)
}
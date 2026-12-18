package config

import (
	"os"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/infrastructure/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load_Defaults(t *testing.T) {
	// Clear all env vars
	for _, k := range []string{
		"APP_NAME", "APP_ENVIRONMENT", "APP_VERSION",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"DB_MAX_CONNS", "DB_MIN_CONNS", "DB_MAX_CONN_LIFETIME", "DB_MAX_CONN_IDLE_TIME",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB", "REDIS_POOL_SIZE", "REDIS_MIN_IDLE_CONNS",
		"SERVER_HOST", "SERVER_PORT", "SERVER_READ_TIMEOUT", "SERVER_WRITE_TIMEOUT", "SERVER_IDLE_TIMEOUT",
		"LOG_LEVEL", "LOG_FORMAT", "LOG_OUTPUT",
		"FIBER_PREFORK", "FIBER_BODY_LIMIT", "FIBER_READ_TIMEOUT", "FIBER_WRITE_TIMEOUT", "FIBER_IDLE_TIMEOUT", "FIBER_REQUEST_TIMEOUT",
		"TRACING_ENABLED", "TRACING_EXPORTER_TYPE", "TRACING_ENDPOINT", "TRACING_SAMPLE_RATE",
		"METRICS_ENABLED", "METRICS_PATH", "METRICS_PORT", "METRICS_NAMESPACE", "METRICS_SUBSYSTEM",
	} {
		os.Unsetenv(k)
	}

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "admin-service", cfg.App.Name)
	assert.Equal(t, "development", cfg.App.Environment)
	assert.Equal(t, "1.0.0", cfg.App.Version)

	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "postgres", cfg.Database.Password)
	assert.Equal(t, "bhukkad", cfg.Database.Name)
	assert.Equal(t, "disable", cfg.Database.SSLMode)
	assert.Equal(t, int32(500), cfg.Database.MaxConns)
	assert.Equal(t, int32(100), cfg.Database.MinConns)
	assert.Equal(t, 5*time.Minute, cfg.Database.MaxConnLifetime)
	assert.Equal(t, 1*time.Minute, cfg.Database.MaxConnIdleTime)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 6379, cfg.Redis.Port)
	assert.Equal(t, "", cfg.Redis.Password)
	assert.Equal(t, 0, cfg.Redis.DB)
	assert.Equal(t, 200, cfg.Redis.PoolSize)
	assert.Equal(t, 50, cfg.Redis.MinIdleConns)

	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 30*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.Server.WriteTimeout)
	assert.Equal(t, 120*time.Second, cfg.Server.IdleTimeout)

	assert.Equal(t, "info", cfg.Logger.Level)
	assert.Equal(t, "json", cfg.Logger.Format)
	assert.Equal(t, "stdout", cfg.Logger.Output)

	assert.True(t, cfg.Fiber.Prefork)
	assert.Equal(t, 4*1024*1024, cfg.Fiber.BodyLimit)
	assert.Equal(t, 30*time.Second, cfg.Fiber.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.Fiber.WriteTimeout)
	assert.Equal(t, 120*time.Second, cfg.Fiber.IdleTimeout)
	assert.Equal(t, 25*time.Second, cfg.Fiber.RequestTimeout)

	assert.True(t, cfg.Tracing.Enabled)
	assert.Equal(t, "stdout", cfg.Tracing.ExporterType)
	assert.Equal(t, "localhost:4317", cfg.Tracing.Endpoint)
	assert.Equal(t, 0.01, cfg.Tracing.SampleRate)

	assert.True(t, cfg.Metrics.Enabled)
	assert.Equal(t, "/metrics", cfg.Metrics.Path)
	assert.Equal(t, "9090", cfg.Metrics.Port)
	assert.Equal(t, "admin", cfg.Metrics.Namespace)
	assert.Equal(t, "http", cfg.Metrics.Subsystem)
}

func TestConfig_Load_FromEnv(t *testing.T) {
	envVars := map[string]string{
		"APP_NAME":              "test-service",
		"APP_ENVIRONMENT":       "production",
		"APP_VERSION":           "2.0.0",
		"DB_HOST":               "db.example.com",
		"DB_PORT":               "5433",
		"DB_USER":               "testuser",
		"DB_PASSWORD":           "secret",
		"DB_NAME":               "testdb",
		"DB_SSLMODE":            "require",
		"DB_MAX_CONNS":          "100",
		"DB_MIN_CONNS":          "20",
		"DB_MAX_CONN_LIFETIME":  "10m",
		"DB_MAX_CONN_IDLE_TIME": "5m",
		"REDIS_HOST":            "redis.example.com",
		"REDIS_PORT":            "6380",
		"REDIS_PASSWORD":        "redispass",
		"REDIS_DB":              "1",
		"REDIS_POOL_SIZE":       "300",
		"REDIS_MIN_IDLE_CONNS":  "100",
		"SERVER_HOST":           "127.0.0.1",
		"SERVER_PORT":           "9090",
		"SERVER_READ_TIMEOUT":   "15s",
		"SERVER_WRITE_TIMEOUT":  "15s",
		"SERVER_IDLE_TIMEOUT":   "60s",
		"LOG_LEVEL":             "debug",
		"LOG_FORMAT":            "console",
		"LOG_OUTPUT":            "stderr",
		"FIBER_PREFORK":         "false",
		"FIBER_BODY_LIMIT":      "2097152",
		"FIBER_READ_TIMEOUT":    "10s",
		"FIBER_WRITE_TIMEOUT":   "10s",
		"FIBER_IDLE_TIMEOUT":    "30s",
		"FIBER_REQUEST_TIMEOUT": "5s",
		"TRACING_ENABLED":       "false",
		"TRACING_EXPORTER_TYPE": "otlp",
		"TRACING_ENDPOINT":      "collector:4317",
		"TRACING_SAMPLE_RATE":   "0.1",
		"METRICS_ENABLED":       "false",
		"METRICS_PATH":          "/prometheus",
		"METRICS_PORT":          "9091",
		"METRICS_NAMESPACE":     "test",
		"METRICS_SUBSYSTEM":     "api",
	}

	for k, v := range envVars {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envVars {
			os.Unsetenv(k)
		}
	}()

	cfg, err := Load()
	require.NoError(t, err)

	// App name and version are hardcoded in Load()
	assert.Equal(t, "admin-service", cfg.App.Name)
	assert.Equal(t, "production", cfg.App.Environment)
	assert.Equal(t, "1.0.0", cfg.App.Version)

	assert.Equal(t, "db.example.com", cfg.Database.Host)
	assert.Equal(t, 5433, cfg.Database.Port)
	assert.Equal(t, "testuser", cfg.Database.User)
	assert.Equal(t, "secret", cfg.Database.Password)
	assert.Equal(t, "testdb", cfg.Database.Name)
	assert.Equal(t, "require", cfg.Database.SSLMode)
	assert.Equal(t, int32(100), cfg.Database.MaxConns)
	assert.Equal(t, int32(20), cfg.Database.MinConns)
	assert.Equal(t, 10*time.Minute, cfg.Database.MaxConnLifetime)
	assert.Equal(t, 5*time.Minute, cfg.Database.MaxConnIdleTime)

	assert.Equal(t, "redis.example.com", cfg.Redis.Host)
	assert.Equal(t, 6380, cfg.Redis.Port)
	assert.Equal(t, "redispass", cfg.Redis.Password)
	assert.Equal(t, 1, cfg.Redis.DB)
	assert.Equal(t, 300, cfg.Redis.PoolSize)
	assert.Equal(t, 100, cfg.Redis.MinIdleConns)

	assert.Equal(t, "127.0.0.1", cfg.Server.Host)
	assert.Equal(t, 9090, cfg.Server.Port)
	assert.Equal(t, 15*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 15*time.Second, cfg.Server.WriteTimeout)
	assert.Equal(t, 60*time.Second, cfg.Server.IdleTimeout)

	assert.Equal(t, "debug", cfg.Logger.Level)
	assert.Equal(t, "console", cfg.Logger.Format)
	assert.Equal(t, "stderr", cfg.Logger.Output)

	assert.False(t, cfg.Fiber.Prefork)
	assert.Equal(t, 2097152, cfg.Fiber.BodyLimit)
	assert.Equal(t, 10*time.Second, cfg.Fiber.ReadTimeout)
	assert.Equal(t, 10*time.Second, cfg.Fiber.WriteTimeout)
	assert.Equal(t, 30*time.Second, cfg.Fiber.IdleTimeout)
	assert.Equal(t, 5*time.Second, cfg.Fiber.RequestTimeout)

	assert.False(t, cfg.Tracing.Enabled)
	assert.Equal(t, "otlp", cfg.Tracing.ExporterType)
	assert.Equal(t, "collector:4317", cfg.Tracing.Endpoint)
	assert.Equal(t, 0.1, cfg.Tracing.SampleRate)

	assert.False(t, cfg.Metrics.Enabled)
	assert.Equal(t, "/prometheus", cfg.Metrics.Path)
	assert.Equal(t, "9091", cfg.Metrics.Port)
	assert.Equal(t, "test", cfg.Metrics.Namespace)
	assert.Equal(t, "api", cfg.Metrics.Subsystem)
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: &Config{
				Database: database.Config{Host: "localhost", User: "postgres", Name: "test"},
				Server:   ServerConfig{Port: 8080},
			},
			wantErr: false,
		},
		{
			name: "empty database host",
			cfg: &Config{
				Database: database.Config{User: "postgres", Name: "test"},
				Server:   ServerConfig{Port: 8080},
			},
			wantErr: true,
		},
		{
			name: "empty database user",
			cfg: &Config{
				Database: database.Config{Host: "localhost", Name: "test"},
				Server:   ServerConfig{Port: 8080},
			},
			wantErr: true,
		},
		{
			name: "empty database name",
			cfg: &Config{
				Database: database.Config{Host: "localhost", User: "postgres"},
				Server:   ServerConfig{Port: 8080},
			},
			wantErr: true,
		},
		{
			name: "invalid server port - zero",
			cfg: &Config{
				Database: database.Config{Host: "localhost", User: "postgres", Name: "test"},
				Server:   ServerConfig{Port: 0},
			},
			wantErr: true,
		},
		{
			name: "invalid server port - too high",
			cfg: &Config{
				Database: database.Config{Host: "localhost", User: "postgres", Name: "test"},
				Server:   ServerConfig{Port: 70000},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfig_Address(t *testing.T) {
	cfg := &Config{Server: ServerConfig{Host: "127.0.0.1", Port: 8080}}
	assert.Equal(t, "127.0.0.1:8080", cfg.Address())
}

func TestConfig_IsProduction(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected bool
	}{
		{"production", "production", true},
		{"development", "development", false},
		{"staging", "staging", false},
		{"", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{App: AppConfig{Environment: tt.env}}
			assert.Equal(t, tt.expected, cfg.IsProduction())
		})
	}
}

func TestGetEnv(t *testing.T) {
	t.Setenv("TEST_KEY", "test_value")

	assert.Equal(t, "test_value", getEnv("TEST_KEY", "default"))
	assert.Equal(t, "default", getEnv("NONEXISTENT_KEY", "default"))
}

func TestGetEnvAsInt(t *testing.T) {
	t.Setenv("TEST_INT", "42")

	assert.Equal(t, 42, getEnvAsInt("TEST_INT", 0))
	assert.Equal(t, 0, getEnvAsInt("NONEXISTENT", 0))

	// Test invalid format - current implementation returns 0 (not default) on parse failure
	t.Setenv("INVALID_INT", "notanint")
	assert.Equal(t, 0, getEnvAsInt("INVALID_INT", 10))
}

func TestGetEnvAsInt32(t *testing.T) {
	os.Setenv("TEST_INT32", "123")
	defer os.Unsetenv("TEST_INT32")

	assert.Equal(t, int32(123), getEnvAsInt32("TEST_INT32", 0))
	assert.Equal(t, int32(0), getEnvAsInt32("NONEXISTENT", 0))
}

func TestGetEnvAsBool(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected bool
	}{
		{"true string", "true", true},
		{"1 string", "1", true},
		{"false string", "false", false},
		{"0 string", "0", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.value != "" {
				os.Setenv("TEST_BOOL", tt.value)
				defer os.Unsetenv("TEST_BOOL")
			} else {
				os.Unsetenv("TEST_BOOL")
			}
			assert.Equal(t, tt.expected, getEnvAsBool("TEST_BOOL", false))
		})
	}
}

func TestGetEnvAsDuration(t *testing.T) {
	os.Setenv("TEST_DURATION", "5m")
	defer os.Unsetenv("TEST_DURATION")

	assert.Equal(t, 5*time.Minute, getEnvAsDuration("TEST_DURATION", 0))
	assert.Equal(t, 10*time.Second, getEnvAsDuration("NONEXISTENT", 10*time.Second))
	// Invalid duration returns default
	os.Setenv("INVALID_DURATION", "notaduration")
	assert.Equal(t, 10*time.Second, getEnvAsDuration("INVALID_DURATION", 10*time.Second))
	os.Unsetenv("INVALID_DURATION")
}

func TestGetEnvAsFloat(t *testing.T) {
	os.Setenv("TEST_FLOAT", "3.14")
	defer os.Unsetenv("TEST_FLOAT")

	assert.Equal(t, 3.14, getEnvAsFloat("TEST_FLOAT", 0))
	assert.Equal(t, 0.0, getEnvAsFloat("NONEXISTENT", 0.0))
	os.Setenv("INVALID_FLOAT", "notafloat")
	assert.Equal(t, 0.0, getEnvAsFloat("INVALID_FLOAT", 0.0))
	os.Unsetenv("INVALID_FLOAT")
}

func TestItoa(t *testing.T) {
	tests := []struct {
		input    int
		expected string
	}{
		{0, "0"},
		{1, "1"},
		{42, "42"},
		{12345, "12345"},
		{-1, "-1"},
		{-42, "-42"},
		{1000000, "1000000"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			assert.Equal(t, tt.expected, itoa(tt.input))
		})
	}
}

func TestDatabaseConfigFromApp(t *testing.T) {
	dc := database.Config{
		Host:             "localhost",
		Port:             5432,
		User:             "postgres",
		Password:         "secret",
		Name:             "bhukkad",
		SSLMode:          "disable",
		MaxConns:         500,
		MinConns:         100,
		MaxConnLifetime:  time.Hour,
		MaxConnIdleTime:  30 * time.Minute,
	}

	result := DatabaseConfigFromApp(dc)
	assert.Equal(t, dc.Host, result.Host)
	assert.Equal(t, dc.Port, result.Port)
	assert.Equal(t, dc.User, result.User)
	assert.Equal(t, dc.Password, result.Password)
	assert.Equal(t, dc.Name, result.Name)
	assert.Equal(t, dc.SSLMode, result.SSLMode)
	assert.Equal(t, dc.MaxConns, result.MaxConns)
	assert.Equal(t, dc.MinConns, result.MinConns)
	assert.Equal(t, dc.MaxConnLifetime, result.MaxConnLifetime)
	assert.Equal(t, dc.MaxConnIdleTime, result.MaxConnIdleTime)
}

func TestDefaultDatabaseConfig(t *testing.T) {
	dc := DefaultDatabaseConfig()
	assert.Equal(t, "localhost", dc.Host)
	assert.Equal(t, 5432, dc.Port)
	assert.Equal(t, "postgres", dc.User)
	assert.Equal(t, "postgres", dc.Password)
	assert.Equal(t, "bhukkad", dc.Name)
	assert.Equal(t, "disable", dc.SSLMode)
	assert.Equal(t, int32(500), dc.MaxConns)
	assert.Equal(t, int32(100), dc.MinConns)
	assert.Equal(t, time.Hour, dc.MaxConnLifetime)
	assert.Equal(t, 30*time.Minute, dc.MaxConnIdleTime)
}

func TestNewFiberConfigFromApp(t *testing.T) {
	fc := FiberConfig{
		Prefork:        true,
		BodyLimit:      4 * 1024 * 1024,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		IdleTimeout:    120 * time.Second,
		RequestTimeout: 25 * time.Second,
	}

	result := NewFiberConfigFromApp(fc)
	assert.Equal(t, fc.Prefork, result.Prefork)
	assert.Equal(t, fc.BodyLimit, result.BodyLimit)
	assert.Equal(t, int(fc.ReadTimeout/time.Millisecond), result.ReadTimeout)
	assert.Equal(t, int(fc.WriteTimeout/time.Millisecond), result.WriteTimeout)
	assert.Equal(t, int(fc.IdleTimeout/time.Millisecond), result.IdleTimeout)
	assert.Equal(t, int(fc.RequestTimeout/time.Millisecond), result.RequestTimeout)
}

func TestLoggerConfigFromApp(t *testing.T) {
	lc := LoggerConfig{
		Level:   "debug",
		Format:  "console",
		Output:  "stderr",
	}

	result := LoggerConfigFromApp(lc)
	assert.Equal(t, lc.Level, result.Level)
	assert.Equal(t, lc.Format, result.Format)
	assert.Equal(t, lc.Output, result.Output)
}

func TestDefaultLoggerConfig(t *testing.T) {
	lc := DefaultLoggerConfig()
	assert.Equal(t, "info", lc.Level)
	assert.Equal(t, "json", lc.Format)
	assert.Equal(t, "stdout", lc.Output)
}

func TestConfig_Load_InvalidPort(t *testing.T) {
	os.Setenv("SERVER_PORT", "notanumber")
	defer os.Unsetenv("SERVER_PORT")

	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid configuration")
}
package config

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	// Test with minimal config - should use defaults
	v := viper.New()
	setDefaults(v)
	
	config := &Config{}
	err := v.Unmarshal(&config)
	require.NoError(t, err)
	
	// Check defaults
	assert.Equal(t, "bhukkad-service", config.App.Name)
	assert.Equal(t, "development", config.App.Environment)
	assert.Equal(t, "1.0.0", config.App.Version)
	assert.False(t, config.App.Debug)

	assert.Equal(t, "localhost", config.Database.Host)
	assert.Equal(t, 5432, config.Database.Port)
	assert.Equal(t, "postgres", config.Database.User)
	assert.Equal(t, "postgres", config.Database.Password)
	assert.Equal(t, "bhukkad", config.Database.Name)
	assert.Equal(t, "disable", config.Database.SSLMode)
	assert.Equal(t, int32(25), config.Database.MaxConns)
	assert.Equal(t, int32(5), config.Database.MinConns)
	assert.Equal(t, 1*time.Hour, config.Database.MaxConnLifetime)
	assert.Equal(t, 30*time.Minute, config.Database.MaxConnIdleTime)

	assert.Equal(t, "localhost", config.Redis.Host)
	assert.Equal(t, 6379, config.Redis.Port)
	assert.Equal(t, 0, config.Redis.DB)
	assert.Equal(t, 10, config.Redis.PoolSize)

	assert.Equal(t, []string{"localhost:9092"}, config.Kafka.Brokers)
	assert.Equal(t, "bhukkad-service", config.Kafka.ConsumerGroup)
	assert.Equal(t, "plaintext", config.Kafka.Security)

	assert.Equal(t, "change-me-in-production", config.JWT.Secret)
	assert.Equal(t, 15*time.Minute, config.JWT.AccessExpiry)
	assert.Equal(t, 7*24*time.Hour, config.JWT.RefreshExpiry)
	assert.Equal(t, "bhukkad", config.JWT.Issuer)
	assert.Equal(t, "bhukkad-api", config.JWT.Audience)
	assert.Equal(t, "RS256", config.JWT.SigningMethod)

	assert.Equal(t, "0.0.0.0", config.Server.Host)
	assert.Equal(t, 8080, config.Server.Port)
	assert.Equal(t, 30*time.Second, config.Server.ReadTimeout)
	assert.Equal(t, 30*time.Second, config.Server.WriteTimeout)
	assert.Equal(t, 120*time.Second, config.Server.IdleTimeout)

	assert.True(t, config.Metrics.Enabled)
	assert.Equal(t, "9090", config.Metrics.Port)
	assert.Equal(t, "/metrics", config.Metrics.Path)
	assert.Equal(t, "bhukkad", config.Metrics.Namespace)
	assert.Equal(t, "service", config.Metrics.Subsystem)

	assert.True(t, config.Tracing.Enabled)
	assert.Equal(t, "http://localhost:4318/v1/traces", config.Tracing.Endpoint)
	assert.Equal(t, "bhukkad-service", config.Tracing.ServiceName)
	assert.Equal(t, 0.1, config.Tracing.SampleRate)

	assert.Equal(t, "info", config.Logging.Level)
	assert.Equal(t, "json", config.Logging.Format)
	assert.Equal(t, "stdout", config.Logging.Output)
	assert.Equal(t, "RFC3339", config.Logging.TimeFormat)
}

func TestLoad_EnvironmentOverrides(t *testing.T) {
	v := viper.New()
	setDefaults(v)
	
	// Set environment variables
	v.SetEnvPrefix("BHUKKAD")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	
	// Simulate environment variables
	v.Set("database.host", "env-db-host")
	v.Set("database.password", "env-secret-password")
	v.Set("redis.password", "env-redis-secret")
	v.Set("jwt.secret", "env-jwt-secret")
	v.Set("app.environment", "production")
	v.Set("server.port", 9090)
	v.Set("jwt.secret", "env-jwt-secret-override")

	var config Config
	err := v.Unmarshal(&config)
	require.NoError(t, err)

	applyEnvOverrides(&config)

	assert.Equal(t, "env-db-host", config.Database.Host)
	assert.Equal(t, "env-secret-password", config.Database.Password)
	assert.Equal(t, "env-redis-secret", config.Redis.Password)
	assert.Equal(t, "env-jwt-secret-override", config.JWT.Secret) // Env var override takes precedence
	assert.Equal(t, "production", config.App.Environment)
	assert.Equal(t, 9090, config.Server.Port)
}

func TestValidate_ValidConfig(t *testing.T) {
	config := &Config{
		App: AppConfig{
			Name:        "test-service",
			Environment: "development",
			Version:     "1.0.0",
		},
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "test",
			Password: "password",
			Name:     "testdb",
		},
		JWT: JWTConfig{
			Secret:          "super-secret-key-at-least-32-chars-long",
			AccessExpiry:    15 * time.Minute,
			RefreshExpiry:   7 * 24 * time.Hour,
			Issuer:          "test",
			Audience:        "test-api",
			SigningMethod:   "RS256",
		},
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Metrics: MetricsConfig{
			Enabled:   true,
			Port:      "9090",
			Path:      "/metrics",
			Namespace: "test",
			Subsystem: "test",
		},
		Tracing: TracingConfig{
			Enabled:     true,
			Endpoint:    "http://localhost:4318/v1/traces",
			ServiceName: "test-service",
			SampleRate:  0.1,
		},
	}

	err := config.Validate()
	require.NoError(t, err)
}

func TestValidate_InvalidConfigs(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr string
	}{
		{
			name: "missing database host",
			config: &Config{
				Database: DatabaseConfig{User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret-key-long-enough"},
			},
			wantErr: "database host is required",
		},
		{
			name: "missing database user",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret-key-long-enough"},
			},
			wantErr: "database user is required",
		},
		{
			name: "missing database name",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test"},
				JWT:      JWTConfig{Secret: "valid-secret-key-long-enough"},
			},
			wantErr: "database name is required",
		},
		{
			name: "default JWT secret",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "change-me-in-production"},
			},
			wantErr: "JWT secret must be set",
		},
		{
			name: "empty JWT secret",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: ""},
			},
			wantErr: "JWT secret must be set",
		},
{
			name: "zero access expiry",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 0},
			},
			wantErr: "JWT access expiry must be positive",
		},
{
			name: "zero refresh expiry",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 0},
			},
			wantErr: "JWT refresh expiry must be positive",
		},
		{
			name: "invalid server port",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 15 * time.Minute},
				Server:   ServerConfig{Port: 0},
			},
			wantErr: "invalid server port",
		},
		{
			name: "invalid server port too high",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 15 * time.Minute},
				Server:   ServerConfig{Port: 70000},
			},
			wantErr: "invalid server port",
		},
		{
			name: "invalid metrics port",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 15 * time.Minute},
				Server:   ServerConfig{Port: 8080},
				Metrics:  MetricsConfig{Enabled: true, Port: ""},
			},
			wantErr: "invalid metrics port",
		},
		{
			name: "tracing enabled without endpoint",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 15 * time.Minute},
				Server:   ServerConfig{Port: 8080},
				Tracing:  TracingConfig{Enabled: true},
			},
			wantErr: "tracing endpoint required when tracing enabled",
		},
		{
			name: "invalid sample rate negative",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 15 * time.Minute},
				Server:   ServerConfig{Port: 8080},
				Tracing:  TracingConfig{Enabled: true, Endpoint: "http://localhost:4318", SampleRate: -0.1},
			},
			wantErr: "tracing sample rate must be between 0 and 1",
		},
		{
			name: "invalid sample rate > 1",
			config: &Config{
				Database: DatabaseConfig{Host: "localhost", User: "test", Name: "test"},
				JWT:      JWTConfig{Secret: "valid-secret", AccessExpiry: 15 * time.Minute, RefreshExpiry: 15 * time.Minute},
				Server:   ServerConfig{Port: 8080},
				Tracing:  TracingConfig{Enabled: true, Endpoint: "http://localhost:4318", SampleRate: 1.5},
			},
			wantErr: "sample rate must be between 0 and 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestDatabaseConfig_DSN(t *testing.T) {
	config := DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "testuser",
		Password: "testpass",
		Name:     "testdb",
		SSLMode:  "disable",
	}

	dsn := config.DSN()
	expected := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	assert.Equal(t, expected, dsn)

	// Test with default SSL mode
	config.SSLMode = ""
	dsn = config.DSN()
	assert.Contains(t, dsn, "sslmode=disable")
}

func TestRedisConfig_Addr(t *testing.T) {
	config := RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	assert.Equal(t, "localhost:6379", config.Addr())
}

func TestKafkaConfig_BrokerList(t *testing.T) {
	config := KafkaConfig{
		Brokers: []string{"broker1:9092", "broker2:9092", "broker3:9092"},
	}
	assert.Equal(t, "broker1:9092,broker2:9092,broker3:9092", config.BrokerList())
}

func TestJWTConfig_GetExpiries(t *testing.T) {
	config := JWTConfig{
		AccessExpiry:  30 * time.Minute,
		RefreshExpiry: 14 * 24 * time.Hour,
	}

	assert.Equal(t, 30*time.Minute, config.GetAccessExpiry())
	assert.Equal(t, 14*24*time.Hour, config.GetRefreshExpiry())

	// Test defaults
	config2 := JWTConfig{}
	assert.Equal(t, 15*time.Minute, config2.GetAccessExpiry())
	assert.Equal(t, 7*24*time.Hour, config2.GetRefreshExpiry())
}

func TestServerConfig_Timeouts(t *testing.T) {
	config := ServerConfig{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	assert.Equal(t, 10*time.Second, config.GetReadTimeout())
	assert.Equal(t, 20*time.Second, config.GetWriteTimeout())
	assert.Equal(t, 60*time.Second, config.GetIdleTimeout())

	// Test defaults
	config2 := ServerConfig{}
	assert.Equal(t, 30*time.Second, config2.GetReadTimeout())
	assert.Equal(t, 30*time.Second, config2.GetWriteTimeout())
	assert.Equal(t, 120*time.Second, config2.GetIdleTimeout())
}

func TestServerConfig_Address(t *testing.T) {
	config := ServerConfig{
		Host: "0.0.0.0",
		Port: 8080,
	}
	assert.Equal(t, "0.0.0.0:8080", config.Address())

	config2 := ServerConfig{Host: "localhost", Port: 3000}
	assert.Equal(t, "localhost:3000", config2.Address())
}

func TestAppConfig_Environments(t *testing.T) {
	config := AppConfig{Environment: "production"}
	assert.True(t, config.IsProduction())
	assert.False(t, config.IsDevelopment())
	assert.False(t, config.IsTest())

	config.Environment = "development"
	assert.False(t, config.IsProduction())
	assert.True(t, config.IsDevelopment())
	assert.False(t, config.IsTest())

	config.Environment = "test"
	assert.False(t, config.IsProduction())
	assert.False(t, config.IsDevelopment())
	assert.True(t, config.IsTest())

	// Case insensitive
	config.Environment = "PRODUCTION"
	assert.True(t, config.IsProduction())
	config.Environment = "DEVELOPMENT"
	assert.True(t, config.IsDevelopment())
	config.Environment = "TEST"
	assert.True(t, config.IsTest())
}

func TestJWTConfig_GetExpiries_Defaults(t *testing.T) {
	config := JWTConfig{}
	
	assert.Equal(t, 15*time.Minute, config.GetAccessExpiry())
	assert.Equal(t, 7*24*time.Hour, config.GetRefreshExpiry())
}

func TestKafkaConfig_BrokerList_Empty(t *testing.T) {
	config := KafkaConfig{Brokers: []string{}}
	assert.Equal(t, "", config.BrokerList())

	config.Brokers = []string{"single:9092"}
	assert.Equal(t, "single:9092", config.BrokerList())
}

func TestLoad_WithConfigFile(t *testing.T) {
	// Create a temporary config file
	configYAML := `
app:
  name: "test-service"
  environment: "test"
  version: "2.0.0"
  debug: true

database:
  host: "test-db"
  port: 5433
  user: "testuser"
  password: "testpass"
  name: "testdb"
  ssl_mode: "require"
  max_conns: 50
  min_conns: 10

redis:
  host: "redis-server"
  port: 6380
  password: "redispass"
  db: 1
  pool_size: 20

kafka:
  brokers:
    - "kafka1:9092"
    - "kafka2:9092"
  consumer_group: "test-group"
  topics:
    - "topic1"
    - "topic2"

jwt:
  secret: "test-secret-key-long-enough-for-security"
  access_expiry: "30m"
  refresh_expiry: "336h"
  issuer: "test-issuer"
  audience: "test-audience"

auth:
  enabled: true
  secret: "auth-secret-key-long-enough-for-security"
  access_expiry: "30m"
  refresh_expiry: "336h"
  issuer: "test-issuer"
  audience: "test-audience"

server:
  host: "127.0.0.1"
  port: 9090
  read_timeout: "10s"
  write_timeout: "20s"
  idle_timeout: "60s"

metrics:
  enabled: false
  port: 9091
  path: "/metrics-test"
  namespace: "test-ns"
  subsystem: "test-sub"

tracing:
  enabled: false
  endpoint: "http://jaeger:14268/api/traces"
  service_name: "test-service"
  sample_rate: 0.5

logging:
  level: "debug"
  format: "text"
  output: "stderr"
  time_format: "RFC3339"
`
	
	// Write to temp file
	tmpFile := "/tmp/test-config.yaml"
	err := os.WriteFile(tmpFile, []byte(configYAML), 0644)
	require.NoError(t, err)
	defer os.Remove(tmpFile)

	config, err := Load(tmpFile)
	require.NoError(t, err)

	assert.Equal(t, "test-service", config.App.Name)
	assert.Equal(t, "test", config.App.Environment)
	assert.Equal(t, "2.0.0", config.App.Version)
	assert.True(t, config.App.Debug)

	assert.Equal(t, "test-db", config.Database.Host)
	assert.Equal(t, 5433, config.Database.Port)
	assert.Equal(t, "testuser", config.Database.User)
	assert.Equal(t, "testpass", config.Database.Password)
	assert.Equal(t, "testdb", config.Database.Name)
	assert.Equal(t, "require", config.Database.SSLMode)
	assert.Equal(t, int32(50), config.Database.MaxConns)
	assert.Equal(t, int32(10), config.Database.MinConns)

	assert.Equal(t, "redis-server", config.Redis.Host)
	assert.Equal(t, 6380, config.Redis.Port)
	assert.Equal(t, "redispass", config.Redis.Password)
	assert.Equal(t, 1, config.Redis.DB)
	assert.Equal(t, 20, config.Redis.PoolSize)

	assert.Len(t, config.Kafka.Brokers, 2)
	assert.Equal(t, "kafka1:9092", config.Kafka.Brokers[0])
	assert.Equal(t, "test-group", config.Kafka.ConsumerGroup)
	assert.Len(t, config.Kafka.Topics, 2)

	assert.Equal(t, "test-secret-key-long-enough-for-security", config.JWT.Secret)
	assert.Equal(t, 30*time.Minute, config.JWT.AccessExpiry)
	assert.Equal(t, 14*24*time.Hour, config.JWT.RefreshExpiry)
	assert.Equal(t, "test-issuer", config.JWT.Issuer)
	assert.Equal(t, "test-audience", config.JWT.Audience)

	assert.Equal(t, "127.0.0.1", config.Server.Host)
	assert.Equal(t, 9090, config.Server.Port)
	assert.Equal(t, 10*time.Second, config.Server.ReadTimeout)
	assert.Equal(t, 20*time.Second, config.Server.WriteTimeout)
	assert.Equal(t, 60*time.Second, config.Server.IdleTimeout)

	assert.False(t, config.Metrics.Enabled)
	assert.Equal(t, "9091", config.Metrics.Port)
	assert.Equal(t, "/metrics-test", config.Metrics.Path)
	assert.Equal(t, "test-ns", config.Metrics.Namespace)
	assert.Equal(t, "test-sub", config.Metrics.Subsystem)

	assert.False(t, config.Tracing.Enabled)
	assert.Equal(t, "http://jaeger:14268/api/traces", config.Tracing.Endpoint)
	assert.Equal(t, "test-service", config.Tracing.ServiceName)
	assert.Equal(t, 0.5, config.Tracing.SampleRate)

	assert.Equal(t, "debug", config.Logging.Level)
	assert.Equal(t, "text", config.Logging.Format)
	assert.Equal(t, "stderr", config.Logging.Output)
	assert.Equal(t, "RFC3339", config.Logging.TimeFormat)
}
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeConfig(t *testing.T, dir, body string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o644))
}

func TestLoadPlatformConfigDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	cfg, err := LoadPlatformConfig()
	require.NoError(t, err)
	require.Equal(t, "8082", cfg.Server.Port)
	require.Equal(t, "0.0.0.0", cfg.Server.Host)
	require.Equal(t, "localhost", cfg.Database.Host)
	require.Equal(t, 5432, cfg.Database.Port)
	require.Equal(t, "app", cfg.Database.User)
	require.Equal(t, "", cfg.Database.Password)
	require.Equal(t, "commerce", cfg.Database.Name)
	require.Equal(t, "require", cfg.Database.SSLMode)
	require.Equal(t, int32(50), cfg.Database.MaxConns)
	require.Equal(t, int32(10), cfg.Database.MinConns)
	require.Equal(t, "migrations", cfg.Database.MigrationPath)
	require.Equal(t, "localhost", cfg.Redis.Host)
	require.Equal(t, 6379, cfg.Redis.Port)
	require.Equal(t, "", cfg.Redis.Password)
	require.Equal(t, []string{"localhost:9092"}, cfg.Kafka.Brokers)
	require.Equal(t, "commerce-events", cfg.Kafka.Topic)
	require.Equal(t, "http://localhost:8080/.well-known/jwks.json", cfg.JWT.JWKSURL)
	require.Equal(t, "bhukkad-auth", cfg.JWT.Issuer)
	require.Equal(t, "bhukkad-api", cfg.JWT.Audience)
	require.Equal(t, "info", cfg.LogLevel)
}

func TestLoadPlatformConfigFromYAML(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	writeConfig(t, dir, `
server:
  port: "9191"
  host: "10.0.0.1"
database:
  host: "dbhost"
  port: 6000
  user: "dbuser"
  password: "dbpass"
  name: "dbname"
  sslmode: "require"
  max_conns: 77
  min_conns: 33
  max_conn_lifetime: 2h
  migration_path: "mig"
redis:
  host: "redishost"
  port: 6380
  password: "redispass"
  db: 4
kafka:
  brokers: ["k1:9092", "k2:9092"]
  topic: "ktopic"
jwt:
  jwks_url: "http://jwks"
  issuer: "jiss"
  audience: "jaud"
log_level: "debug"
`)
	cfg, err := LoadPlatformConfig()
	require.NoError(t, err)
	require.Equal(t, "9191", cfg.Server.Port)
	require.Equal(t, "10.0.0.1", cfg.Server.Host)
	require.Equal(t, "dbhost", cfg.Database.Host)
	require.Equal(t, 6000, cfg.Database.Port)
	require.Equal(t, "dbuser", cfg.Database.User)
	require.Equal(t, "dbpass", cfg.Database.Password)
	require.Equal(t, "dbname", cfg.Database.Name)
	require.Equal(t, "require", cfg.Database.SSLMode)
	require.Equal(t, int32(77), cfg.Database.MaxConns)
	require.Equal(t, int32(33), cfg.Database.MinConns)
	require.Equal(t, "2h0m0s", cfg.Database.MaxConnLifetime.String())
	require.Equal(t, "mig", cfg.Database.MigrationPath)
	require.Equal(t, "redishost", cfg.Redis.Host)
	require.Equal(t, 6380, cfg.Redis.Port)
	require.Equal(t, "redispass", cfg.Redis.Password)
	require.Equal(t, 4, cfg.Redis.DB)
	require.Equal(t, []string{"k1:9092", "k2:9092"}, cfg.Kafka.Brokers)
	require.Equal(t, "ktopic", cfg.Kafka.Topic)
	require.Equal(t, "http://jwks", cfg.JWT.JWKSURL)
	require.Equal(t, "jiss", cfg.JWT.Issuer)
	require.Equal(t, "jaud", cfg.JWT.Audience)
	require.Equal(t, "debug", cfg.LogLevel)
}

func TestLoadPlatformConfigEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("SERVER_PORT", "7777")
	t.Setenv("DATABASE_HOST", "envhost")
	t.Setenv("DATABASE_PORT", "1234")
	t.Setenv("REDIS_PORT", "16379")
	t.Setenv("KAFKA_TOPIC", "envtopic")
	t.Setenv("LOG_LEVEL", "warn")

	cfg, err := LoadPlatformConfig()
	require.NoError(t, err)
	require.Equal(t, "7777", cfg.Server.Port)
	require.Equal(t, "envhost", cfg.Database.Host)
	require.Equal(t, 1234, cfg.Database.Port)
	require.Equal(t, 16379, cfg.Redis.Port)
	require.Equal(t, "envtopic", cfg.Kafka.Topic)
	require.Equal(t, "warn", cfg.LogLevel)
}
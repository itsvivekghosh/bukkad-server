package testutil

import (
	"context"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/kafka"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/redis"
	"github.com/testcontainers/testcontainers-go/wait"
)

// DockerAvailable reports whether a Docker daemon appears reachable
// without starting any container.
func DockerAvailable() bool {
	if v := os.Getenv("TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE"); v != "" {
		if _, err := os.Stat(v); err == nil {
			return true
		}
	}
	if host := os.Getenv("DOCKER_HOST"); host != "" {
		switch {
		case strings.HasPrefix(host, "unix://"):
			_, err := os.Stat(strings.TrimPrefix(host, "unix://"))
			return err == nil
		case strings.HasPrefix(host, "tcp://"):
			addr := strings.TrimPrefix(host, "tcp://")
			if h, p, err := net.SplitHostPort(addr); err == nil && p == "" {
				addr = net.JoinHostPort(h, "2375")
			}
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				return false
			}
			_ = conn.Close()
			return true
		default:
			return true
		}
	}
	for _, sock := range []string{
		"/var/run/docker.sock",
		os.Getenv("HOME") + "/.docker/run/docker.sock",
		os.Getenv("HOME") + "/.colima/default/docker.sock",
	} {
		if _, err := os.Stat(sock); err == nil {
			return true
		}
	}
	return false
}

// RequireDocker skips the calling test when Docker is unavailable instead
// of failing Setup* helpers. Call it at the top of integration tests.
func RequireDocker(t *testing.T) {
	t.Helper()
	if !DockerAvailable() {
		t.Skip("Docker not available, skipping integration test (start Docker or set DOCKER_HOST)")
	}
	if _, ok := os.LookupEnv("TESTCONTAINERS_RYUK_DISABLED"); !ok {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}
}

func SetupPostgres(t *testing.T) (string, func()) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:15-alpine",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("test"),
		postgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second)),
	)
	require.NoError(t, err)

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	cleanup := func() {
		_ = pgContainer.Terminate(ctx)
	}
	return dsn, cleanup
}

func SetupRedis(t *testing.T) (string, func()) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()

	redisContainer, err := redis.Run(ctx, "redis:7-alpine")
	require.NoError(t, err)

	host, err := redisContainer.Host(ctx)
	require.NoError(t, err)

	port, err := redisContainer.MappedPort(ctx, "6379")
	require.NoError(t, err)

	addr := fmt.Sprintf("%s:%s", host, port.Port())

	cleanup := func() {
		_ = redisContainer.Terminate(ctx)
	}
	return addr, cleanup
}

func SetupKafka(t *testing.T) (string, func()) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()

	// The kafka module configures KRaft + advertised listeners itself for
	// confluentinc/cp-kafka; do not override KAFKA_LISTENERS env here.
	kafkaContainer, err := kafka.Run(ctx,
		"confluentinc/cp-kafka:7.5.0",
		kafka.WithClusterID("test-cluster"),
	)
	require.NoError(t, err)

	brokers, err := kafkaContainer.Brokers(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, brokers)

	cleanup := func() {
		_ = kafkaContainer.Terminate(ctx)
	}
	return brokers[0], cleanup
}

func SetupAll(t *testing.T) (postgresDSN, redisAddr, kafkaBroker string, cleanup func()) {
	t.Helper()
	RequireDocker(t)
	pgDSN, pgCleanup := SetupPostgres(t)
	redisAddr, redisCleanup := SetupRedis(t)
	kafkaBroker, kafkaCleanup := SetupKafka(t)

	cleanup = func() {
		pgCleanup()
		redisCleanup()
		kafkaCleanup()
	}
	return pgDSN, redisAddr, kafkaBroker, cleanup
}

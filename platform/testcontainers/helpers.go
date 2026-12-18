package testcontainers

import (
	"context"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// DockerAvailable reports whether a Docker daemon appears reachable,
// without starting any container. Checks DOCKER_HOST first, then the
// default Unix sockets.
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
			if _, port, err := net.SplitHostPort(addr); err == nil && port == "" {
				addr += ":2375"
			}
			conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
			if err != nil {
				return false
			}
			_ = conn.Close()
			return true
		default:
			return true // unknown scheme (npipe/ssh): assume available, let caller fail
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

// RequireDocker skips the test when no Docker daemon is reachable.
// Integration tests must call this (directly or via WithTestContainers)
// instead of failing when containers cannot start.
func RequireDocker(t *testing.T) {
	t.Helper()
	if !DockerAvailable() {
		t.Skip("Docker not available, skipping integration test (start Docker or set DOCKER_HOST)")
	}
}

// SkipIfDockerNotAvailable skips the test if Docker is not available.
// Kept for backwards compatibility; this no longer starts a probe container.
func SkipIfDockerNotAvailable(t *testing.T) {
	t.Helper()
	RequireDocker(t)
}

// WithTestContainers runs a test with all test containers started.
func WithTestContainers(t *testing.T, fn func(ctx context.Context, tc *TestContainers)) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()
	tc := NewTestContainers(ctx, t)
	defer tc.Cleanup(context.Background())
	fn(context.Background(), tc)
}

// WithPostgres runs a test with only PostgreSQL started (cheaper/faster
// than the full stack; preferred for repository tests).
func WithPostgres(t *testing.T, fn func(ctx context.Context, tc *TestContainers)) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()
	tc := NewPostgresOnly(ctx, t)
	defer tc.Cleanup(context.Background())
	fn(context.Background(), tc)
}

// WithRedis runs a test with only Redis started.
func WithRedis(t *testing.T, fn func(ctx context.Context, tc *TestContainers)) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()
	tc := NewRedisOnly(ctx, t)
	defer tc.Cleanup(context.Background())
	fn(context.Background(), tc)
}

// WithKafka runs a test with only Kafka (KRaft) started.
func WithKafka(t *testing.T, fn func(ctx context.Context, tc *TestContainers)) {
	t.Helper()
	RequireDocker(t)
	ctx := context.Background()
	tc := NewKafkaOnly(ctx, t)
	defer tc.Cleanup(context.Background())
	fn(context.Background(), tc)
}

// TestContainerConfig holds configuration for test containers.
type TestContainerConfig struct {
	PostgresImage string
	RedisImage    string
	KafkaImage    string
	Timeout       time.Duration
}

// DefaultTestContainerConfig returns default configuration.
func DefaultTestContainerConfig() TestContainerConfig {
	return TestContainerConfig{
		PostgresImage: "postgres:15-alpine",
		RedisImage:    "redis:7-alpine",
		KafkaImage:    "confluentinc/cp-kafka:7.5.0",
		Timeout:       60 * time.Second,
	}
}

// envDuration parses a duration env var with a fallback.
func envDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
		if n, err := strconv.Atoi(v); err == nil {
			return time.Duration(n) * time.Second
		}
	}
	return def
}

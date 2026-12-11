package testcontainers

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
)

// WithTestContainers runs a test with all test containers started
func WithTestContainers(t *testing.T, fn func(ctx context.Context, tc *TestContainers)) {
	ctx := context.Background()
	tc := NewTestContainers(ctx, t)
	defer tc.Cleanup(context.Background())

	fn(context.Background(), tc)
}

// SkipIfDockerNotAvailable skips the test if Docker is not available
func SkipIfDockerNotAvailable(t *testing.T) {
	ctx := context.Background()
	_, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image: "docker:latest",
			Cmd:   []string{"version"},
		},
		Started: true,
	})
	if err != nil {
		t.Skip("Docker not available, skipping integration test")
	}
}

// TestContainerConfig holds configuration for test containers
type TestContainerConfig struct {
	PostgresImage string
	RedisImage    string
	KafkaImage    string
	Timeout       time.Duration
}

// DefaultTestContainerConfig returns default configuration
func DefaultTestContainerConfig() TestContainerConfig {
	return TestContainerConfig{
		PostgresImage: "postgres:16-alpine",
		RedisImage:    "redis:7-alpine",
		KafkaImage:    "confluentinc/cp-kafka:7.5.0",
		Timeout:       60 * time.Second,
	}
}
//go:build integration

// Standalone integration test (no testcontainers, no CGO). Connects to a real
// Postgres started via docker-compose.integration.yml and verifies the platform
// migration runner applies the identity baseline schema idempotently.
//
// Run:
//
//	docker compose -f docker-compose.integration.yml up -d
//	CGO_ENABLED=0 go test -tags=integration ./test/integration/... -v
package integration

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityMigrations(t *testing.T) {
	cfg := database.DatabaseConfig{
		Host:            "localhost",
		Port:            5432,
		User:            "bhukkad",
		Password:        "bhukkad",
		Name:            "bhukkad",
		SSLMode:         "disable",
		MaxConns:        5,
		MinConns:        1,
		MaxConnLifetime: time.Hour,
		MaxConnIdleTime: 10 * time.Minute,
	}

	pool, err := database.NewPoolFromConfig(context.Background(), cfg)
	require.NoError(t, err)
	defer pool.Close()

	runner := database.NewMigrationRunner(pool, "../../migrations")
	require.NoError(t, runner.Run(context.Background()))

	var count int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM users`).Scan(&count))
	assert.Equal(t, 0, count)

	// Idempotent re-run must not error.
	require.NoError(t, runner.Run(context.Background()))
}
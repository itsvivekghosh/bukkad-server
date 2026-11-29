//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/stretchr/testify/require"
)

func TestServiceMigrations(t *testing.T) {
	cfg := database.DatabaseConfig{
		Host: "localhost", Port: 5432, User: "bhukkad", Password: "bhukkad",
		Name: "bhukkad", SSLMode: "disable", MaxConns: 5, MinConns: 1,
		MaxConnLifetime: time.Hour, MaxConnIdleTime: 10 * time.Minute,
	}
	pool, err := database.NewPoolFromConfig(context.Background(), cfg)
	require.NoError(t, err)
	defer pool.Close()
	runner := database.NewMigrationRunner(pool, "../../migrations")
	require.NoError(t, runner.Run(context.Background()))
	require.NoError(t, runner.Run(context.Background()))
}

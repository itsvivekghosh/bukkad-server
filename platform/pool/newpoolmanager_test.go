package pool

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NewPoolManager with an unreachable host: pgxpool creation is lazy, warmup
// Acquire fails and breaks, manager is returned. We deliberately do NOT call
// Close() here: collectMetrics only checks closed on its 30s ticker, so
// Close() blocks ~30s (documented bug, see report).
func TestNewPoolManagerUnreachableDefaultsApplied(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pm, err := NewPoolManager(ctx, PoolConfig{
		Host: "127.0.0.1", Port: 1, User: "u", Password: "p", Database: "db", SSLMode: "disable",
		MinConns: 1,
	})
	if err != nil {
		// Some environments fail pool creation eagerly; either outcome is
		// acceptable, but a returned manager must have defaults applied.
		t.Skipf("pool creation failed eagerly (acceptable): %v", err)
	}
	require.NotNil(t, pm)
	assert.Greater(t, pm.config.MaxConns, int32(0))
	assert.Greater(t, pm.config.MaxConnLifetime, time.Duration(0))
	assert.Greater(t, pm.config.MaxConnIdleTime, time.Duration(0))
	assert.Greater(t, pm.config.HealthCheckPeriod, time.Duration(0))
	assert.Empty(t, pm.replicas)
	// GetStats delegates without touching a live DB connection.
	_, _, _, _, _, _, _, _, _, _ = pm.GetStats()
	assert.Empty(t, pm.GetReplicaStats())
	// Acquire against unreachable DB fails and records stats.
	actx, acancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer acancel()
	_, aerr := pm.Acquire(actx)
	assert.Error(t, aerr)
	_, _, _, _, empty, canceled, _, _, _, _ := pm.GetStats()
	assert.True(t, empty+canceled >= 1)
	// QueryRow returns errorRow on acquire failure.
	row := pm.QueryRow(actx, "SELECT 1")
	var n int
	assert.Error(t, row.Scan(&n))
	row2 := pm.QueryRow(actx, "SELECT 1")
	assert.Error(t, row2.Scan())
	// Exec / Query record query error on acquire failure.
	_, err = pm.Exec(actx, "SELECT 1")
	assert.Error(t, err)
	_, err = pm.Query(actx, "SELECT 1")
	assert.Error(t, err)
	// AcquireRead with no replicas falls back to primary Acquire.
	_, err = pm.AcquireRead(actx)
	assert.Error(t, err)
}

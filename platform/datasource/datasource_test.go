package datasource

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestReadReplicaContext(t *testing.T) {
	ctx := context.Background()

	// Default context should not use read replica
	assert.False(t, IsReadReplicaContext(ctx))

	// Context with read replica
	ctx = UseReadReplica(ctx)
	assert.True(t, IsReadReplicaContext(ctx))

	// Nested context
	ctx2 := context.WithValue(ctx, "other", "value")
	assert.True(t, IsReadReplicaContext(ctx2))
}

func TestShardContext(t *testing.T) {
	ctx := context.Background()

	// Default context should not have shard key
	key, ok := GetShardKey(ctx)
	assert.False(t, ok)
	assert.Empty(t, key)

	// Context with shard key
	ctx = WithShardKey(ctx, "tenant-123")
	key, ok = GetShardKey(ctx)
	assert.True(t, ok)
	assert.Equal(t, "tenant-123", key)
}

func TestShardRouter(t *testing.T) {
	// This test requires database connections - skipping for now
	t.Skip("Requires database connections")
}

func TestDynamicPoolConfig(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// This test requires a real pool - skipping for now
	t.Skip("Requires database pool")

	config := NewDynamicPoolConfig(DynamicPoolConfigOptions{
		MinConns:           5,
		MaxConns:           20,
		TargetUtilization:  0.7,
		ScaleUpThreshold:   0.8,
		ScaleDownThreshold: 0.3,
		CheckInterval:      100 * time.Millisecond,
		Logger:             logger,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config.Start(ctx)
	time.Sleep(200 * time.Millisecond)
	config.Stop()

	min, max := config.GetCurrentConfig()
	assert.Equal(t, int32(5), min)
	assert.Equal(t, int32(20), max)
}

func TestMultiPoolDataSource(t *testing.T) {
	// This test requires database connections - skipping for now
	t.Skip("Requires database connections")
}

package client

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockConn struct {
	*grpc.ClientConn
	state connectivity.State
}

func (m *mockConn) GetState() connectivity.State {
	return m.state
}

func TestNewClientPool_DefaultConfig(t *testing.T) {
	cfg := PoolConfig{
		Target: "localhost:50051",
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)
	require.NotNil(t, pool)
	assert.Equal(t, 10, pool.maxConns)

	pool.Close()
}

func TestNewClientPool_CustomConfig(t *testing.T) {
	cfg := PoolConfig{
		Target:              "localhost:50051",
		MaxConns:            20,
		MinConns:            5,
		HealthCheckInterval: 10 * time.Second,
		IdleTimeout:         2 * time.Minute,
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)
	require.NotNil(t, pool)
	assert.Equal(t, 20, pool.maxConns)

	pool.Close()
}

func TestNewClientPool_Defaults(t *testing.T) {
	cfg := PoolConfig{
		Target: "localhost:50051",
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)
	require.NotNil(t, pool)

	// Test defaults
	assert.Equal(t, 10, pool.maxConns)

	pool.Close()
}

func TestClientPool_Get_Put(t *testing.T) {
	cfg := PoolConfig{
		Target:   "localhost:50051",
		MaxConns: 2,
		MinConns: 1,
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)
	defer pool.Close()

	ctx := context.Background()

	// Get a connection
	conn, err := pool.Get(ctx)
	require.NoError(t, err)
	require.NotNil(t, conn)

	// Put it back
	pool.Put(conn)

	// Get again
	conn2, err := pool.Get(ctx)
	require.NoError(t, err)
	require.NotNil(t, conn2)

	pool.Put(conn2)
}

func TestClientPool_Stats(t *testing.T) {
	cfg := PoolConfig{
		Target:   "localhost:50051",
		MaxConns: 10,
		MinConns: 2,
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)

	stats := pool.Stats()
	assert.Equal(t, 10, stats.MaxConns)
	assert.Equal(t, 2, stats.CurrentConns)
	assert.False(t, stats.Closed)

	pool.Close()
}

func TestClientPool_Close(t *testing.T) {
	cfg := PoolConfig{
		Target:   "localhost:50051",
		MaxConns: 5,
		MinConns: 2,
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)

	err = pool.Close()
	require.NoError(t, err)

	stats := pool.Stats()
	assert.True(t, stats.Closed)

	// Double close should be safe
	err = pool.Close()
	require.NoError(t, err)
}

func TestClientPool_HealthCheck(t *testing.T) {
	cfg := PoolConfig{
		Target:              "localhost:50051",
		MaxConns:            2,
		MinConns:            1,
		HealthCheckInterval: 100 * time.Millisecond,
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)

	// Give health check time to run
	time.Sleep(200 * time.Millisecond)

	pool.Close()
}

func TestPoolConfig_Defaults(t *testing.T) {
	cfg := PoolConfig{
		Target: "localhost:50051",
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)

	// Check defaults were applied
	assert.Equal(t, 10, pool.maxConns)

	pool.Close()
}

func TestClientPool_ConcurrentAccess(t *testing.T) {
	cfg := PoolConfig{
		Target:   "localhost:50051",
		MaxConns: 5,
		MinConns: 2,
	}
	pool, err := NewClientPool(cfg)
	require.NoError(t, err)

	done := make(chan error, 10)
	for i := 0; i < 10; i++ {
		go func() {
			ctx := context.Background()
			conn, err := pool.Get(ctx)
			if err != nil {
				done <- err
				return
			}
			// Simulate some work
			time.Sleep(10 * time.Millisecond)
			pool.Put(conn)
			done <- nil
		}()
	}

	for i := 0; i < 10; i++ {
		err := <-done
		require.NoError(t, err)
	}

	pool.Close()
}
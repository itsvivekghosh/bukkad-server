package worker_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bhukkad/platform/database/gormx/plugin"
	"github.com/bhukkad/platform/worker"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWorkerPool(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 5, 10)
	defer p.Stop()
	
	stats := p.Stats()
	assert.Equal(t, 5, stats.Workers)
	assert.Equal(t, 10, stats.QueueDepth)
}

func TestWorkerPool_Submit(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 2, 10)
	defer p.Stop()
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	defer cancel()
	
	var counter int32
	err := p.Submit(func(ctx context.Context) error {
		atomic.AddInt32(&counter, 1)
		return nil
	})
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&counter))
}

func TestWorkerPool_SubmitWithError(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 2, 10)
	defer p.Stop()
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	defer cancel()
	
	err := p.Submit(func(ctx context.Context) error {
		return assert.AnError
	})
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	stats := p.Stats()
	assert.Equal(t, int64(1), stats.Failed)
}

func TestWorkerPool_SubmitWithPanic(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 2, 10)
	defer p.Stop()
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	defer cancel()
	
	var completed int32
	err := p.Submit(func(ctx context.Context) error {
		panic("test panic")
	})
	require.NoError(t, err)
	
	err = p.Submit(func(ctx context.Context) error {
		atomic.AddInt32(&completed, 1)
		return nil
	})
	require.NoError(t, err)
	
	time.Sleep(100 * time.Millisecond)
	assert.Equal(t, int32(1), atomic.LoadInt32(&completed))
}

func TestWorkerPool_SubmitAfterStop(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	cancel()
	p.Stop()
	
	err := p.Submit(func(ctx context.Context) error { return nil })
	assert.Error(t, err)
}

func TestWorkerPool_SubmitQueueFull(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 1, 2)
	defer p.Stop()
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	defer cancel()
	
	done := make(chan struct{})
	err := p.Submit(func(ctx context.Context) error {
		<-done
		return nil
	})
	require.NoError(t, err)
	
	err = p.Submit(func(ctx context.Context) error { return nil })
	require.NoError(t, err)
	
	err = p.Submit(func(ctx context.Context) error { return nil })
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "queue full")
	
	close(done)
}

func TestWorkerPool_SubmitWithTenant(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 2, 10)
	defer p.Stop()
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	defer cancel()
	
	tenantID := uuid.New()
	
	var capturedTenantID uuid.UUID
	err := p.SubmitWithTenant(ctx, tenantID, func(ctx context.Context) error {
		capturedTenantID = plugin.GetTenantID(ctx)
		return nil
	})
	assert.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, tenantID, capturedTenantID)
}

func TestWorkerPool_Stats(t *testing.T) {
	p := worker.NewWorkerPool("test-pool", 2, 10)
	defer p.Stop()
	
	ctx, cancel := context.WithCancel(context.Background())
	p.Start(ctx)
	defer cancel()
	
	stats := p.Stats()
	assert.Equal(t, 2, stats.Workers)
	assert.Equal(t, 10, stats.QueueDepth)
}

func TestErrPoolStopped(t *testing.T) {
	assert.Error(t, worker.ErrPoolStopped)
	assert.Equal(t, "worker pool stopped", worker.ErrPoolStopped.Error())
}

func TestErrQueueFull(t *testing.T) {
	assert.Error(t, worker.ErrQueueFull)
	assert.Equal(t, "worker pool queue full", worker.ErrQueueFull.Error())
}

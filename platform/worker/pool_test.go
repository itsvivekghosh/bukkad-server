package worker

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
	
	"github.com/bhukkad/platform/database/gormx/plugin"
)

func TestNewWorkerPool(t *testing.T) {
	tests := []struct {
		name       string
		workers    int
		queueDepth int
		wantWorkers int
		wantQueue   int
	}{
		{"default values", 0, 0, 0, 0}, // Will use defaults
		{"custom values", 8, 1000, 8, 1000},
		{"negative workers", -1, 100, 0, 100}, // Will use defaults
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = zaptest.NewLogger(t)
			pool := NewWorkerPool(tt.name, tt.workers, tt.queueDepth)
			defer pool.Stop()

			// Verify pool configuration
			assert.Equal(t, tt.name, pool.name)
			if tt.workers > 0 {
				assert.Equal(t, tt.workers, pool.workers)
			}
			if tt.queueDepth > 0 {
				assert.Equal(t, tt.queueDepth, pool.queueDepth)
			}
		})
	}
}

func TestWorkerPool_StartStop(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 4, 100)
	
	ctx, cancel := context.WithCancel(context.Background())
	
	pool.Start(ctx)
	
	// Give workers time to start
	time.Sleep(10 * time.Millisecond)
	
	stats := pool.Stats()
	assert.Equal(t, "test", stats.Name)
	assert.Equal(t, 4, stats.Workers)
	assert.Equal(t, 100, stats.QueueDepth)
	assert.Equal(t, int64(0), stats.ActiveJobs)
	assert.Equal(t, int64(0), stats.Completed)
	assert.Equal(t, int64(0), stats.Failed)
	
	cancel()
	pool.Stop()
	
	// Verify stats after stop
	stats = pool.Stats()
	assert.Equal(t, int64(0), stats.ActiveJobs)
}

func TestWorkerPool_Submit(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Test successful submit
	var counter int32
	job := func(ctx context.Context) error {
		atomic.AddInt32(&counter, 1)
		return nil
	}
	
	err := pool.Submit(job)
	require.NoError(t, err)
	
	// Wait for job to complete
	time.Sleep(50 * time.Millisecond)
	
	assert.Equal(t, int32(1), atomic.LoadInt32(&counter))
	assert.Equal(t, int64(1), pool.Stats().Completed)
}

func TestWorkerPool_Submit_MultipleJobs(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 4, 100)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	var counter int32
	job := func(ctx context.Context) error {
		atomic.AddInt32(&counter, 1)
		return nil
	}
	
	// Submit multiple jobs
	for i := 0; i < 20; i++ {
		err := pool.Submit(job)
		require.NoError(t, err)
	}
	
	// Wait for jobs to complete
	time.Sleep(200 * time.Millisecond)
	
	assert.Equal(t, int32(20), atomic.LoadInt32(&counter))
	assert.Equal(t, int64(20), pool.Stats().Completed)
}

func TestWorkerPool_Submit_Error(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 1, 1)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Fill the queue
	slowJob := func(ctx context.Context) error {
		time.Sleep(100 * time.Millisecond)
		return nil
	}
	
	err := pool.Submit(slowJob)
	require.NoError(t, err)
	
	// Try to submit when queue is full
	err = pool.Submit(func(ctx context.Context) error { return nil })
	assert.ErrorIs(t, err, ErrQueueFull)
}

func TestWorkerPool_Submit_Stopped(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	cancel()
	pool.Stop()
	
	// Try to submit after stop
	err := pool.Submit(func(ctx context.Context) error { return nil })
	assert.ErrorIs(t, err, ErrPoolStopped)
}

func TestWorkerPool_SubmitWithTenant(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	tenantID := uuid.New()
	var receivedTenantID uuid.UUID
	
	job := func(ctx context.Context) error {
		receivedTenantID = plugin.GetTenantID(ctx)
		return nil
	}
	
	err := pool.SubmitWithTenant(ctx, tenantID, job)
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	
	assert.Equal(t, tenantID, receivedTenantID)
}

func TestWorkerPool_SubmitWait(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Submit with context that doesn't cancel
	err := pool.SubmitWait(ctx, func(ctx context.Context) error { return nil })
	require.NoError(t, err)
	
	// Submit with cancelled context - should return error immediately
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	err = pool.SubmitWait(ctx2, func(ctx context.Context) error { return nil })
	// SubmitWait checks context before submitting to queue
	assert.Error(t, err)
}

func TestWorkerPool_JobPanicRecovery(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Submit job that panics
	err := pool.Submit(func(ctx context.Context) error {
		panic("test panic")
	})
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	
	stats := pool.Stats()
	assert.Equal(t, int64(1), stats.Failed)
	assert.Equal(t, int64(0), stats.Completed)
}

func TestWorkerPool_JobError(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Submit job that returns error
	err := pool.Submit(func(ctx context.Context) error {
		return errors.New("test error")
	})
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	
	stats := pool.Stats()
	assert.Equal(t, int64(1), stats.Failed)
	assert.Equal(t, int64(0), stats.Completed)
}

func TestWorkerPool_ConcurrentSubmit(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 8, 1000)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	var wg sync.WaitGroup
	var counter int32
	
	job := func(ctx context.Context) error {
		atomic.AddInt32(&counter, 1)
		return nil
	}
	
	// Submit from multiple goroutines
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				pool.Submit(job)
			}
		}()
	}
	
	wg.Wait()
	time.Sleep(200 * time.Millisecond)
	
	assert.Equal(t, int32(500), atomic.LoadInt32(&counter))
	assert.Equal(t, int64(500), pool.Stats().Completed)
}

func TestWorkerPool_Stats(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 4, 100)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Initial stats
	stats := pool.Stats()
	assert.Equal(t, "test", stats.Name)
	assert.Equal(t, 4, stats.Workers)
	assert.Equal(t, 100, stats.QueueDepth)
	assert.Equal(t, int64(0), stats.ActiveJobs)
	assert.Equal(t, int64(0), stats.Completed)
	assert.Equal(t, int64(0), stats.Failed)
	assert.Equal(t, 0, stats.QueueLength)
	
	// Submit some jobs
	for i := 0; i < 5; i++ {
		pool.Submit(func(ctx context.Context) error { return nil })
	}
	
	time.Sleep(50 * time.Millisecond)
	
	stats = pool.Stats()
	assert.Equal(t, int64(5), stats.Completed)
}

func TestWorkerPool_ContextCancellation(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	
	// Submit a long-running job
	done := make(chan struct{})
	pool.Submit(func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			close(done)
			return ctx.Err()
		case <-time.After(1 * time.Second):
		}
		return nil
	})
	
	// Cancel context immediately
	cancel()
	
	// Wait for job to notice cancellation
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Job did not respond to cancellation")
	}
	
	pool.Stop()
}

func TestWorkerPool_NilJob(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Submit nil job - should not panic but will be counted as failure
	err := pool.Submit(nil)
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	
	// Nil job causes panic which is recovered and counted as failure
	stats := pool.Stats()
	assert.Equal(t, int64(1), stats.Failed)
	assert.Equal(t, int64(0), stats.Completed)
}

func TestWorkerPool_ZeroWorkers(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 0, 0)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Should use default workers (CPU * 2)
	stats := pool.Stats()
	assert.Greater(t, stats.Workers, 0)
	
	err := pool.Submit(func(ctx context.Context) error { return nil })
	require.NoError(t, err)
	
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, int64(1), pool.Stats().Completed)
}

func TestWorkerPool_LargeQueueDepth(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10000)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Submit many jobs
	var wg sync.WaitGroup
	for i := 0; i < 5000; i++ {
		wg.Add(1)
		pool.Submit(func(ctx context.Context) error {
			wg.Done()
			return nil
		})
	}
	
	wg.Wait()
	
	stats := pool.Stats()
	assert.Equal(t, int64(5000), stats.Completed)
}

func TestWorkerPool_StopWaitsForJobs(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 1, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	
	// Submit a slow job
	done := make(chan struct{})
	pool.Submit(func(ctx context.Context) error {
		time.Sleep(100 * time.Millisecond)
		close(done)
		return nil
	})
	
	// Give job time to start
	time.Sleep(10 * time.Millisecond)
	
	// Stop should wait for job to complete
	stopStart := time.Now()
	cancel()
	pool.Stop()
	stopDuration := time.Since(stopStart)
	
	// Should have waited for job (at least 50ms to account for timing variance)
	assert.GreaterOrEqual(t, stopDuration, 50*time.Millisecond)
}

func TestWorkerPool_JobDurationLogging(t *testing.T) {
	_ = zaptest.NewLogger(t)
	pool := NewWorkerPool("test", 2, 10)
	
	ctx, cancel := context.WithCancel(context.Background())
	pool.Start(ctx)
	defer func() {
		cancel()
		pool.Stop()
	}()
	
	// Submit fast job
	err := pool.Submit(func(ctx context.Context) error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	require.NoError(t, err)
	
	// Submit slow job
	err = pool.Submit(func(ctx context.Context) error {
		time.Sleep(50 * time.Millisecond)
		return nil
	})
	require.NoError(t, err)
	
	time.Sleep(100 * time.Millisecond)
	
	stats := pool.Stats()
	assert.Equal(t, int64(2), stats.Completed)
}
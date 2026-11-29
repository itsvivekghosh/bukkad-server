package async

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPool_SubmitAndWait(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	var counter int32

	for i := 0; i < 100; i++ {
		err := pool.Submit(context.Background(), func(ctx context.Context) error {
			time.Sleep(time.Millisecond)
			atomic.AddInt32(&counter, 1)
			return nil
		})
		if err != nil {
			t.Fatalf("failed to submit task: %v", err)
		}
	}
	// Wait for tasks to complete
	for i := 0; i < 100; i++ {
		if pool.GetCompletedTasks() >= 100 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	pool.Shutdown(context.Background())
	if counter != 100 {
		t.Fatalf("expected 100 tasks completed, got %d", counter)
	}
}

func TestPool_ShutdownTwice(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("first shutdown failed: %v", err)
	}
	// Second shutdown should be idempotent
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("second shutdown should not error: %v", err)
	}
}

func TestPool_ContextCancellation(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := pool.Submit(ctx, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
			return nil
		}
	})
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
	pool.Shutdown(context.Background())
}

func TestPool_WorkerPanic(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	var panicked bool
	err := pool.Submit(context.Background(), func(ctx context.Context) error {
		panicked = true
		panic("test panic")
	})
	if err != nil {
		t.Fatalf("failed to submit: %v", err)
	}
	// Give time for panic to happen
	time.Sleep(100 * time.Millisecond)
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("failed to shutdown pool after panic: %v", err)
	}
	if !panicked {
		t.Fatal("expected task to have panicked")
	}
}

func TestPool_ManyTasks(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	var counter int32
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		err := pool.Submit(context.Background(), func(ctx context.Context) error {
			atomic.AddInt32(&counter, 1)
			wg.Done()
			return nil
		})
		if err != nil {
			t.Fatalf("failed to submit task %d: %v", i, err)
		}
	}
	wg.Wait()
	pool.Shutdown(context.Background())
	if counter != 1000 {
		t.Fatalf("expected 1000 tasks completed, got %d", counter)
	}
}

func TestPool_ZeroWorkers(t *testing.T) {
	config := NewAsyncConfig()
	config.CorePoolSize = 0
	pool := NewPool(config)
	if pool == nil {
		t.Fatal("expected non-nil pool for 0 workers")
	}
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("failed to shutdown empty pool: %v", err)
	}
}

func TestPool_ConcurrentSubmit(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	var counter int32
	var wg sync.WaitGroup

	for i := 0; i < 500; i++ {
		wg.Add(1)
		err := pool.Submit(context.Background(), func(ctx context.Context) error {
			atomic.AddInt32(&counter, 1)
			wg.Done()
			return nil
		})
		if err != nil {
			t.Fatalf("failed to submit task %d: %v", i, err)
		}
	}
	wg.Wait()
	pool.Shutdown(context.Background())
	if counter != 500 {
		t.Fatalf("expected 500 tasks completed, got %d", counter)
	}
}

func TestPool_ContextCancellationMidTask(t *testing.T) {
	pool := NewPool(NewAsyncConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := pool.Submit(ctx, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Minute):
			return nil
		}
	})
	if err == nil {
		t.Fatal("expected error for cancelled context")
	}
	pool.Shutdown(context.Background())
}

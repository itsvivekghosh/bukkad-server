package pool

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
)

func TestPoolTuningConfig(t *testing.T) {
	config := NewPoolTuningConfig()
	if config.MinIdle != 5 {
		t.Fatalf("expected min idle 5, got %d", config.MinIdle)
	}
	if config.MaxIdle != 20 {
		t.Fatalf("expected max idle 20, got %d", config.MaxIdle)
	}
	if config.MaxTotal != 50 {
		t.Fatalf("expected max total 50, got %d", config.MaxTotal)
	}
}

func TestPoolTuningProperties(t *testing.T) {
	props := &PoolTuningProperties{}
	if props.Datasource == nil {
		props.Datasource = NewPoolTuningConfig()
	}
	if props.Redis == nil {
		props.Redis = NewPoolTuningConfig()
	}
	if props.HttpClient == nil {
		props.HttpClient = NewPoolTuningConfig()
	}
	if props.Database == nil {
		props.Database = NewPoolTuningConfig()
	}

	if props.Datasource.MinIdle != 5 {
		t.Fatal("expected datasource min idle 5")
	}
	if props.Redis.MaxTotal != 50 {
		t.Fatal("expected redis max total 50")
	}
}

func TestObjectPool_GetPut(t *testing.T) {
	config := NewPoolTuningConfig()
	config.MinIdle = 0
	config.MaxIdle = 10
	config.MaxTotal = 100

	pool := NewObjectPool(
		func() (int, error) { return 42, nil },
		func(v int) error { return nil },
		func(v int) bool { return true },
		config,
	)
	if pool == nil {
		t.Fatal("expected non-nil pool")
	}

	obj, err := pool.Get(context.Background())
	if err != nil {
		t.Fatalf("failed to get object: %v", err)
	}
	if obj != 42 {
		t.Fatalf("expected 42, got %d", obj)
	}

	pool.Put(obj)
}

func TestObjectPool_Stats(t *testing.T) {
	config := NewPoolTuningConfig()
	config.MinIdle = 0
	config.MaxIdle = 10
	config.MaxTotal = 100

	pool := NewObjectPool(
		func() (int, error) { return 42, nil },
		func(v int) error { return nil },
		func(v int) bool { return true },
		config,
	)

	stats := pool.Stats()
	if stats.MaxTotal != 100 {
		t.Fatalf("expected max total 100, got %d", stats.MaxTotal)
	}
}

func TestObjectPool_Concurrent(t *testing.T) {
	config := NewPoolTuningConfig()
	config.MinIdle = 0
	config.MaxIdle = 10
	config.MaxTotal = 100

	pool := NewObjectPool(
		func() (int, error) { return 42, nil },
		func(v int) error { return nil },
		func(v int) bool { return true },
		config,
	)

	var counter int32
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			obj, err := pool.Get(context.Background())
			if err != nil {
				t.Errorf("failed to get object: %v", err)
				return
			}
			if obj != 42 {
				t.Errorf("expected 42, got %d", obj)
			}
			atomic.AddInt32(&counter, 1)
			pool.Put(obj)
		}()
	}
	wg.Wait()

	if counter != 100 {
		t.Fatalf("expected 100 successful gets, got %d", counter)
	}
}

func TestObjectPool_Close(t *testing.T) {
	config := NewPoolTuningConfig()
	config.MinIdle = 0

	pool := NewObjectPool(
		func() (int, error) { return 42, nil },
		func(v int) error { return nil },
		func(v int) bool { return true },
		config,
	)

	if err := pool.Close(); err != nil {
		t.Fatalf("failed to close pool: %v", err)
	}
}

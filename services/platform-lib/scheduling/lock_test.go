package scheduling

import (
	"context"
	"sync"
	"testing"
	"time"
)

type memLockStore struct {
	mu   sync.Mutex
	data map[string]bool
}

func newMemLockStore() *memLockStore { return &memLockStore{data: map[string]bool{}} }
func (m *memLockStore) SetNX(_ context.Context, key string, _ interface{}, _ time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.data[key] {
		return false, nil
	}
	m.data[key] = true
	return true, nil
}
func (m *memLockStore) Del(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, key)
	return nil
}

func TestDistributedLock_WithLock(t *testing.T) {
	store := newMemLockStore()
	lock := NewDistributedLock(store, "test:", time.Minute)
	ran := false
	err := lock.WithLock(context.Background(), "task1", func(_ context.Context) error {
		ran = true
		return nil
	})
	if err != nil {
		t.Fatalf("withlock: %v", err)
	}
	if !ran {
		t.Fatal("expected fn to run")
	}
	// after release, re-acquire should succeed
	ok, _ := lock.Acquire(context.Background(), "task1")
	if !ok {
		t.Fatal("expected re-acquire after release")
	}
}

func TestDistributedLock_Contended(t *testing.T) {
	store := newMemLockStore()
	lock := NewDistributedLock(store, "test:", time.Minute)
	if _, err := lock.Acquire(context.Background(), "t"); err != nil {
		t.Fatal(err)
	}
	err := lock.WithLock(context.Background(), "t", func(_ context.Context) error { return nil })
	if err != ErrLockNotAcquired {
		t.Fatalf("expected ErrLockNotAcquired, got %v", err)
	}
}
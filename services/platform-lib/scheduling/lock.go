package scheduling

import (
	"context"
	"errors"
	"time"
)

// ErrLockNotAcquired is returned when a distributed lock cannot be acquired.
var ErrLockNotAcquired = errors.New("scheduling: lock not acquired")

// LockStore is the minimal Redis-like interface needed for a distributed lock.
type LockStore interface {
	// SetNX sets key to value only if key does not exist, with expiry. Returns true if set.
	SetNX(ctx context.Context, key string, value interface{}, expiry time.Duration) (bool, error)
	// Del removes the key.
	Del(ctx context.Context, key string) error
}

// DistributedLock is a Redis-backed mutual exclusion lock for scheduled tasks.
type DistributedLock struct {
	store  LockStore
	prefix string
	ttl    time.Duration
}

// NewDistributedLock creates a distributed lock.
func NewDistributedLock(store LockStore, prefix string, ttl time.Duration) *DistributedLock {
	if prefix == "" {
		prefix = "bhukkad:scheduler:lock:"
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &DistributedLock{store: store, prefix: prefix, ttl: ttl}
}

// Acquire attempts to acquire the lock for the given task ID.
func (l *DistributedLock) Acquire(ctx context.Context, taskID string) (bool, error) {
	return l.store.SetNX(ctx, l.prefix+taskID, "1", l.ttl)
}

// Release releases the lock for the given task ID.
func (l *DistributedLock) Release(ctx context.Context, taskID string) error {
	return l.store.Del(ctx, l.prefix+taskID)
}

// WithLock runs fn while holding the lock; returns ErrLockNotAcquired if busy.
func (l *DistributedLock) WithLock(ctx context.Context, taskID string, fn func(context.Context) error) error {
	ok, err := l.Acquire(ctx, taskID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrLockNotAcquired
	}
	defer func() { _ = l.Release(ctx, taskID) }()
	return fn(ctx)
}
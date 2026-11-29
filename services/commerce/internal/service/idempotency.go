package service

import (
	"context"
	"sync"
	"time"
)

// IdempotencyStore stores idempotency keys and their cached responses.
type IdempotencyStore struct {
	mu      sync.RWMutex
	entries map[string]*idempotencyEntry
	ttl     time.Duration
}

type idempotencyEntry struct {
	response  interface{}
	err       error
	createdAt time.Time
}

// NewIdempotencyStore creates an in-memory idempotency store with a TTL.
func NewIdempotencyStore(ttl time.Duration) *IdempotencyStore {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &IdempotencyStore{entries: make(map[string]*idempotencyEntry), ttl: ttl}
}

// Get returns the cached response for a key, if present and not expired.
func (s *IdempotencyStore) Get(ctx context.Context, key string) (interface{}, error, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.entries[key]
	if !ok {
		return nil, nil, false
	}
	if time.Since(e.createdAt) > s.ttl {
		return nil, nil, false
	}
	return e.response, e.err, true
}

// Set stores a response for a key.
func (s *IdempotencyStore) Set(ctx context.Context, key string, response interface{}, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[key] = &idempotencyEntry{response: response, err: err, createdAt: time.Now()}
}

// Delete removes a key (e.g., on failure to allow retry).
func (s *IdempotencyStore) Delete(ctx context.Context, key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, key)
}
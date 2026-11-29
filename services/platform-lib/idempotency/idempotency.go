package idempotency

import (
	"context"
	"sync"
	"time"
)

// Record represents an idempotency record.
type Record struct {
	Key       string    `json:"key"`
	Scope     string    `json:"scope"`
	Response  string    `json:"response,omitempty"`
	StatusCode int      `json:"status_code"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// Store provides idempotency record storage.
type Store interface {
	Get(ctx context.Context, key, scope string) (*Record, error)
	Set(ctx context.Context, record *Record) error
	Delete(ctx context.Context, key, scope string) error
}

// Manager manages idempotency keys.
type Manager struct {
	store Store
	ttl   time.Duration
	mu    sync.RWMutex
}

// NewManager creates a new idempotency manager.
func NewManager(store Store, ttl time.Duration) *Manager {
	return &Manager{
		store: store,
		ttl:   ttl,
	}
}

// Check checks if a key has been processed and returns the cached response.
func (m *Manager) Check(ctx context.Context, key, scope string) (*Record, error) {
	record, err := m.store.Get(ctx, key, scope)
	if err != nil {
		return nil, err
	}
	if record != nil && time.Now().Before(record.ExpiresAt) {
		return record, nil
	}
	return nil, nil
}

// Store stores a response for an idempotency key.
func (m *Manager) Store(ctx context.Context, key, scope, response string, statusCode int) error {
	record := &Record{
		Key:        key,
		Scope:      scope,
		Response:   response,
		StatusCode: statusCode,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(m.ttl),
	}
	return m.store.Set(ctx, record)
}

// Delete removes an idempotency key.
func (m *Manager) Delete(ctx context.Context, key, scope string) error {
	return m.store.Delete(ctx, key, scope)
}

// MemoryStore is an in-memory idempotency store.
type MemoryStore struct {
	records map[string]*Record
	mu      sync.RWMutex
}

// NewMemoryStore creates a new in-memory idempotency store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		records: make(map[string]*Record),
	}
}

// Get retrieves a record from the store.
func (s *MemoryStore) Get(ctx context.Context, key, scope string) (*Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	storeKey := key + ":" + scope
	record, ok := s.records[storeKey]
	if !ok {
		return nil, nil
	}
	if time.Now().After(record.ExpiresAt) {
		delete(s.records, storeKey)
		return nil, nil
	}
	return record, nil
}

// Set stores a record in the store.
func (s *MemoryStore) Set(ctx context.Context, record *Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	storeKey := record.Key + ":" + record.Scope
	s.records[storeKey] = record
	return nil
}

// Delete removes a record from the store.
func (s *MemoryStore) Delete(ctx context.Context, key, scope string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.records, key+":"+scope)
	return nil
}
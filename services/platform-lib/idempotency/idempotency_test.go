package idempotency

import (
	"context"
	"sync"
	"testing"
	"time"
)

type mockStore struct {
	records map[string]*Record
	mu      sync.RWMutex
}

func newMockStore() *mockStore {
	return &mockStore{
		records: make(map[string]*Record),
	}
}

func (s *mockStore) Get(ctx context.Context, key, scope string) (*Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keyStr := key + ":" + scope
	record, ok := s.records[keyStr]
	if !ok {
		return nil, nil
	}
	if time.Now().After(record.ExpiresAt) {
		delete(s.records, keyStr)
		return nil, nil
	}
	return record, nil
}

func (s *mockStore) Set(ctx context.Context, record *Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	storeKey := record.Key + ":" + record.Scope
	s.records[storeKey] = record
	return nil
}

func (s *mockStore) Delete(ctx context.Context, key, scope string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.records, key+":"+scope)
	return nil
}

func TestIdempotencyManager_CheckAndStore(t *testing.T) {
	store := newMockStore()
	m := NewManager(store, time.Minute)

	// First check should return nil (not found)
	record, err := m.Check(context.Background(), "key1", "scope1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if record != nil {
		t.Fatal("expected nil record for first check")
	}

	// Store a response
	err = m.Store(context.Background(), "key1", "scope1", "response-1", 200)
	if err != nil {
		t.Fatalf("failed to store: %v", err)
	}

	// Check should now return the stored record
	record, err = m.Check(context.Background(), "key1", "scope1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if record == nil {
		t.Fatal("expected record to be found")
	}
	if record.Response != "response-1" {
		t.Fatalf("expected response-1, got %s", record.Response)
	}
	if record.StatusCode != 200 {
		t.Fatalf("expected status 200, got %d", record.StatusCode)
	}
}

func TestIdempotencyManager_DifferentKeys(t *testing.T) {
	store := newMockStore()
	m := NewManager(store, time.Minute)

	err := m.Store(context.Background(), "key1", "scope1", "value1", 200)
	if err != nil {
		t.Fatalf("failed to store: %v", err)
	}

	err = m.Store(context.Background(), "key2", "scope1", "value2", 201)
	if err != nil {
		t.Fatalf("failed to store: %v", err)
	}

	record1, err := m.Check(context.Background(), "key1", "scope1")
	if err != nil || record1 == nil || record1.Response != "value1" {
		t.Fatal("key1 not found correctly")
	}

	record2, err := m.Check(context.Background(), "key2", "scope1")
	if err != nil || record2 == nil || record2.Response != "value2" {
		t.Fatal("key2 not found correctly")
	}

	// Different scope should be separate
	err = m.Store(context.Background(), "key1", "scope2", "value3", 202)
	if err != nil {
		t.Fatalf("failed to store: %v", err)
	}

	record3, err := m.Check(context.Background(), "key1", "scope2")
	if err != nil || record3 == nil || record3.Response != "value3" {
		t.Fatal("key1 with scope2 not found correctly")
	}
}

func TestIdempotencyManager_Delete(t *testing.T) {
	store := newMockStore()
	m := NewManager(store, time.Minute)

	err := m.Store(context.Background(), "key1", "scope1", "value1", 200)
	if err != nil {
		t.Fatalf("failed to store: %v", err)
	}

	record, err := m.Check(context.Background(), "key1", "scope1")
	if err != nil || record == nil {
		t.Fatal("key1 not found before delete")
	}

	err = m.Delete(context.Background(), "key1", "scope1")
	if err != nil {
		t.Fatalf("failed to delete: %v", err)
	}

	record, err = m.Check(context.Background(), "key1", "scope1")
	if err != nil || record != nil {
		t.Fatal("key1 should be deleted")
	}
}

func TestMemoryStore_Expiration(t *testing.T) {
	store := NewMemoryStore()

	record := &Record{
		Key:        "key1",
		Scope:      "scope1",
		Response:   "value1",
		StatusCode: 200,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(-time.Second), // Already expired
	}

	err := store.Set(context.Background(), record)
	if err != nil {
		t.Fatalf("failed to set: %v", err)
	}

	// Should return nil for expired record
	found, err := store.Get(context.Background(), "key1", "scope1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found != nil {
		t.Fatal("expected nil for expired record")
	}
}
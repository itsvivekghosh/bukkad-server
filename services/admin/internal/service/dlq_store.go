package service

import (
	"context"
	"time"
)

// DeadLetterRecord is a persisted dead-letter event.
type DeadLetterRecord struct {
	ID        string
	Topic     string
	Payload   string
	Error     string
	Attempts  int
	CreatedAt time.Time
}

// DeadLetterStore is the interface for persisting dead-letter events.
type DeadLetterStore interface {
	Save(ctx context.Context, rec *DeadLetterRecord) error
	List(ctx context.Context, offset, limit int) ([]*DeadLetterRecord, error)
	Count(ctx context.Context) (int, error)
	Delete(ctx context.Context, id string) error
}

// InMemoryDeadLetterStore is an in-memory DeadLetterStore (dev/test).
type InMemoryDeadLetterStore struct {
	records map[string]*DeadLetterRecord
	order   []string
}

// NewInMemoryDeadLetterStore creates an InMemoryDeadLetterStore.
func NewInMemoryDeadLetterStore() *InMemoryDeadLetterStore {
	return &InMemoryDeadLetterStore{records: make(map[string]*DeadLetterRecord)}
}

// Save stores a record.
func (s *InMemoryDeadLetterStore) Save(ctx context.Context, rec *DeadLetterRecord) error {
	s.records[rec.ID] = rec
	s.order = append(s.order, rec.ID)
	return nil
}

// List returns records.
func (s *InMemoryDeadLetterStore) List(ctx context.Context, offset, limit int) ([]*DeadLetterRecord, error) {
	var out []*DeadLetterRecord
	for i := offset; i < len(s.order) && len(out) < limit; i++ {
		if r, ok := s.records[s.order[i]]; ok {
			out = append(out, r)
		}
	}
	return out, nil
}

// Count returns the number of records.
func (s *InMemoryDeadLetterStore) Count(ctx context.Context) (int, error) {
	return len(s.records), nil
}

// Delete removes a record.
func (s *InMemoryDeadLetterStore) Delete(ctx context.Context, id string) error {
	delete(s.records, id)
	return nil
}
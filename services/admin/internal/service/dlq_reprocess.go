package service

import (
	"context"
	"errors"
	"sync"
)

// ErrDlqNotFound is returned when a dead-letter event is not found.
var ErrDlqNotFound = errors.New("dlq: event not found")

// DeadLetterEvent is a poison event to reprocess.
type DeadLetterEvent struct {
	ID      string
	Payload string
	Retries int
}

// DlqReprocessService reprocesses dead-letter events.
type DlqReprocessService struct {
	mu    sync.Mutex
	events map[string]*DeadLetterEvent
}

// NewDlqReprocessService creates a DLQ reprocess service.
func NewDlqReprocessService() *DlqReprocessService {
	return &DlqReprocessService{events: make(map[string]*DeadLetterEvent)}
}

// Enqueue adds a dead-letter event.
func (s *DlqReprocessService) Enqueue(e *DeadLetterEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[e.ID] = e
}

// Reprocess attempts to reprocess an event with a handler; removes on success.
func (s *DlqReprocessService) Reprocess(ctx context.Context, id string, handler func(ctx context.Context, payload string) error) error {
	s.mu.Lock()
	e, ok := s.events[id]
	if ok {
		e.Retries++
	}
	s.mu.Unlock()
	if !ok {
		return ErrDlqNotFound
	}
	if err := handler(ctx, e.Payload); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.events, id)
	s.mu.Unlock()
	return nil
}

// Count returns the number of pending dead-letter events.
func (s *DlqReprocessService) Count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}
package audit

import (
	"context"
	"encoding/json"
	"time"
	"sync"

	"github.com/google/uuid"
)

type Event struct {
	ID          uuid.UUID              `json:"id"`
	EventType   string                 `json:"event_type"`
	UserID      uuid.UUID              `json:"user_id"`
	TenantID    uuid.UUID              `json:"tenant_id"`
	Resource    string                 `json:"resource"`
	Action      string                 `json:"action"`
	ResourceID  string                 `json:"resource_id"`
	Details     map[string]interface{} `json:"details"`
	IP          string                 `json:"ip"`
	UserAgent   string                 `json:"user_agent"`
	Timestamp   time.Time              `json:"timestamp"`
	CreatedAt   time.Time              `json:"created_at"`
}

type Logger interface {
	Log(ctx context.Context, event *Event) error
	Query(ctx context.Context, filter AuditFilter) ([]*Event, int64, error)
}

type AuditFilter struct {
	EventType   string
	UserID      uuid.UUID
	TenantID    uuid.UUID
	Resource    string
	Action      string
	From        time.Time
	To          time.Time
	Page        int
	PageSize    int
}

type InMemoryLogger struct {
	events []Event
	mu     sync.RWMutex
}

func NewInMemoryLogger() *InMemoryLogger {
	return &InMemoryLogger{
		events: make([]Event, 0),
	}
}

func (l *InMemoryLogger) Log(ctx context.Context, event *Event) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}
	if event.Details == nil {
		event.Details = make(map[string]interface{})
	}

	l.events = append(l.events, *event)
	return nil
}

func (l *InMemoryLogger) Query(ctx context.Context, filter AuditFilter) ([]*Event, int64, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var result []*Event
	for _, event := range l.events {
		if filter.EventType != "" && event.EventType != filter.EventType {
			continue
		}
		if filter.UserID != uuid.Nil && event.UserID != filter.UserID {
			continue
		}
		if filter.TenantID != uuid.Nil && event.TenantID != filter.TenantID {
			continue
		}
		if filter.Resource != "" && event.Resource != filter.Resource {
			continue
		}
		if filter.Action != "" && event.Action != filter.Action {
			continue
		}
		if !filter.From.IsZero() && event.Timestamp.Before(filter.From) {
			continue
		}
		if !filter.To.IsZero() && event.Timestamp.After(filter.To) {
			continue
		}
		result = append(result, &event)
	}

	total := int64(len(result))

	// Apply pagination
	start := (filter.Page - 1) * filter.PageSize
	end := start + filter.PageSize
	if start >= len(result) {
		return []*Event{}, total, nil
	}
	if end > len(result) {
		end = len(result)
	}

	return result[start:end], total, nil
}

func (l *InMemoryLogger) Close() error {
	return nil
}

func NewEvent() *Event {
	return &Event{
		ID:        uuid.New(),
		Timestamp: time.Now(),
		Details:   make(map[string]interface{}),
	}
}

func (e *Event) SetDetail(key string, value interface{}) {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
}

func (e *Event) GetDetail(key string) (interface{}, bool) {
	if e.Details == nil {
		return nil, false
	}
	value, ok := e.Details[key]
	return value, ok
}

func (e *Event) MarshalJSON() ([]byte, error) {
	type Alias Event
	return json.Marshal(&struct {
		*Alias
		Timestamp string `json:"timestamp"`
		CreatedAt string `json:"created_at"`
	}{
		Alias:      (*Alias)(e),
		Timestamp:  e.Timestamp.Format(time.RFC3339),
		CreatedAt:  e.CreatedAt.Format(time.RFC3339),
	})
}

func (e *Event) UnmarshalJSON(data []byte) error {
	type Alias Event
	aux := &struct {
		*Alias
		Timestamp string `json:"timestamp"`
		CreatedAt string `json:"created_at"`
	}{
		Alias: (*Alias)(e),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	var err error
	if e.Timestamp, err = time.Parse(time.RFC3339, aux.Timestamp); err != nil {
		return err
	}
	if e.CreatedAt, err = time.Parse(time.RFC3339, aux.CreatedAt); err != nil {
		return err
	}
	return nil
}
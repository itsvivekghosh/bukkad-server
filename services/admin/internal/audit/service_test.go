package audit

import (
	"context"
	"errors"
	"testing"
)

type mockAuditRepository struct {
	events  map[int64]*AuditEvent
	nextID  int64
}

func newMockAuditRepository() *mockAuditRepository {
	return &mockAuditRepository{
		events: make(map[int64]*AuditEvent),
		nextID: 1,
	}
}

func (m *mockAuditRepository) Create(ctx context.Context, e *AuditEvent) error {
	e.ID = m.nextID
	m.nextID++
	m.events[e.ID] = e
	return nil
}

func (m *mockAuditRepository) GetByID(ctx context.Context, id int64) (*AuditEvent, error) {
	e, ok := m.events[id]
	if !ok {
		return nil, errors.New("audit event not found")
	}
	return e, nil
}

func (m *mockAuditRepository) ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*AuditEvent, error) {
	var result []*AuditEvent
	for _, e := range m.events {
		if e.ActorID == actorID {
			result = append(result, e)
		}
	}
	return result, nil
}

func TestAuditService_RecordEvent(t *testing.T) {
	repo := newMockAuditRepository()
	svc := NewAuditService(repo)

	event, err := svc.RecordEvent(context.Background(), "admin-1", "login", "auth", "user-123", "successful login")
	if err != nil {
		t.Fatalf("record failed: %v", err)
	}
	if event.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if event.Action != "login" {
		t.Fatalf("expected 'login', got %s", event.Action)
	}
}

func TestAuditService_ListEventsByActor(t *testing.T) {
	repo := newMockAuditRepository()
	svc := NewAuditService(repo)

	for i := 0; i < 3; i++ {
		_, err := svc.RecordEvent(context.Background(), "admin-1", "action", "resource", "id", "details")
		if err != nil {
			t.Fatalf("record failed: %v", err)
		}
	}

	events, err := svc.ListEventsByActor(context.Background(), "admin-1", 0, 10)
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
}

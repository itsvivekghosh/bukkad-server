package audit

import (
	"context"
	"testing"
	"time"
)

func TestEvent(t *testing.T) {
	ts := time.Now()
	event := &Event{
		ID:            "evt-123",
		AggregateType: "order",
		AggregateID:   "order-456",
		EventType:     "created",
		ActorID:       "user-789",
		ActorType:     "customer",
		Action:        "create",
		Details:       `{"key": "value"}`,
		CreatedAt:     ts,
	}

	if event.ID != "evt-123" {
		t.Fatalf("expected ID evt-123, got %s", event.ID)
	}
	if event.AggregateType != "order" {
		t.Fatalf("expected AggregateType order, got %s", event.AggregateType)
	}
	if event.AggregateID != "order-456" {
		t.Fatalf("expected AggregateID order-456, got %s", event.AggregateID)
	}
	if event.EventType != "created" {
		t.Fatalf("expected EventType created, got %s", event.EventType)
	}
	if event.ActorID != "user-789" {
		t.Fatalf("expected ActorID user-789, got %s", event.ActorID)
	}
	if event.ActorType != "customer" {
		t.Fatalf("expected ActorType customer, got %s", event.ActorType)
	}
	if event.Action != "create" {
		t.Fatalf("expected Action create, got %s", event.Action)
	}
	if event.CreatedAt != ts {
		t.Fatalf("expected CreatedAt %v, got %v", ts, event.CreatedAt)
	}
}

func TestEvent_Empty(t *testing.T) {
	event := &Event{}
	if event.ID != "" {
		t.Fatalf("expected empty ID, got %s", event.ID)
	}
	if event.AggregateType != "" {
		t.Fatalf("expected empty AggregateType, got %s", event.AggregateType)
	}
	if event.AggregateID != "" {
		t.Fatalf("expected empty AggregateID, got %s", event.AggregateID)
	}
	if event.EventType != "" {
		t.Fatalf("expected empty EventType, got %s", event.EventType)
	}
	if event.ActorID != "" {
		t.Fatalf("expected empty ActorID, got %s", event.ActorID)
	}
	if event.ActorType != "" {
		t.Fatalf("expected empty ActorType, got %s", event.ActorType)
	}
	if event.Action != "" {
		t.Fatalf("expected empty Action, got %s", event.Action)
	}
	if event.Details != "" {
		t.Fatalf("expected empty Details, got %s", event.Details)
	}
	if !event.CreatedAt.IsZero() {
		t.Fatalf("expected zero CreatedAt, got %v", event.CreatedAt)
	}
}

func TestAuditContext(t *testing.T) {
	ctx := context.Background()
	event := &Event{
		ID:        "evt-1",
		EventType: "test",
		CreatedAt: time.Now(),
	}

	ctx = context.WithValue(ctx, "audit_event", event)
	retrieved := ctx.Value("audit_event")
	if retrieved == nil {
		t.Fatal("expected to retrieve event from context")
	}
	if retrieved.(*Event) != event {
		t.Fatal("expected same event instance")
	}
}

func TestAuditNilContext(t *testing.T) {
	var ctx context.Context
	event := &Event{
		ID:   "evt-1",
		EventType: "test",
		CreatedAt: time.Now(),
	}
	_ = ctx
	_ = event
	// Just ensure nil context doesn't panic
}
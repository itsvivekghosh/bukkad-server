package outbox

import (
	"context"
	"testing"
)

type memRepo struct {
	events []*Event
}

func (m *memRepo) Create(_ context.Context, e *Event) error {
	m.events = append(m.events, e)
	return nil
}
func (m *memRepo) GetUnprocessed(_ context.Context, limit int) ([]*Event, error) {
	var out []*Event
	for _, e := range m.events {
		if e.Status == "pending" {
			out = append(out, e)
		}
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}
func (m *memRepo) MarkProcessed(_ context.Context, id string) error {
	for _, e := range m.events {
		if e.ID == id {
			e.Status = "processed"
		}
	}
	return nil
}

func TestClientEnqueueAndDrain(t *testing.T) {
	repo := &memRepo{}
	client := NewClient(repo)
	if err := client.Enqueue(context.Background(), "agg-1", "order", "order.created", map[string]interface{}{"k": "v"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}
	if len(repo.events) != 1 || repo.events[0].Status != "pending" {
		t.Fatalf("unexpected events: %+v", repo.events)
	}

	var published []*Event
	relay := NewRelay(client, PublisherFunc(func(_ context.Context, e *Event) error {
		published = append(published, e)
		return nil
	}), 0, 10, 3)

	if err := relay.drainOnce(context.Background()); err != nil {
		t.Fatalf("drain: %v", err)
	}
	if len(published) != 1 {
		t.Fatalf("expected 1 published, got %d", len(published))
	}
	if repo.events[0].Status != "processed" {
		t.Fatalf("expected processed, got %s", repo.events[0].Status)
	}
}

func TestMarshalPayload(t *testing.T) {
	m, err := MarshalPayload(map[string]int{"a": 1})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if m["a"].(float64) != 1 {
		t.Fatalf("unexpected payload: %+v", m)
	}
}
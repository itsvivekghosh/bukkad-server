package eventbus

import (
	"context"
	"testing"
	"time"
)

type TestEventHandler struct {
	Called bool
	Event  *Event
}

func (h *TestEventHandler) Handle(ctx context.Context, event *Event) error {
	h.Called = true
	h.Event = event
	return nil
}

func TestEventBus_PublishAndSubscribe(t *testing.T) {
	bus := NewBus()
	handler := &TestEventHandler{}

	bus.Subscribe("test-event", handler)

	event := &Event{
		Type:      "test-event",
		Payload:   map[string]interface{}{"key": "value"},
		Timestamp: time.Now().Unix(),
		Source:    "test",
	}

	if err := bus.Publish(context.Background(), event); err != nil {
		t.Fatalf("failed to publish: %v", err)
	}

	if !handler.Called {
		t.Fatal("expected handler to be called")
	}
	if handler.Event != event {
		t.Fatalf("expected same event, got %+v", handler.Event)
	}
	if handler.Event.Type != "test-event" {
		t.Fatalf("expected event type test-event, got %s", handler.Event.Type)
	}
}

func TestEventBus_MultipleHandlers(t *testing.T) {
	bus := NewBus()
	handler1 := &TestEventHandler{}
	handler2 := &TestEventHandler{}

	bus.Subscribe("test-event", handler1)
	bus.Subscribe("test-event", handler2)

	event := &Event{
		Type:      "test-event",
		Payload:   nil,
		Timestamp: time.Now().Unix(),
		Source:    "test",
	}

	if err := bus.Publish(context.Background(), event); err != nil {
		t.Fatalf("failed to publish: %v", err)
	}

	if !handler1.Called {
		t.Fatal("expected handler1 to be called")
	}
	if !handler2.Called {
		t.Fatal("expected handler2 to be called")
	}
}

func TestEventBus_PublishAsync(t *testing.T) {
	bus := NewBus()

	event := &Event{
		Type:      "async-event",
		Payload:   "async",
		Timestamp: time.Now().Unix(),
		Source:    "test",
	}

	bus.PublishAsync(context.Background(), event)
	// Just verify it doesn't panic
}
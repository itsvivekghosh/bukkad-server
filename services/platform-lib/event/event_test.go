package event

import (
	"context"
	"testing"
)

func TestNewEvent(t *testing.T) {
	e := NewEvent(OrderCreated, "o1", "order", map[string]interface{}{"total": 100})
	if e.EventType != OrderCreated || e.AggregateID != "o1" || e.AggregateType != "order" {
		t.Fatalf("unexpected event: %+v", e)
	}
	if e.OccurredAt.IsZero() {
		t.Fatal("expected occurred_at set")
	}
}

func TestOrderEvents(t *testing.T) {
	oe := OrderEvents{}
	if e := oe.Created("o1", nil); e.EventType != OrderCreated {
		t.Fatalf("unexpected type %s", e.EventType)
	}
	if e := oe.StatusChanged("o1", "CONFIRMED"); e.Payload["status"] != "CONFIRMED" {
		t.Fatalf("unexpected payload %+v", e.Payload)
	}
}

func TestNoOpPublisher(t *testing.T) {
	var p PlatformEventPublisher = NoOpEventPublisher{}
	if err := p.Publish(context.Background(), NewEvent("x", "1", "t", nil)); err != nil {
		t.Fatalf("noop publish: %v", err)
	}
}

func TestPaymentAndRestaurantEvents(t *testing.T) {
	pe := PaymentEvents{}
	if e := pe.Succeeded("p1"); e.EventType != PaymentSucceeded {
		t.Fatalf("unexpected %s", e.EventType)
	}
	re := RestaurantEvents{}
	if e := re.Updated("r1"); e.EventType != RestaurantUpdated {
		t.Fatalf("unexpected %s", e.EventType)
	}
	de := DisputeEvents{}
	if e := de.Filed("d1", nil); e.EventType != DisputeFiled {
		t.Fatalf("unexpected %s", e.EventType)
	}
}
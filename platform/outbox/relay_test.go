package outbox

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestRelayProcessEvent_PoisonAndFailureIsolation(t *testing.T) {
	published := map[string]int{}
	relay := &Relay{
		client:     &Client{repo: &SQLRepository{}},
		maxRetries: 2,
		batchSize:  10,
		publisher: func(ctx context.Context, e *Event) error {
			published[e.ID.String()]++
			if e.EventType == "boom" {
				return errors.New("publisher down")
			}
			return nil
		},
	}

	poison := &Event{ID: uuid.New(), EventType: "poison", RetryCount: 5}
	failing := &Event{ID: uuid.New(), EventType: "boom", RetryCount: 0}
	good := &Event{ID: uuid.New(), EventType: "good", RetryCount: 1}

	// Poison event must be dead-lettered without invoking the publisher;
	// a failing event must not prevent later events from being attempted.
	relay.processEvent(context.Background(), poison)
	relay.processEvent(context.Background(), failing)
	relay.processEvent(context.Background(), good)

	if published[poison.ID.String()] != 0 {
		t.Fatalf("poison event was published %d times, want 0", published[poison.ID.String()])
	}
	if published[failing.ID.String()] != 1 {
		t.Fatalf("failing event published %d times, want 1", published[failing.ID.String()])
	}
	if published[good.ID.String()] != 1 {
		t.Fatalf("good event published %d times, want 1", published[good.ID.String()])
	}
}

package service

import (
	"testing"
	"time"
)

func TestOrderLiveRelay(t *testing.T) {
	r := NewOrderLiveRelay()
	ch, unsub := r.Subscribe(1, "client-a")
	if r.SubscriberCount(1) != 1 {
		t.Fatalf("expected 1 subscriber, got %d", r.SubscriberCount(1))
	}
	r.Publish(OrderLiveEvent{OrderID: 1, EventType: "STATUS", Payload: "x", Timestamp: time.Now()})
	select {
	case e := <-ch:
		if e.EventType != "STATUS" {
			t.Fatalf("unexpected event %+v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for event")
	}
	unsub()
	if r.SubscriberCount(1) != 0 {
		t.Fatal("expected 0 after unsubscribe")
	}
}

func TestOrderLiveRelayNonBlocking(t *testing.T) {
	r := NewOrderLiveRelay()
	_, unsub := r.Subscribe(2, "c")
	defer unsub()
	// fill the buffer (16) then publish more; must not block/panic
	for i := 0; i < 20; i++ {
		r.Publish(OrderLiveEvent{OrderID: 2, EventType: "E"})
	}
}
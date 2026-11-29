package middleware

import (
	"testing"
)

func TestSSERelay_SubscribePublish(t *testing.T) {
	r := NewSSERelay()
	ch := r.Subscribe("orders")
	defer r.Unsubscribe("orders", ch)

	r.Publish("orders", "hello")
	select {
	case msg := <-ch:
		if msg != "hello" {
			t.Fatalf("expected hello, got %s", msg)
		}
	default:
		t.Fatal("expected message")
	}
}

func TestSSERelay_Unsubscribe(t *testing.T) {
	r := NewSSERelay()
	ch := r.Subscribe("orders")
	r.Unsubscribe("orders", ch)
	// after unsubscribe, publish should not panic
	r.Publish("orders", "x")
}

func TestSSERelay_MultipleChannels(t *testing.T) {
	r := NewSSERelay()
	ch1 := r.Subscribe("a")
	ch2 := r.Subscribe("b")
	defer r.Unsubscribe("a", ch1)
	defer r.Unsubscribe("b", ch2)

	r.Publish("a", "msg-a")
	r.Publish("b", "msg-b")

	if msg := <-ch1; msg != "msg-a" {
		t.Fatalf("ch1 expected msg-a, got %s", msg)
	}
	if msg := <-ch2; msg != "msg-b" {
		t.Fatalf("ch2 expected msg-b, got %s", msg)
	}
}
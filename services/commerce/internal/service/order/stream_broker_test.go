package order

import (
	"testing"
	"time"
)

func TestOrderEventBroker_TopicDelivery(t *testing.T) {
	b := NewOrderEventBroker()
	orderCh, orderCancel := b.Subscribe("order:42")
	defer orderCancel()
	wildCh, wildCancel := b.Subscribe("*")
	defer wildCancel()

	b.PublishOrderEvent(42, 7, "READY", map[string]interface{}{"order_id": 42, "status": "READY"})

	for name, ch := range map[string]<-chan []byte{"order": orderCh, "wildcard": wildCh} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Fatalf("expected event on %s subscription", name)
		}
	}

	// Non-matching topic must not deliver.
	otherCh, otherCancel := b.Subscribe("order:99")
	defer otherCancel()
	b.PublishOrderEvent(42, 7, "CONFIRMED", map[string]interface{}{"order_id": 42})
	select {
	case <-otherCh:
		t.Fatal("unexpected delivery to order:99 subscriber")
	case <-time.After(100 * time.Millisecond):
	}
}

func TestOrderEventBroker_UnsubscribeStopsDelivery(t *testing.T) {
	b := NewOrderEventBroker()
	ch, cancel := b.Subscribe("order:1")
	cancel()
	b.PublishOrderEvent(1, 1, "CREATED", map[string]interface{}{"order_id": 1})
	select {
	case <-ch:
		t.Fatal("delivery after unsubscribe")
	case <-time.After(100 * time.Millisecond):
	}
}

func BenchmarkOrderBrokerPublish(b *testing.B) {
	broker := NewOrderEventBroker()
	_, cancel := broker.Subscribe("order:42", "restaurant:7", "*")
	defer cancel()
	payload := map[string]interface{}{"order_id": 42, "status": "READY"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		broker.PublishOrderEvent(42, 7, "READY", payload)
	}
}

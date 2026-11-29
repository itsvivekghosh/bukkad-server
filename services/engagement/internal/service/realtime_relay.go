package service

import (
	"sync"
	"time"
)

// OrderLiveEvent is a live order update.
type OrderLiveEvent struct {
	OrderID   int64     `json:"order_id"`
	EventType string    `json:"event_type"`
	Payload   string    `json:"payload"`
	Timestamp time.Time `json:"timestamp"`
}

// OrderLiveRelay relays live order updates to subscribers (in-memory pub/sub).
type OrderLiveRelay struct {
	mu   sync.RWMutex
	subs map[int64]map[string]chan OrderLiveEvent
}

// NewOrderLiveRelay creates a relay.
func NewOrderLiveRelay() *OrderLiveRelay {
	return &OrderLiveRelay{subs: make(map[int64]map[string]chan OrderLiveEvent)}
}

// Subscribe registers a subscriber for an order; returns a channel and unsubscribe func.
func (r *OrderLiveRelay) Subscribe(orderID int64, clientID string) (<-chan OrderLiveEvent, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.subs[orderID] == nil {
		r.subs[orderID] = make(map[string]chan OrderLiveEvent)
	}
	ch := make(chan OrderLiveEvent, 16)
	r.subs[orderID][clientID] = ch
	return ch, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if m := r.subs[orderID]; m != nil {
			delete(m, clientID)
			if len(m) == 0 {
				delete(r.subs, orderID)
			}
		}
	}
}

// Publish sends an event to all subscribers of an order (non-blocking).
func (r *OrderLiveRelay) Publish(e OrderLiveEvent) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, ch := range r.subs[e.OrderID] {
		select {
		case ch <- e:
		default:
		}
	}
}

// SubscriberCount returns the number of subscribers for an order.
func (r *OrderLiveRelay) SubscriberCount(orderID int64) int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.subs[orderID])
}
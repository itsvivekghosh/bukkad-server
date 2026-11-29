package service

import (
	"sync"
)

// OrderLiveSseBridge bridges order live events to SSE subscribers.
type OrderLiveSseBridge struct {
	mu       sync.RWMutex
	channels map[string]chan OrderLiveEvent
	relay    *OrderLiveRelay
}

// NewOrderLiveSseBridge creates an SSE bridge over a relay.
func NewOrderLiveSseBridge(relay *OrderLiveRelay) *OrderLiveSseBridge {
	return &OrderLiveSseBridge{channels: make(map[string]chan OrderLiveEvent), relay: relay}
}

// Register registers an SSE client for an order and returns a channel.
func (b *OrderLiveSseBridge) Register(orderID int64, clientID string) (<-chan OrderLiveEvent, func()) {
	ch := make(chan OrderLiveEvent, 16)
	b.mu.Lock()
	b.channels[clientID] = ch
	b.mu.Unlock()

	// Also subscribe to the relay (best-effort).
	var unsubRelay func()
	if b.relay != nil {
		relayCh, unsub := b.relay.Subscribe(orderID, clientID)
		unsubRelay = unsub
		go func() {
			for ev := range relayCh {
				select {
				case ch <- ev:
				default:
				}
			}
		}()
	}

	return ch, func() {
		if unsubRelay != nil {
			unsubRelay()
		}
		b.mu.Lock()
		delete(b.channels, clientID)
		b.mu.Unlock()
	}
}

// Broadcast sends an event to all registered SSE clients for an order.
func (b *OrderLiveSseBridge) Broadcast(ev OrderLiveEvent) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.channels {
		select {
		case ch <- ev:
		default:
		}
	}
}

// ClientCount returns the number of connected SSE clients.
func (b *OrderLiveSseBridge) ClientCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.channels)
}
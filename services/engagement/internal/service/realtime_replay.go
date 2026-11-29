package service

import (
	"sync"
	"time"
)

// OrderLiveReplayStore buffers live order updates for SSE replay.
type OrderLiveReplayStore struct {
	mu      sync.RWMutex
	events  map[int64][]OrderLiveEvent
	maxPer  int
}

// NewOrderLiveReplayStore creates a replay store.
func NewOrderLiveReplayStore(maxPer int) *OrderLiveReplayStore {
	if maxPer <= 0 {
		maxPer = 100
	}
	return &OrderLiveReplayStore{events: make(map[int64][]OrderLiveEvent), maxPer: maxPer}
}

// Append adds an event to the replay buffer for an order.
func (s *OrderLiveReplayStore) Append(e OrderLiveEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	buf := append(s.events[e.OrderID], e)
	if len(buf) > s.maxPer {
		buf = buf[len(buf)-s.maxPer:]
	}
	s.events[e.OrderID] = buf
}

// Replay returns buffered events for an order since the given index.
func (s *OrderLiveReplayStore) Replay(orderID int64, since int) []OrderLiveEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	buf := s.events[orderID]
	if since < 0 {
		since = 0
	}
	if since >= len(buf) {
		return nil
	}
	out := make([]OrderLiveEvent, len(buf)-since)
	copy(out, buf[since:])
	return out
}

// Count returns the buffered event count for an order.
func (s *OrderLiveReplayStore) Count(orderID int64) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.events[orderID])
}

var _ = time.Now
package service

import (
	"testing"
	"time"
)

func TestOrderLiveReplayStore(t *testing.T) {
	s := NewOrderLiveReplayStore(3)
	for i := 0; i < 5; i++ {
		s.Append(OrderLiveEvent{OrderID: 1, EventType: "E", Timestamp: time.Now()})
	}
	if s.Count(1) != 3 {
		t.Fatalf("expected 3 (capped), got %d", s.Count(1))
	}
	// replay since 0 returns all buffered (3)
	if got := s.Replay(1, 0); len(got) != 3 {
		t.Fatalf("expected 3, got %d", len(got))
	}
	// replay since 2 returns 1
	if got := s.Replay(1, 2); len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
	// out of range
	if got := s.Replay(1, 10); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
}
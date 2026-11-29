package service

import (
	"context"
	"errors"
	"testing"
)

func TestFraudRiskScoring(t *testing.T) {
	s := NewFraudRiskScoringService()
	low := s.Evaluate(map[string]bool{"new_customer": true})
	if low.Level != "LOW" || !low.Approved {
		t.Fatalf("expected LOW approved, got %+v", low)
	}
	high := s.Evaluate(map[string]bool{"blocked_ip": true, "velocity": true, "high_value": true})
	if high.Level != "CRITICAL" || high.Approved {
		t.Fatalf("expected CRITICAL blocked, got %+v", high)
	}
	if high.Score > 100 {
		t.Fatalf("score capped at 100, got %d", high.Score)
	}
}

func TestDlqReprocess(t *testing.T) {
	s := NewDlqReprocessService()
	s.Enqueue(&DeadLetterEvent{ID: "e1", Payload: "boom"})
	if s.Count() != 1 {
		t.Fatal("expected 1 event")
	}
	ok := false
	err := s.Reprocess(context.Background(), "e1", func(_ context.Context, p string) error {
		ok = true
		return nil
	})
	if err != nil || !ok {
		t.Fatalf("reprocess: %v ok=%v", err, ok)
	}
	if s.Count() != 0 {
		t.Fatal("expected 0 after reprocess")
	}
	// failure keeps event
	s.Enqueue(&DeadLetterEvent{ID: "e2", Payload: "x"})
	_ = s.Reprocess(context.Background(), "e2", func(_ context.Context, _ string) error { return errors.New("fail") })
	if s.Count() != 1 {
		t.Fatal("failed reprocess should keep event")
	}
	if err := s.Reprocess(context.Background(), "missing", func(_ context.Context, _ string) error { return nil }); err != ErrDlqNotFound {
		t.Fatalf("expected ErrDlqNotFound, got %v", err)
	}
}
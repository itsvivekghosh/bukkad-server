package service

import (
	"context"
	"testing"
)

type stubRefund struct{ calls int }

func (s *stubRefund) Refund(_ context.Context, _ int64, _ float64) (string, error) {
	s.calls++
	return "refund-ok", nil
}

func TestRefundTool(t *testing.T) {
	p := &stubRefund{}
	tool := NewRefundTool(p)
	if _, err := tool.Process(context.Background(), 1, 0, 100); err == nil {
		t.Fatal("expected error for zero amount")
	}
	if _, err := tool.Process(context.Background(), 1, 150, 100); err == nil {
		t.Fatal("expected error for amount > total")
	}
	ref, err := tool.Process(context.Background(), 1, 50, 100)
	if err != nil || ref != "refund-ok" {
		t.Fatalf("refund: %v %q", err, ref)
	}
	if p.calls != 1 {
		t.Fatalf("expected 1 refund call, got %d", p.calls)
	}
}

func TestOrderTrackingTool(t *testing.T) {
	repo := &stubOrderLookup{orders: map[int64]*OrderSummary{1: {ID: 1, Status: "OUT_FOR_DELIVERY"}}}
	tool := NewOrderTrackingTool(repo)
	msg, err := tool.Track(context.Background(), 1)
	if err != nil || msg == "" {
		t.Fatalf("track: %v %q", err, msg)
	}
	if _, err := tool.Track(context.Background(), 99); err == nil {
		t.Fatal("expected error for missing order")
	}
}
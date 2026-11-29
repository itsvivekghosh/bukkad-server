package service

import (
	"context"
	"testing"
)

type stubOrderLookup struct{ orders map[int64]*OrderSummary }

func (s *stubOrderLookup) FindOrderByID(_ context.Context, id int64) (*OrderSummary, error) {
	if o, ok := s.orders[id]; ok {
		return o, nil
	}
	return nil, ErrOrderNotFound
}

func TestOrderLookupTool(t *testing.T) {
	tool := NewOrderLookupTool(&stubOrderLookup{orders: map[int64]*OrderSummary{
		1: {ID: 1, Status: "CONFIRMED", Total: 100},
	}})
	o, err := tool.Lookup(context.Background(), 1)
	if err != nil || o.Status != "CONFIRMED" {
		t.Fatalf("lookup: %v %+v", err, o)
	}
	if _, err := tool.Lookup(context.Background(), 99); err != ErrOrderNotFound {
		t.Fatalf("expected ErrOrderNotFound, got %v", err)
	}
	desc := tool.Describe(o)
	if desc == "" || desc == "no order" {
		t.Fatalf("unexpected desc %q", desc)
	}
}
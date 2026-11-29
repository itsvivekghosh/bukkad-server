package service

import (
	"math"
	"testing"
)

func TestPromotionEngine_PercentVsFlat(t *testing.T) {
	e := NewPromotionEngine()
	rules := []PromotionRule{
		{ID: 1, Name: "10pct", Type: CampaignTypePercent, Value: 10, MinOrder: 0},
		{ID: 2, Name: "flat50", Type: CampaignTypeFlat, Value: 50, MinOrder: 0},
	}
	// subtotal 100: 10% = 10, flat = 50 -> flat wins
	res := e.EvaluateBest(100, rules)
	if res.CampaignID != 2 || math.Abs(res.Discount-50) > 0.001 {
		t.Fatalf("expected flat 50, got %+v", res)
	}
	// subtotal 1000: 10% = 100 > flat 50 -> percent wins
	res = e.EvaluateBest(1000, rules)
	if res.CampaignID != 1 || math.Abs(res.Discount-100) > 0.001 {
		t.Fatalf("expected percent 100, got %+v", res)
	}
}

func TestPromotionEngine_MinOrder(t *testing.T) {
	e := NewPromotionEngine()
	rules := []PromotionRule{{ID: 1, Name: "min200", Type: CampaignTypeFlat, Value: 50, MinOrder: 200}}
	if res := e.EvaluateBest(100, rules); res.Discount != 0 {
		t.Fatalf("expected no discount below min, got %+v", res)
	}
	if res := e.EvaluateBest(250, rules); res.Discount != 50 {
		t.Fatalf("expected 50 above min, got %+v", res)
	}
}

func TestPromotionEngine_ApplyDiscount(t *testing.T) {
	e := NewPromotionEngine()
	total := e.ApplyDiscount(100, EvaluationResult{Discount: 150})
	if total != 0 {
		t.Fatalf("expected floor 0, got %v", total)
	}
}

func TestStockReservation(t *testing.T) {
	store := NewInMemoryStockStore()
	_ = store.Set(1, 10)
	svc := NewStockReservationService(store)
	if err := svc.Reserve(1, 3); err != nil {
		t.Fatal(err)
	}
	if avail, _ := svc.Available(1); avail != 7 {
		t.Fatalf("expected 7, got %d", avail)
	}
	if err := svc.Reserve(1, 100); err != ErrInsufficientStock {
		t.Fatalf("expected insufficient, got %v", err)
	}
	if err := svc.Release(1, 3); err != nil {
		t.Fatal(err)
	}
	if avail, _ := svc.Available(1); avail != 10 {
		t.Fatalf("expected 10 after release, got %d", avail)
	}
}
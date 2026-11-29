package service

import (
	"math"
	"testing"
)

func TestOrderAmountResolver(t *testing.T) {
	r := NewOrderAmountResolver(0.18, 30)
	b := r.Resolve([]CreateOrderItemRequest{
		{MenuItemID: 1, Quantity: 2, UnitPrice: 12.99},
		{MenuItemID: 2, Quantity: 1, UnitPrice: 8.50},
	})
	if math.Abs(b.Subtotal-34.48) > 0.001 {
		t.Fatalf("subtotal=%v", b.Subtotal)
	}
	if math.Abs(b.Tax-34.48*0.18) > 0.001 {
		t.Fatalf("tax=%v", b.Tax)
	}
	if math.Abs(b.Total-(b.Subtotal+b.Tax+b.DeliveryFee)) > 0.001 {
		t.Fatalf("total=%v", b.Total)
	}
}

func TestEtaService(t *testing.T) {
	e := NewEtaService(20, 10)
	// 10km at 20kmph = 30min travel + 10 prep = 40
	if got := e.EstimateMinutes(10); got != 40 {
		t.Fatalf("eta=%d, want 40", got)
	}
	if got := e.EstimateMinutes(0); got != 10 {
		t.Fatalf("eta(0)=%d, want 10", got)
	}
}

func TestRiderProximityMatcher(t *testing.T) {
	m := NewRiderProximityMatcher()
	riders := []RiderLocation{
		{RiderID: 1, Lat: 12.9, Lng: 77.6},
		{RiderID: 2, Lat: 12.95, Lng: 77.65},
		{RiderID: 3, Lat: 13.0, Lng: 77.7},
	}
	best := m.Match(12.9, 77.6, riders, 5)
	if best == nil || best.RiderID != 1 {
		t.Fatalf("expected rider 1, got %+v", best)
	}
	if m.Match(0, 0, riders, 0.0001) != nil {
		t.Fatal("expected nil when none within radius")
	}
	sorted := m.SortByProximity(12.9, 77.6, riders)
	if sorted[0].RiderID != 1 || sorted[2].RiderID != 3 {
		t.Fatalf("unexpected sort: %+v", sorted)
	}
}
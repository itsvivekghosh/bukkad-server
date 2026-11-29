package service

import (
	"context"
	"math"
	"testing"
)

type memBusyStore struct {
	busy   map[int64]bool
	extra  map[int64]int
}

func newMemBusyStore() *memBusyStore {
	return &memBusyStore{busy: map[int64]bool{}, extra: map[int64]int{}}
}
func (m *memBusyStore) SetBusy(_ context.Context, id int64, busy bool, extra int) error {
	m.busy[id] = busy
	m.extra[id] = extra
	return nil
}
func (m *memBusyStore) IsBusy(_ context.Context, id int64) (bool, int, error) {
	return m.busy[id], m.extra[id], nil
}

func TestRestaurantBusyService(t *testing.T) {
	s := NewRestaurantBusyService(newMemBusyStore())
	ctx := context.Background()
	if err := s.Enable(ctx, 10, 15); err != nil {
		t.Fatal(err)
	}
	busy, extra, _ := s.Status(ctx, 10)
	if !busy || extra != 15 {
		t.Fatalf("expected busy=15, got %v/%d", busy, extra)
	}
	if err := s.Disable(ctx, 10); err != nil {
		t.Fatal(err)
	}
	busy, _, _ = s.Status(ctx, 10)
	if busy {
		t.Fatal("expected not busy")
	}
	if err := s.Enable(ctx, 0, 5); err == nil {
		t.Fatal("expected error for invalid id")
	}
}

func TestLocationService(t *testing.T) {
	s := NewLocationService()
	a := GeoPoint{Lat: 12.9716, Lng: 77.5946} // Bangalore
	b := GeoPoint{Lat: 12.9716, Lng: 77.5946}
	if d := s.DistanceKm(a, b); d > 0.001 {
		t.Fatalf("expected ~0, got %v", d)
	}
	c := GeoPoint{Lat: 13.0827, Lng: 80.2707} // Chennai (~290km)
	if d := s.DistanceKm(a, c); math.Abs(d-290) > 30 {
		t.Fatalf("expected ~290km, got %v", d)
	}
	if !s.WithinRadius(a, b, 1) {
		t.Fatal("same point should be within radius")
	}
	if s.WithinRadius(a, c, 1) {
		t.Fatal("far point should not be within radius")
	}
}

func TestBuildMenuVersionSnapshot(t *testing.T) {
	snap := BuildMenuVersionSnapshot(3, "v3", []interface{}{1, 2, 3})
	if snap.Version != 3 || snap.ItemCount != 3 || snap.Label != "v3" {
		t.Fatalf("unexpected snapshot %+v", snap)
	}
	if snap.CreatedAt.IsZero() {
		t.Fatal("expected created_at set")
	}
}
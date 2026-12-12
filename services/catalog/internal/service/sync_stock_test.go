package service

import (
	"testing"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
)

func TestComputeSyncedReserved(t *testing.T) {
	now := time.Now()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	reservations := []*model.StockReservation{
		{ID: uuid.New(), Quantity: 5, Status: model.ReservationStatusActive, ExpiresAt: &future},
		{ID: uuid.New(), Quantity: 3, Status: model.ReservationStatusActive, ExpiresAt: &past},
		{ID: uuid.New(), Quantity: 2, Status: model.ReservationStatusReleased, ExpiresAt: &future},
		{ID: uuid.New(), Quantity: 4, Status: "ACTIVE", ExpiresAt: nil},
		nil,
	}
	total, expired := computeSyncedReserved(reservations, now)
	if total != 9 {
		t.Fatalf("expected active total 9, got %d", total)
	}
	if len(expired) != 1 || expired[0] != reservations[1].ID {
		t.Fatalf("expected only the overdue reservation expired, got %v", expired)
	}
}

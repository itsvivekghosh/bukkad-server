package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Inventory reservation operations
func (s *CatalogService) ReserveStockItems(ctx context.Context, items []model.StockReservationItem, ttl time.Duration) error {
	if s.reservationRepo == nil {
		return fmt.Errorf("reservation repository not configured")
	}
	if len(items) == 0 {
		return fmt.Errorf("items must not be empty")
	}

	heldItems := make([]reservationHold, 0, len(items))

	for _, item := range items {
		if item.Quantity <= 0 {
			s.compensateReservations(ctx, heldItems)
			return fmt.Errorf("quantity must be positive for menu item %s", item.MenuItemID)
		}
		if err := s.inventoryRepo.ReserveStock(ctx, item.MenuItemID, item.Quantity); err != nil {
			s.compensateReservations(ctx, heldItems)
			return fmt.Errorf("failed to reserve stock for %s: %w", item.MenuItemID, err)
		}

		reservation := &model.InventoryReservation{
			ID:         uuid.New(),
			MenuItemID: item.MenuItemID,
			Quantity:   item.Quantity,
			Status:     model.ReservationStatusActive,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if ttl > 0 {
			expires := time.Now().Add(ttl)
			reservation.ExpiresAt = &expires
		}
		if err := s.reservationRepo.CreateReservation(ctx, reservation); err != nil {
			// Compensate the inventory decrement we just made.
			_ = s.inventoryRepo.ReleaseStock(ctx, item.MenuItemID, item.Quantity)
			s.compensateReservations(ctx, heldItems)
			return fmt.Errorf("failed to record reservation for %s: %w", item.MenuItemID, err)
		}
		heldItems = append(heldItems, reservationHold{reservationID: reservation.ID, menuItemID: item.MenuItemID, quantity: item.Quantity})
	}
	return nil
}

func (s *CatalogService) compensateReservations(ctx context.Context, held []reservationHold) {
	for _, h := range held {
		if err := s.inventoryRepo.ReleaseStock(ctx, h.menuItemID, h.quantity); err != nil {
			s.logger.ErrorContext(ctx, "reservation compensation release failed",
				"error", err,
				"menu_item_id", h.menuItemID.String(),
			)
		}
		if h.reservationID != uuid.Nil {
			if err := s.reservationRepo.MarkReleased(ctx, h.reservationID); err != nil {
				s.logger.ErrorContext(ctx, "reservation compensation mark released failed",
					"error", err,
					"reservation_id", h.reservationID.String(),
				)
			}
		}
	}
}

func (s *CatalogService) ReleaseStockItems(ctx context.Context, items []model.StockReservationItem) error {
	if s.reservationRepo == nil {
		return fmt.Errorf("reservation repository not configured")
	}
	for _, item := range items {
		if item.Quantity <= 0 {
			return fmt.Errorf("quantity must be positive for menu item %s", item.MenuItemID)
		}
		if err := s.inventoryRepo.ReleaseStock(ctx, item.MenuItemID, item.Quantity); err != nil {
			return fmt.Errorf("failed to release stock for %s: %w", item.MenuItemID, err)
		}
	}
	return nil
}

func (s *CatalogService) ExpireReservations(ctx context.Context) (int, error) {
	if s.reservationRepo == nil {
		return 0, fmt.Errorf("reservation repository not configured")
	}
	expired, err := s.reservationRepo.ListExpiredReservations(ctx, time.Now())
	if err != nil {
		return 0, err
	}
	count := 0
	for _, reservation := range expired {
		if err := s.inventoryRepo.ReleaseStock(ctx, reservation.MenuItemID, reservation.Quantity); err != nil {
			s.logger.ErrorContext(ctx, "failed to release stock for expired reservation",
				"error", err,
				"reservation_id", reservation.ID.String(),
			)
			continue
		}
		if err := s.reservationRepo.MarkExpired(ctx, reservation.ID); err != nil {
			s.logger.ErrorContext(ctx, "failed to mark reservation expired",
				"error", err,
				"reservation_id", reservation.ID.String(),
			)
			continue
		}
		count++
	}
	return count, nil
}

func (s *CatalogService) GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	if s.reservationRepo == nil {
		return nil, fmt.Errorf("reservation repository not configured")
	}
	return s.reservationRepo.ListActiveReservationsByMenuItem(ctx, menuItemID)
}

// SyncStockReservation reconciles inventory.reserved_qty with the sum of
// active stock reservations for a menu item, expiring overdue holds.
func (s *CatalogService) SyncStockReservation(ctx context.Context, menuItemID uuid.UUID) error {
	if s.stockReservationRepo == nil {
		return fmt.Errorf("stock reservation repository not configured")
	}
	if s.inventoryRepo == nil {
		return fmt.Errorf("inventory repository not configured")
	}
	reservations, err := s.stockReservationRepo.ListStockReservationsByMenuItem(ctx, menuItemID)
	if err != nil {
		return err
	}
	activeTotal, expired := computeSyncedReserved(reservations, time.Now())
	for _, id := range expired {
		if err := s.stockReservationRepo.UpdateStockReservationStatus(ctx, id, model.ReservationStatusExpired); err != nil {
			return err
		}
		_ = s.stockReservationRepo.DeleteReservationCache(ctx, id)
	}
	inventory, err := s.inventoryRepo.GetInventory(ctx, menuItemID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil // nothing tracked for this item yet
		}
		return err
	}
	if inventory.ReservedQty != activeTotal {
		inventory.ReservedQty = activeTotal
		inventory.UpdatedAt = time.Now()
		return s.inventoryRepo.UpdateInventory(ctx, inventory)
	}
	return nil
}

// computeSyncedReserved partitions reservations into active quantity and
// expired IDs (pure helper for testability).
func computeSyncedReserved(reservations []*model.StockReservation, now time.Time) (int, []uuid.UUID) {
	activeTotal := 0
	var expired []uuid.UUID
	for _, r := range reservations {
		if r == nil || !strings.EqualFold(r.Status, model.ReservationStatusActive) {
			continue
		}
		if r.ExpiresAt != nil && r.ExpiresAt.Before(now) {
			expired = append(expired, r.ID)
			continue
		}
		activeTotal += r.Quantity
	}
	return activeTotal, expired
}

// reservationHold tracks a successfully reserved line so it can be
// compensated if a later line in the same batch fails.
type reservationHold struct {
	reservationID uuid.UUID
	menuItemID    uuid.UUID
	quantity      int
}
package repository

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// ReservationRepository handles inventory reservation lifecycle.
type ReservationRepository interface {
	CreateReservation(ctx context.Context, reservation *model.InventoryReservation) error
	GetReservationByID(ctx context.Context, id uuid.UUID) (*model.InventoryReservation, error)
	ListActiveReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error)
	ListExpiredReservations(ctx context.Context, now time.Time) ([]*model.InventoryReservation, error)
	MarkReleased(ctx context.Context, id uuid.UUID) error
	MarkExpired(ctx context.Context, id uuid.UUID) error
}

type reservationRepository struct {
	db *database.Pool
}

// NewReservationRepository constructs a ReservationRepository backed by pgx.
func NewReservationRepository(db *database.Pool) ReservationRepository {
	return &reservationRepository{db: db}
}

func (r *reservationRepository) CreateReservation(ctx context.Context, reservation *model.InventoryReservation) error {
	query := `INSERT INTO inventory_reservations (id, menu_item_id, quantity, status, expires_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.GetPool().Exec(ctx, query, reservation.ID, reservation.MenuItemID, reservation.Quantity, reservation.Status, reservation.ExpiresAt, reservation.CreatedAt, reservation.UpdatedAt)
	return err
}

func (r *reservationRepository) GetReservationByID(ctx context.Context, id uuid.UUID) (*model.InventoryReservation, error) {
	query := `SELECT id, menu_item_id, quantity, status, expires_at, created_at, updated_at FROM inventory_reservations WHERE id = $1`
	var res model.InventoryReservation
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(&res.ID, &res.MenuItemID, &res.Quantity, &res.Status, &res.ExpiresAt, &res.CreatedAt, &res.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *reservationRepository) ListActiveReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	query := `SELECT id, menu_item_id, quantity, status, expires_at, created_at, updated_at FROM inventory_reservations WHERE menu_item_id = $1 AND status = $2 ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, menuItemID, model.ReservationStatusActive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []*model.InventoryReservation
	for rows.Next() {
		var res model.InventoryReservation
		if err := rows.Scan(&res.ID, &res.MenuItemID, &res.Quantity, &res.Status, &res.ExpiresAt, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return nil, err
		}
		reservations = append(reservations, &res)
	}
	return reservations, rows.Err()
}

func (r *reservationRepository) ListExpiredReservations(ctx context.Context, now time.Time) ([]*model.InventoryReservation, error) {
	query := `SELECT id, menu_item_id, quantity, status, expires_at, created_at, updated_at FROM inventory_reservations
		WHERE status = $1 AND expires_at IS NOT NULL AND expires_at <= $2 ORDER BY expires_at ASC`
	rows, err := r.db.GetPool().Query(ctx, query, model.ReservationStatusActive, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []*model.InventoryReservation
	for rows.Next() {
		var res model.InventoryReservation
		if err := rows.Scan(&res.ID, &res.MenuItemID, &res.Quantity, &res.Status, &res.ExpiresAt, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return nil, err
		}
		reservations = append(reservations, &res)
	}
	return reservations, rows.Err()
}

func (r *reservationRepository) MarkReleased(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE inventory_reservations SET status = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id, model.ReservationStatusReleased, time.Now())
	return err
}

func (r *reservationRepository) MarkExpired(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE inventory_reservations SET status = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id, model.ReservationStatusExpired, time.Now())
	return err
}
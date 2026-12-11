package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// StockReservationRepository handles stock reservation operations with Redis mirror
type StockReservationRepository interface {
	CreateStockReservation(ctx context.Context, reservation *model.StockReservation) error
	GetStockReservationByID(ctx context.Context, id uuid.UUID) (*model.StockReservation, error)
	ListStockReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.StockReservation, error)
	ListStockReservationsByOrder(ctx context.Context, orderID uuid.UUID) ([]*model.StockReservation, error)
	UpdateStockReservationStatus(ctx context.Context, id uuid.UUID, status string) error
	DeleteExpiredReservations(ctx context.Context, before time.Time) (int64, error)
	// Redis mirror methods
	SetReservationCache(ctx context.Context, reservation *model.StockReservation) error
	GetReservationCache(ctx context.Context, id uuid.UUID) (*model.StockReservation, error)
	DeleteReservationCache(ctx context.Context, id uuid.UUID) error
}

type stockReservationRepository struct {
	db    *database.Pool
	redis *redis.Client
}

// NewStockReservationRepository constructs a StockReservationRepository backed by pgx and Redis.
func NewStockReservationRepository(db *database.Pool, redisClient *redis.Client) StockReservationRepository {
	return &stockReservationRepository{db: db, redis: redisClient}
}

const stockReservationColumns = `id, menu_item_id, quantity, order_id, status, expires_at, created_at, updated_at`

func scanStockReservation(row interface{ Scan(...interface{}) error }) (*model.StockReservation, error) {
	var r model.StockReservation
	err := row.Scan(&r.ID, &r.MenuItemID, &r.Quantity, &r.OrderID, &r.Status, &r.ExpiresAt, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (r *stockReservationRepository) CreateStockReservation(ctx context.Context, reservation *model.StockReservation) error {
	query := `INSERT INTO stock_reservations (id, menu_item_id, quantity, order_id, status, expires_at, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query, reservation.ID, reservation.MenuItemID, reservation.Quantity, reservation.OrderID, reservation.Status, reservation.ExpiresAt, reservation.CreatedAt, reservation.UpdatedAt)
	if err != nil {
		return err
	}

	// Cache the new reservation
	if r.redis != nil {
		r.SetReservationCache(ctx, reservation)
	}

	return nil
}

func (r *stockReservationRepository) GetStockReservationByID(ctx context.Context, id uuid.UUID) (*model.StockReservation, error) {
	// Try cache first
	if r.redis != nil {
		cached, err := r.GetReservationCache(ctx, id)
		if err == nil && cached != nil {
			return cached, nil
		}
	}

	query := `SELECT ` + stockReservationColumns + ` FROM stock_reservations WHERE id = $1`
	reservation, err := scanStockReservation(r.db.GetPool().QueryRow(ctx, query, id))
	if err != nil {
		return nil, err
	}

	// Cache the result
	if r.redis != nil && reservation != nil {
		r.SetReservationCache(ctx, reservation)
	}

	return reservation, nil
}

func (r *stockReservationRepository) ListStockReservationsByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.StockReservation, error) {
	query := `SELECT ` + stockReservationColumns + ` FROM stock_reservations WHERE menu_item_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, menuItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []*model.StockReservation
	for rows.Next() {
		res, err := scanStockReservation(rows)
		if err != nil {
			return nil, err
		}
		reservations = append(reservations, res)
	}
	return reservations, rows.Err()
}

func (r *stockReservationRepository) ListStockReservationsByOrder(ctx context.Context, orderID uuid.UUID) ([]*model.StockReservation, error) {
	query := `SELECT ` + stockReservationColumns + ` FROM stock_reservations WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []*model.StockReservation
	for rows.Next() {
		res, err := scanStockReservation(rows)
		if err != nil {
			return nil, err
		}
		reservations = append(reservations, res)
	}
	return reservations, rows.Err()
}

func (r *stockReservationRepository) UpdateStockReservationStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE stock_reservations SET status = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id, status, time.Now())
	if err != nil {
		return err
	}

	// Invalidate cache
	if r.redis != nil {
		r.DeleteReservationCache(ctx, id)
	}

	return nil
}

func (r *stockReservationRepository) DeleteExpiredReservations(ctx context.Context, before time.Time) (int64, error) {
	query := `DELETE FROM stock_reservations WHERE expires_at IS NOT NULL AND expires_at < $1 AND status IN ($2, $3)`
	result, err := r.db.GetPool().Exec(ctx, query, before, model.ReservationStatusReleased, model.ReservationStatusExpired)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected(), nil
}

// Redis mirror methods - using Redis client
func (r *stockReservationRepository) SetReservationCache(ctx context.Context, reservation *model.StockReservation) error {
	if r.redis == nil {
		return nil
	}
	data, err := json.Marshal(reservation)
	if err != nil {
		return err
	}
	key := "stock_reservation:" + reservation.ID.String()
	return r.redis.Set(ctx, key, data, 10*time.Minute).Err()
}

func (r *stockReservationRepository) GetReservationCache(ctx context.Context, id uuid.UUID) (*model.StockReservation, error) {
	if r.redis == nil {
		return nil, nil
	}
	key := "stock_reservation:" + id.String()
	data, err := r.redis.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var reservation model.StockReservation
	if err := json.Unmarshal(data, &reservation); err != nil {
		return nil, err
	}
	return &reservation, nil
}

func (r *stockReservationRepository) DeleteReservationCache(ctx context.Context, id uuid.UUID) error {
	if r.redis == nil {
		return nil
	}
	key := "stock_reservation:" + id.String()
	return r.redis.Del(ctx, key).Err()
}
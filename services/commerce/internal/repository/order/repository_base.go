package order

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

const defaultQueryTimeout = 5 * time.Second

// ErrInsufficientStock is returned when tracked inventory cannot cover a reservation.
var ErrInsufficientStock = errors.New("insufficient stock")

// ErrCouponInvalid is returned when a coupon fails atomic revalidation inside the order TX.
var ErrCouponInvalid = errors.New("coupon is no longer valid")

// ErrInsufficientWallet is returned when the customer's wallet balance cannot cover WalletAmountUsed.
var ErrInsufficientWallet = errors.New("insufficient wallet balance")

// querier abstracts *pgxpool.Pool and pgx.Tx for transactional refactors.
type querier interface {
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
}

// InventoryReserve reserves quantity of a tracked menu item (by catalog UUID).
type InventoryReserve struct {
	MenuItemUUID string
	Quantity     int
}

// MenuItemPrice is the catalog-authoritative price/name for an item.
type MenuItemPrice struct {
	ID           string
	Name         string
	Price        decimal.Decimal
	RestaurantID string
}

// Repository is the main repository struct that holds the database connection.
type Repository struct {
	db       *pgxpool.Pool
	readPool *pgxpool.Pool
}

// New creates a new Repository instance.
func New(db *database.Pool) *Repository {
	return &Repository{
		db:       db.GetPool(),
		readPool: db.GetReadPool(),
	}
}

// withTimeout returns a copy of ctx with a 5s query deadline applied to every database call.
func (r *Repository) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, defaultQueryTimeout)
}

// getReadQuerier returns a querier for read operations (uses read replica if available)
func (r *Repository) getReadQuerier() querier {
	if r.readPool != nil {
		return r.readPool
	}
	return r.db
}

// getWriteQuerier returns a querier for write operations (always uses primary)
func (r *Repository) getWriteQuerier() querier {
	return r.db
}

// Transaction executes fn within a database transaction, passing the pgx.Tx.
func (r *Repository) Transaction(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err := fn(ctx, tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("transaction failed: %v, rollback failed: %w", err, rbErr)
		}
		return err
	}
	return tx.Commit(ctx)
}

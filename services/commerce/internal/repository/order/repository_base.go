package order

import (
	"context"
	"errors"
	"time"

	"github.com/bhukkad/commerce/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	Price        float64
	RestaurantID string
}

// Repository is the main repository struct that holds the database connection.
type Repository struct {
	db *pgxpool.Pool
}

// New creates a new Repository instance.
func New(db *database.Pool) *Repository {
	return &Repository{db: db.Pool}
}

// withTimeout returns a copy of ctx with a 5s query deadline applied to every database call.
func (r *Repository) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, defaultQueryTimeout)
}

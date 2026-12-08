package order

import (
	"context"
	"time"

	"github.com/bhukkad/commerce/pkg/database"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultQueryTimeout = 5 * time.Second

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
package repository

import (
	"context"
	"time"

	"github.com/bhukkad/platform/database"
)

// BaseRepository provides common functionality for all repositories
type BaseRepository struct {
	db *database.Pool
}

func NewBaseRepository(db *database.Pool) *BaseRepository {
	return &BaseRepository{db: db}
}

func (r *BaseRepository) DB() *database.Pool {
	return r.db
}

// normalizePagination normalizes pagination parameters
func normalizePagination(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return page, pageSize
}

// WithTimeout creates a context with timeout
func WithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, timeout)
}
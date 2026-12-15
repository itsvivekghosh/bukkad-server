package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrValidation   = errors.New("validation failed")
	ErrInternal     = errors.New("internal error")
)

// BaseService provides common functionality for all services
type BaseService struct {
	db *pgxpool.Pool
}

func NewBaseService(db *pgxpool.Pool) *BaseService {
	return &BaseService{db: db}
}

// WithTx executes a function within a transaction
func (s *BaseService) WithTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := fn(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// WithReadOnlyTx executes a read-only transaction
func (s *BaseService) WithReadOnlyTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("begin read-only transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := fn(ctx, tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit read-only transaction: %w", err)
	}
	return nil
}

// Paginate applies pagination to a query
func (s *BaseService) Paginate(page, pageSize int) (offset, limit int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	return (page - 1) * pageSize, pageSize
}

// ServiceError wraps an error with a code
func ServiceError(code string, message string, cause error) error {
	return fmt.Errorf("%s: %s: %w", code, message, cause)
}

// IsNotFound checks if error is not found
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsConflict checks if error is conflict
func IsConflict(err error) bool {
	return errors.Is(err, ErrConflict)
}

// IsUnauthorized checks if error is unauthorized
func IsUnauthorized(err error) bool {
	return errors.Is(err, ErrUnauthorized)
}

// IsForbidden checks if error is forbidden
func IsForbidden(err error) bool {
	return errors.Is(err, ErrForbidden)
}

// IsValidation checks if error is validation error
func IsValidation(err error) bool {
	return errors.Is(err, ErrValidation)
}

// UUIDFromString parses a UUID string
func UUIDFromString(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

// UUIDToString converts UUID to string
func UUIDToString(id uuid.UUID) string {
	return id.String()
}

// TimeNow returns current UTC time
func TimeNow() time.Time {
	return time.Now().UTC()
}
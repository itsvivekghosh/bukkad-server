package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SQLClient wraps pgxpool for native SQL operations.
type SQLClient struct {
	pool *pgxpool.Pool
}

// NewSQLClient creates a new SQLClient from pgxpool.
func NewSQLClient(pool *pgxpool.Pool) *SQLClient {
	return &SQLClient{pool: pool}
}

// Pool returns the underlying pool.
func (c *SQLClient) Pool() *pgxpool.Pool { return c.pool }

// Exec executes a query without returning rows.
func (c *SQLClient) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	return c.pool.Exec(ctx, query, args...)
}

// Query executes a query returning rows.
func (c *SQLClient) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
	return c.pool.Query(ctx, query, args...)
}

// QueryRow executes a query returning a single row.
func (c *SQLClient) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	return c.pool.QueryRow(ctx, query, args...)
}

// QueryRowScan executes a query and scans into dest.
func (c *SQLClient) QueryRowScan(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	return c.pool.QueryRow(ctx, query, args...).Scan(dest)
}

// BeginTx begins a transaction.
func (c *SQLClient) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return c.pool.Begin(ctx)
}

// Transaction executes fn in a transaction.
func (c *SQLClient) Transaction(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("transaction failed: %v, rollback failed: %w", err, rbErr)
		}
		return err
	}
	return tx.Commit(ctx)
}

// HealthCheck checks connectivity.
func (c *SQLClient) HealthCheck(ctx context.Context) error { return c.pool.Ping(ctx) }

// Stats returns pool stats.
func (c *SQLClient) Stats() *pgxpool.Stat { return c.pool.Stat() }

// Close closes the pool.
func (c *SQLClient) Close() { c.pool.Close() }
package database

import (
	"context"
	"database/sql"
)

type SQLClient struct { db *sql.DB }
func NewSQLClient(db *sql.DB) *SQLClient { return &SQLClient{db: db} }
func (s *SQLClient) DB() *sql.DB { return s.db }
func (s *SQLClient) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) { return s.db.QueryContext(ctx, query, args...) }
func (s *SQLClient) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row { return s.db.QueryRowContext(ctx, query, args...) }
func (s *SQLClient) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) { return s.db.ExecContext(ctx, query, args...) }
func (s *SQLClient) PingContext(ctx context.Context) error { return s.db.PingContext(ctx) }
func (s *SQLClient) Close() error { return s.db.Close() }

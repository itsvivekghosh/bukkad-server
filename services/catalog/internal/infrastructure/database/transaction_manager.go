package database

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txKey struct{}
type TransactionManager struct { pool *pgxpool.Pool }
func NewTransactionManager(pool *pgxpool.Pool) *TransactionManager { return &TransactionManager{pool: pool} }
func (tm *TransactionManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := tm.pool.Begin(ctx); if err != nil { return err }
	ctx = context.WithValue(ctx, txKey{}, tx)
	defer func() { if r := recover(); r != nil { _ = tx.Rollback(ctx); panic(r) } }()
	if err := fn(ctx); err != nil { if rbErr := tx.Rollback(ctx); rbErr != nil { return err }; return err }
	if err := tx.Commit(ctx); err != nil { return err }; return nil
}
func TxFromContext(ctx context.Context) (pgx.Tx, bool) { tx, ok := ctx.Value(txKey{}).(pgx.Tx); return tx, ok }

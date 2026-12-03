package gormx

import (
	"context"

	"gorm.io/gorm"
)

// TransactionManager manages database transactions
type TransactionManager struct {
	db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

// RunInTransaction executes a function within a database transaction
func (tm *TransactionManager) RunInTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return tm.db.WithContext(ctx).Transaction(fn)
}

// TransactionalRepository wraps a repository with transaction support
type TransactionalRepository struct {
	tm *TransactionManager
}

func NewTransactionalRepository(db *gorm.DB) *TransactionalRepository {
	return &TransactionalRepository{tm: NewTransactionManager(db)}
}

func (tr *TransactionalRepository) WithTransaction(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return tr.tm.RunInTransaction(ctx, fn)
}

// UnitOfWork pattern for complex operations
type UnitOfWork struct {
	tx *gorm.DB
}

func (tr *TransactionalRepository) Begin(ctx context.Context) (*UnitOfWork, error) {
	tx := tr.tm.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &UnitOfWork{tx: tx}, nil
}

func (uow *UnitOfWork) Commit() error {
	return uow.tx.Commit().Error
}

func (uow *UnitOfWork) Rollback() error {
	return uow.tx.Rollback().Error
}

func (uow *UnitOfWork) DB() *gorm.DB {
	return uow.tx
}
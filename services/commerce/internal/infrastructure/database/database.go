package database

import (
	"context"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	Pool          *Pool
	GORM          *GORMClient
	SQL           *SQLClient
	TxManager     *TransactionManager
	HealthChecker *HealthChecker
}

func NewDatabase(ctx context.Context, cfg Config) (*Database, error) {
	pool, err := NewPool(ctx, cfg)
	if err != nil { return nil, err }
	dsn := buildDSN(cfg)
	gormDB, err := gorm.Open(postgres.New(postgres.Config{DSN: dsn}), &gorm.Config{SkipDefaultTransaction: true, PrepareStmt: true})
	if err != nil { pool.Close(); return nil, err }
	sqlDB, err := gormDB.DB()
	if err != nil { pool.Close(); return nil, err }
	sqlDB.SetMaxOpenConns(int(cfg.MaxConns)); sqlDB.SetMaxIdleConns(int(cfg.MinConns))
	sqlDB.SetConnMaxLifetime(cfg.MaxConnLifetime); sqlDB.SetConnMaxIdleTime(cfg.MaxConnIdleTime)
	txManager := NewTransactionManager(pool.GetPool())
	healthChecker := NewHealthChecker(pool, 5*time.Second)
	return &Database{Pool: pool, GORM: NewGORMClient(gormDB), SQL: NewSQLClient(pool.GetPool()), TxManager: txManager, HealthChecker: healthChecker}, nil
}
func (d *Database) WithGORM(gormClient *GORMClient) *Database { d.GORM = gormClient; return d }
func (d *Database) WithSQL(sqlClient *SQLClient) *Database { d.SQL = sqlClient; return d }
func (d *Database) Close() { if d.SQL != nil { d.SQL.Close() }; if d.Pool != nil { d.Pool.Close() } }
func (d *Database) Ping(ctx context.Context) error { return d.Pool.HealthCheck(ctx) }
type Stat struct { MaxConns int32; OpenConns int32; IdleConns int32; AcquiredConns int32 }

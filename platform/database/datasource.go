package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolConfig struct {
	Host              string
	Port              int
	User              string
	Password          string
	Database          string
	SSLMode           string
	MaxConns          int32         // 500 for gateway/catalog/commerce, 300 for others
	MinConns          int32         // 100
	MaxConnLifetime   time.Duration // 30 * time.Minute
	MaxConnIdleTime   time.Duration // 5 * time.Minute
	HealthCheckPeriod time.Duration // 1 * time.Minute

	// Application name for pg_stat_activity identification
	AppName           string

	// NEW: Prepared statement cache
	PrepareThreshold int // Cache after 5 executions
	StmtCacheSize    int // 1000 statements per connection

	// NEW: Read replica routing
	ReadReplicaDSNs   []string
	ReadReplicaWeight []int // Weighted round-robin

	// Lifecycle hooks
	BeforeAcquire func(context.Context, *pgx.Conn) bool
	AfterRelease  func(*pgx.Conn) bool
}

// MultiPoolDataSource holds a primary pool and multiple read replica pools

func NewPoolFromDSN(ctx context.Context, dsn string, maxConns, minConns int32) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	config.MaxConns = maxConns
	config.MinConns = minConns
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 5 * time.Minute
	config.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	return pool, nil
}

func NewPoolFromDSNWithConfig(ctx context.Context, dsn string, cfg PoolConfig) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	config.MaxConns = cfg.MaxConns
	config.MinConns = cfg.MinConns
	config.MaxConnLifetime = cfg.MaxConnLifetime
	config.MaxConnIdleTime = cfg.MaxConnIdleTime
	config.HealthCheckPeriod = cfg.HealthCheckPeriod
	// pgxpool panics in backgroundHealthCheck on a non-positive period
	// (time.NewTicker). Callers routinely omit it in PoolConfig literals,
	// so fall back to safe nationwide defaults instead of overwriting the
	// sane ParseConfig defaults with zeros.
	if config.MaxConns <= 0 {
		config.MaxConns = 10
	}
	if config.MinConns < 0 {
		config.MinConns = 0
	}
	if config.MaxConnLifetime <= 0 {
		config.MaxConnLifetime = 30 * time.Minute
	}
	if config.MaxConnIdleTime <= 0 {
		config.MaxConnIdleTime = 5 * time.Minute
	}
	if config.HealthCheckPeriod <= 0 {
		config.HealthCheckPeriod = time.Minute
	}

	if cfg.PrepareThreshold > 0 {
		config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	return pool, nil
}

// MultiPoolDataSource was removed: it duplicated platform/datasource and was
// unused by any service. Read-replica routing lives in
// platform/database/readreplica (context) + platform/datasource.

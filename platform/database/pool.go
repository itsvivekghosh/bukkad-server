package database

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
)

type PoolConfig struct {
	Host              string
	Port              int
	User              string
	Password          string
	Database          string
	SSLMode           string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	PrepareThreshold  uint32
	BeforeAcquire     func(context.Context, *pgx.Conn) bool
	AfterRelease      func(*pgx.Conn) bool
}

func NewOptimizedPool(ctx context.Context, cfg *PoolConfig) (*pgxpool.Pool, error) {
	dsn := buildDSN(cfg)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Calculate optimal pool size.
	// If the caller explicitly set MaxConns (>0), treat it as authoritative so the
	// pool can be scaled above NumCPU*8 when the hardware/postgres allows it.
	// Otherwise fall back to the cpu*8 heuristic.
	numCPU := runtime.NumCPU()
	optimalMax := int32(numCPU * 8)
	if cfg.MaxConns > 0 {
		optimalMax = int32(cfg.MaxConns)
	}

	poolConfig.MaxConns = optimalMax
	poolConfig.MinConns = optimalMax / 4 // 25% warm connections
	if poolConfig.MinConns < 1 {
		poolConfig.MinConns = 1
	}
	if cfg.MinConns > 0 && int32(cfg.MinConns) < optimalMax {
		poolConfig.MinConns = int32(cfg.MinConns)
	}
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	if poolConfig.MaxConnLifetime == 0 {
		poolConfig.MaxConnLifetime = 5 * time.Minute
	}
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	if poolConfig.MaxConnIdleTime == 0 {
		poolConfig.MaxConnIdleTime = 1 * time.Minute
	}
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod
	if poolConfig.HealthCheckPeriod == 0 {
		poolConfig.HealthCheckPeriod = 30 * time.Second
	}

	// Apply a default statement/lock timeout so a single slow query cannot hold a
	// connection indefinitely and starve the pool. Callers can override via DSN
	// RuntimeParams by setting them on the parsed config afterwards.
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["statement_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = "5000" // 5s
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["lock_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = "2000" // 2s
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "10000" // 10s
	}

	// Lifecycle hooks - pgx/v5 uses *pgx.Conn instead of *pgxpool.Conn
	if cfg.BeforeAcquire != nil {
		poolConfig.BeforeAcquire = func(ctx context.Context, c *pgx.Conn) bool {
			return cfg.BeforeAcquire(ctx, c)
		}
	}
	if cfg.AfterRelease != nil {
		poolConfig.AfterRelease = func(c *pgx.Conn) bool {
			return cfg.AfterRelease(c)
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// Warm up pool
	for i := int32(0); i < poolConfig.MinConns; i++ {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			zap.L().Warn("failed to warm connection", zap.Error(err))
			break
		}
		conn.Release()
	}

	// Start metrics collector
	go collectPoolMetrics(pool)

	// Start auto-scaler
	go StartPoolAutoScaler(pool, 0.7)

	return pool, nil
}

func buildDSN(cfg *PoolConfig) string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.SSLMode,
	)
}

func collectPoolMetrics(pool *pgxpool.Pool) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		stats := pool.Stat()
		PoolAcquiredConns.Set(float64(stats.AcquiredConns()))
		PoolIdleConns.Set(float64(stats.IdleConns()))
		PoolTotalConns.Set(float64(stats.TotalConns()))
		PoolMaxConns.Set(float64(stats.MaxConns()))
		PoolEmptyAcquireCount.Add(float64(stats.EmptyAcquireCount()))
		PoolCanceledAcquireCount.Add(float64(stats.CanceledAcquireCount()))
		PoolAcquireDuration.Observe(stats.AcquireDuration().Seconds())
	}
}

// CalculateOptimalPool calculates optimal pool size based on CPU cores and storage type
func CalculateOptimalPool(cfg *PoolConfig) (maxConns, minConns int32) {
	cpu := runtime.NumCPU()

	// SSD/NVMe: 8 connections per core
	// HDD: 4 connections per core
	// Cloud managed DB: check provider limits (RDS: max_connections parameter)

	storageType := getStorageType() // "ssd" | "hdd" | "cloud"
	multiplier := map[string]int{"ssd": 8, "hdd": 4, "cloud": 6}[storageType]

	optimalMax := int32(cpu * multiplier)

	// Apply constraints
	if cfg.MaxConns > 0 && cfg.MaxConns < optimalMax {
		optimalMax = cfg.MaxConns
	}

	// Reserve 20% for superuser/admin connections
	if optimalMax > 900 { // PostgreSQL default max_connections = 100
		optimalMax = 900
	}

	minConns = optimalMax / 5 // 20% warm

	return optimalMax, minConns
}

func getStorageType() string {
	// In production, this could be determined from environment or cloud provider metadata
	return "ssd"
}

// StartPoolAutoScaler starts a background goroutine that monitors pool utilization
// and logs warnings when utilization exceeds target
func StartPoolAutoScaler(pool *pgxpool.Pool, targetUtilization float64) {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		for range ticker.C {
			stats := pool.Stat()
			if stats.MaxConns() == 0 {
				continue
			}
			utilization := float64(stats.AcquiredConns()) / float64(stats.MaxConns())

			if utilization > targetUtilization+0.1 {
				zap.L().Warn("pool_utilization_high",
					zap.Float64("utilization", utilization),
					zap.Int32("acquired", stats.AcquiredConns()),
					zap.Int32("max", stats.MaxConns()),
					zap.Float64("target", targetUtilization))
			}
		}
	}()
}

// Metrics
var (
	PoolAcquiredConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "pgx_pool_acquired_connections",
		Help: "Number of acquired connections",
	})
	PoolIdleConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "pgx_pool_idle_connections",
		Help: "Number of idle connections",
	})
	PoolTotalConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "pgx_pool_total_connections",
		Help: "Total connections in pool",
	})
	PoolMaxConns = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "pgx_pool_max_connections",
		Help: "Max connections in pool",
	})
	PoolEmptyAcquireCount = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "pgx_pool_empty_acquire_total",
		Help: "Total empty acquire count",
	})
	PoolCanceledAcquireCount = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "pgx_pool_canceled_acquire_total",
		Help: "Total canceled acquire count",
	})
	PoolAcquireDuration = prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "pgx_pool_acquire_duration_seconds",
		Help:    "Connection acquire duration",
		Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
	})
)

func init() {
	// Register pool metrics so saturation is observable in /metrics.
	prometheus.MustRegister(
		PoolAcquiredConns,
		PoolIdleConns,
		PoolTotalConns,
		PoolMaxConns,
		PoolEmptyAcquireCount,
		PoolCanceledAcquireCount,
		PoolAcquireDuration,
	)
}

// Pool is an alias for pgxpool.Pool.
type Pool = pgxpool.Pool

// PoolBudgetFromEnv resolves per-process pool sizes from an env var holding
// the TOTAL connection budget for the service across all processes
// (prefork children × replicas share it). When prefork is enabled the
// budget is divided by the number of child processes (runtime.NumCPU(),
// matching Fiber prefork) with a floor of 2 connections.
//
// Example: DB_MAX_CONNS=96 with prefork on an 8-CPU host yields 12 max
// conns per child process. Services should put PgBouncer (transaction
// pooling) between app pools and Postgres so budgets stay well under
// Postgres max_connections.
func PoolBudgetFromEnv(envName string, defaultTotal int32, prefork bool) (maxConns, minConns int32) {
	total := defaultTotal
	if v := os.Getenv(envName); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 {
			total = int32(n)
		}
	}
	perProcess := total
	if prefork {
		children := int32(runtime.NumCPU())
		if children < 1 {
			children = 1
		}
		perProcess = total / children
		if perProcess < 2 {
			perProcess = 2
		}
	}
	minConns = perProcess / 4
	if minConns < 1 {
		minConns = 1
	}
	if minConns >= perProcess {
		minConns = perProcess - 1
		if minConns < 1 {
			minConns = 1
		}
	}
	return perProcess, minConns
}

// NewPoolFromDSN creates a pgxpool from a DSN with explicit pool sizing and
// safety timeouts (statement/lock timeouts so one slow query cannot pin a
// connection forever). When PGBOUNCER_TRANSACTION_MODE=true the simple
// query protocol is forced, which is required for safe prepared-statement
// use behind transaction-mode PgBouncer.
func NewPoolFromDSN(ctx context.Context, dsn string, maxConns, minConns int32) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if maxConns > 0 {
		poolConfig.MaxConns = maxConns
	}
	if minConns > 0 {
		poolConfig.MinConns = minConns
	}
	poolConfig.MaxConnLifetime = 30 * time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute
	poolConfig.HealthCheckPeriod = 30 * time.Second
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["statement_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	}
	if _, ok := poolConfig.ConnConfig.RuntimeParams["lock_timeout"]; !ok {
		poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = "2000"
	}
	if os.Getenv("PGBOUNCER_TRANSACTION_MODE") == "true" {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}
	return pgxpool.NewWithConfig(ctx, poolConfig)
}

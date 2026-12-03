package database

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
)

type PoolConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	SSLMode         string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
	HealthCheckPeriod time.Duration
	PrepareThreshold uint32
	BeforeAcquire   func(context.Context, *pgx.Conn) bool
	AfterRelease    func(*pgx.Conn) bool
}

func NewOptimizedPool(ctx context.Context, cfg *PoolConfig) (*pgxpool.Pool, error) {
	dsn := buildDSN(cfg)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// Calculate optimal pool size
	// Rule: max_conns = cpu_cores * 8 (for SSD), min_conns = max_conns / 4
	numCPU := runtime.NumCPU()
	optimalMax := int32(numCPU * 8)
	if cfg.MaxConns > 0 && cfg.MaxConns < optimalMax {
		optimalMax = cfg.MaxConns
	}

	poolConfig.MaxConns = optimalMax
	poolConfig.MinConns = optimalMax / 4 // 25% warm connections
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	if poolConfig.MaxConnLifetime == 0 {
		poolConfig.MaxConnLifetime = 30 * time.Minute
	}
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	if poolConfig.MaxConnIdleTime == 0 {
		poolConfig.MaxConnIdleTime = 5 * time.Minute
	}
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod
	if poolConfig.HealthCheckPeriod == 0 {
		poolConfig.HealthCheckPeriod = 1 * time.Minute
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
// Pool is an alias for pgxpool.Pool.
type Pool = pgxpool.Pool

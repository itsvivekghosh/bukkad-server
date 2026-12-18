package pool

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PoolConfig holds configuration for connection pool
type PoolConfig struct {
	Host              string
	Port              int
	User              string
	Password          string
	Database          string
	SSLMode           string

	// Pool sizing
	MaxConns          int32 // Maximum connections in pool
	MinConns          int32 // Minimum connections to maintain
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration

	// Application identification
	AppName string

	// Statement caching (disable for PgBouncer transaction pooling)
	PrepareThreshold int
	StmtCacheSize    int

	// Read replica support
	ReadReplicaDSNs   []string
	ReadReplicaWeight []int

	// Lifecycle hooks
	BeforeAcquire func(context.Context, *pgx.Conn) bool
	AfterRelease  func(*pgx.Conn) bool

	// Auto-scaling
	EnableAutoScale  bool
	ScaleUpThreshold float64  // Utilization % to scale up
	ScaleDownThreshold float64 // Utilization % to scale down
	MaxPoolSize      int32    // Hard limit
}

// PoolManager manages a pool with auto-scaling and metrics
type PoolManager struct {
	primary   *pgxpool.Pool
	replicas  []*pgxpool.Pool
	config    PoolConfig
	stats     PoolStats
	mu        sync.RWMutex
	scaler    *AutoScaler
	closed    atomic.Bool
	wg        sync.WaitGroup
}

// PoolStats tracks pool performance
type PoolStats struct {
	mu                sync.RWMutex
	AcquiredConns     atomic.Int64
	IdleConns         atomic.Int64
	TotalConns        atomic.Int64
	MaxConns          atomic.Int64
	EmptyAcquires     atomic.Int64
	CanceledAcquires  atomic.Int64
	AcquireDurationNs atomic.Int64
	AcquireCount      atomic.Int64
	QueryCount        atomic.Int64
	QueryErrors       atomic.Int64
	QueryLatencyNs    atomic.Int64
}

func (s *PoolStats) RecordAcquire(duration time.Duration) {
	s.AcquiredConns.Add(1)
	s.AcquireDurationNs.Add(int64(duration))
	s.AcquireCount.Add(1)
}

func (s *PoolStats) RecordEmptyAcquire() {
	s.EmptyAcquires.Add(1)
}

func (s *PoolStats) RecordCanceledAcquire() {
	s.CanceledAcquires.Add(1)
}

func (s *PoolStats) RecordQuery(latency time.Duration, err error) {
	s.QueryCount.Add(1)
	s.QueryLatencyNs.Add(int64(latency))
	if err != nil {
		s.QueryErrors.Add(1)
	}
}

func (s *PoolStats) Get() (acquired, idle, total, max int32, emptyAcquires, canceledAcquires, avgAcquireNs, avgQueryLatencyNs int64, queryCount, queryErrors int64) {
	acquired = int32(s.AcquiredConns.Load())
	idle = int32(s.IdleConns.Load())
	total = int32(s.TotalConns.Load())
	max = int32(s.MaxConns.Load())
	emptyAcquires = s.EmptyAcquires.Load()
	canceledAcquires = s.CanceledAcquires.Load()

	acquireCount := s.AcquireCount.Load()
	if acquireCount > 0 {
		avgAcquireNs = s.AcquireDurationNs.Load() / acquireCount
	}

	queryCount = s.QueryCount.Load()
	queryErrors = s.QueryErrors.Load()
	if queryCount > 0 {
		avgQueryLatencyNs = s.QueryLatencyNs.Load() / queryCount
	}

	return
}

// AutoScaler automatically adjusts pool size based on utilization
type AutoScaler struct {
	pool       *PoolManager
	interval   time.Duration
	upThresh   float64
	downThresh float64
	maxSize    int32
	minSize    int32
	wg         sync.WaitGroup
	closed     atomic.Bool
}

func NewAutoScaler(pool *PoolManager, interval time.Duration, upThresh, downThresh float64, maxSize, minSize int32) *AutoScaler {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	if upThresh <= 0 {
		upThresh = 0.7
	}
	if downThresh <= 0 {
		downThresh = 0.3
	}

	return &AutoScaler{
		pool:       pool,
		interval:   interval,
		upThresh:   upThresh,
		downThresh: downThresh,
		maxSize:    maxSize,
		minSize:    minSize,
	}
}

func (as *AutoScaler) Start(ctx context.Context) {
	as.wg.Add(1)
	go as.run(ctx)
}

func (as *AutoScaler) run(ctx context.Context) {
	defer as.wg.Done()
	ticker := time.NewTicker(as.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if as.closed.Load() {
				return
			}
			as.evaluate()
		}
	}
}

func (as *AutoScaler) evaluate() {
	stats := as.pool.primary.Stat()
	if stats.MaxConns() == 0 {
		return
	}

	utilization := float64(stats.AcquiredConns()) / float64(stats.MaxConns())

	if utilization > as.upThresh && stats.MaxConns() < as.maxSize {
		// Scale up by 25%
		newSize := int32(float64(stats.MaxConns()) * 1.25)
		if newSize > as.maxSize {
			newSize = as.maxSize
		}
		as.resize(newSize)
	} else if utilization < as.downThresh && stats.MaxConns() > as.minSize {
		// Scale down by 10%
		newSize := int32(float64(stats.MaxConns()) * 0.9)
		if newSize < as.minSize {
			newSize = as.minSize
		}
		as.resize(newSize)
	}
}

func (as *AutoScaler) resize(newSize int32) {
	// In pgxpool, we can't dynamically resize. We'd need to recreate the pool.
	// This is a placeholder for the concept. In production, use a pool that supports dynamic resizing.
}

func (as *AutoScaler) Stop() {
	as.closed.Store(true)
	as.wg.Wait()
}

// NewPoolManager creates a new pool manager with auto-scaling
func NewPoolManager(ctx context.Context, cfg PoolConfig) (*PoolManager, error) {
	if cfg.MaxConns <= 0 {
		cfg.MaxConns = int32(runtime.NumCPU() * 8)
	}
	if cfg.MinConns <= 0 {
		cfg.MinConns = cfg.MaxConns / 4
	}
	if cfg.MaxConnLifetime <= 0 {
		cfg.MaxConnLifetime = 3600 * time.Second
	}
	if cfg.MaxConnIdleTime <= 0 {
		cfg.MaxConnIdleTime = 60 * time.Second
	}
	if cfg.HealthCheckPeriod <= 0 {
		cfg.HealthCheckPeriod = 30 * time.Second
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.SSLMode)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod

	// Simple protocol for PgBouncer transaction pooling
	poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	// Statement caching
	if cfg.PrepareThreshold > 0 {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeCacheStatement
	}

	// Runtime params
	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}
	poolConfig.ConnConfig.RuntimeParams["application_name"] = cfg.AppName
	poolConfig.ConnConfig.RuntimeParams["statement_timeout"] = "3000"
	poolConfig.ConnConfig.RuntimeParams["lock_timeout"] = "1000"
	poolConfig.ConnConfig.RuntimeParams["idle_in_transaction_session_timeout"] = "5000"

	// Lifecycle hooks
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

	primary, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create primary pool: %w", err)
	}

	pm := &PoolManager{
		primary: primary,
		config:  cfg,
	}

	// Create replica pools
	for i, dsn := range cfg.ReadReplicaDSNs {
		// Update DSN for replica
		replicaConfig, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			primary.Close()
			return nil, fmt.Errorf("parse replica config %d: %w", i, err)
		}
		replicaConfig.MaxConns = cfg.MaxConns / 2
		replicaConfig.MinConns = cfg.MinConns / 2
		replicaConfig.MaxConnLifetime = cfg.MaxConnLifetime
		replicaConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
		replicaConfig.HealthCheckPeriod = cfg.HealthCheckPeriod
		replicaConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

		replica, err := pgxpool.NewWithConfig(ctx, replicaConfig)
		if err != nil {
			primary.Close()
			return nil, fmt.Errorf("create replica %d: %w", i, err)
		}
		pm.replicas = append(pm.replicas, replica)
	}

	// Start metrics collector
	pm.wg.Add(1)
	go pm.collectMetrics()

	// Start auto-scaler
	if cfg.EnableAutoScale {
		pm.scaler = NewAutoScaler(pm, 30*time.Second, 0.7, 0.3, cfg.MaxPoolSize, cfg.MinConns)
		pm.scaler.Start(ctx)
	}

	// Warm up
	for i := int32(0); i < cfg.MinConns; i++ {
		conn, err := primary.Acquire(ctx)
		if err != nil {
			break
		}
		conn.Release()
	}

	return pm, nil
}

func (pm *PoolManager) collectMetrics() {
	defer pm.wg.Done()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if pm.closed.Load() {
				return
			}
			stats := pm.primary.Stat()
			pm.stats.AcquiredConns.Store(int64(stats.AcquiredConns()))
			pm.stats.IdleConns.Store(int64(stats.IdleConns()))
			pm.stats.TotalConns.Store(int64(stats.TotalConns()))
			pm.stats.MaxConns.Store(int64(stats.MaxConns()))
			pm.stats.EmptyAcquires.Store(int64(stats.EmptyAcquireCount()))
			pm.stats.CanceledAcquires.Store(int64(stats.CanceledAcquireCount()))
		}
	}
}

// Acquire acquires a connection from the primary pool
func (pm *PoolManager) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	start := time.Now()
	conn, err := pm.primary.Acquire(ctx)
	pm.stats.RecordAcquire(time.Since(start))
	if err != nil {
		if err == context.Canceled {
			pm.stats.RecordCanceledAcquire()
		} else {
			pm.stats.RecordEmptyAcquire()
		}
	}
	return conn, err
}

// AcquireRead acquires a connection from a replica (round-robin)
func (pm *PoolManager) AcquireRead(ctx context.Context) (*pgxpool.Conn, error) {
	if len(pm.replicas) == 0 {
		return pm.Acquire(ctx)
	}

	// Round-robin replica selection
	idx := int(pm.stats.QueryCount.Add(1)) % len(pm.replicas)
	return pm.replicas[idx].Acquire(ctx)
}

// Exec executes a query on the primary pool
func (pm *PoolManager) Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error) {
	start := time.Now()
	conn, err := pm.Acquire(ctx)
	if err != nil {
		pm.stats.RecordQuery(time.Since(start), err)
		return pgconn.CommandTag{}, err
	}
	defer conn.Release()

	result, err := conn.Exec(ctx, query, args...)
	pm.stats.RecordQuery(time.Since(start), err)
	return result, err
}

// Query executes a query on a replica
func (pm *PoolManager) Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error) {
	start := time.Now()
	conn, err := pm.AcquireRead(ctx)
	if err != nil {
		pm.stats.RecordQuery(time.Since(start), err)
		return nil, err
	}
	defer conn.Release()

	rows, err := conn.Query(ctx, query, args...)
	pm.stats.RecordQuery(time.Since(start), err)
	return rows, err
}

// QueryRow executes a query returning a single row on a replica
func (pm *PoolManager) QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row {
	conn, err := pm.AcquireRead(ctx)
	if err != nil {
		return &errorRow{err: err}
	}
	defer conn.Release()

	return conn.QueryRow(ctx, query, args...)
}

// GetStats returns pool statistics
func (pm *PoolManager) GetStats() (acquired, idle, total, max int32, emptyAcquires, canceledAcquires, avgAcquireNs, avgQueryLatencyNs int64, queryCount, queryErrors int64) {
	return pm.stats.Get()
}

// 	GetReplicaStats returns replica pool statistics
func (pm *PoolManager) GetReplicaStats() []PoolStats {
	stats := make([]PoolStats, len(pm.replicas))
	for i, r := range pm.replicas {
		s := r.Stat()
		stats[i].AcquiredConns.Store(int64(s.AcquiredConns()))
		stats[i].IdleConns.Store(int64(s.IdleConns()))
		stats[i].TotalConns.Store(int64(s.TotalConns()))
		stats[i].MaxConns.Store(int64(s.MaxConns()))
	}
	return stats
}

// Close closes all pools
func (pm *PoolManager) Close() error {
	pm.closed.Store(true)
	if pm.scaler != nil {
		pm.scaler.Stop()
	}
	pm.wg.Wait()

	var errs []error
	if pm.primary != nil {
		pm.primary.Close()
	}
	for _, r := range pm.replicas {
		r.Close()
	}

	if len(errs) > 0 {
		return fmt.Errorf("close errors: %v", errs)
	}
	return nil
}

// errorRow implements pgx.Row for error cases
type errorRow struct {
	err error
}

func (r *errorRow) Scan(dest ...interface{}) error { return r.err }
func (r *errorRow) ScanStruct(dest interface{}) error { return r.err }
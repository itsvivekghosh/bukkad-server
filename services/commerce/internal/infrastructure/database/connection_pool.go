package database

import (
	"context"
	"log/slog"
	"math/rand"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Config struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	User            string        `mapstructure:"user"`
	Password        string        `mapstructure:"password"`
	Name            string        `mapstructure:"name"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	MaxConns        int32         `mapstructure:"max_conns"`
	MinConns        int32         `mapstructure:"min_conns"`
	MaxConnLifetime time.Duration `mapstructure:"max_conn_lifetime"`
	MaxConnIdleTime time.Duration `mapstructure:"max_conn_idle_time"`
	// EnableStats enables periodic connection pool stats logging
	EnableStats       bool          `mapstructure:"enable_stats"`
	StatsInterval     time.Duration `mapstructure:"stats_interval"`
	// Read replicas for scaling read operations
	ReadReplicaDSNs   []string `mapstructure:"read_replica_dsns"`
	ReadReplicaWeight []int    `mapstructure:"read_replica_weight"`
	ReadMaxConns      int32    `mapstructure:"read_max_conns"`
	ReadMinConns      int32    `mapstructure:"read_min_conns"`
}

type Pool struct {
	pool         *pgxpool.Pool
	readPools    []*pgxpool.Pool
	readWeights  []int
	readIndex    uint64 // atomic counter for round-robin
	statsCancel  context.CancelFunc
	statsMu      sync.Mutex
}

func NewPool(ctx context.Context, cfg Config) (*Pool, error) {
	dsn := buildDSN(cfg)
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = time.Minute
	poolConfig.MaxConnIdleTime = 5 * time.Minute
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
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	p := &Pool{pool: pool}

	// Initialize read replica pools
	if len(cfg.ReadReplicaDSNs) > 0 {
		p.initReadPools(ctx, cfg)
	}

	// Start periodic stats collection if enabled
	if cfg.EnableStats {
		p.startStatsCollection(ctx, cfg.StatsInterval)
	}

	return p, nil
}

func (p *Pool) initReadPools(ctx context.Context, cfg Config) {
	readMaxConns := cfg.ReadMaxConns
	if readMaxConns == 0 {
		readMaxConns = cfg.MaxConns
	}
	readMinConns := cfg.ReadMinConns
	if readMinConns == 0 {
		readMinConns = cfg.MinConns
	}

	p.readPools = make([]*pgxpool.Pool, 0, len(cfg.ReadReplicaDSNs))
	p.readWeights = make([]int, 0, len(cfg.ReadReplicaDSNs))

	for i, dsn := range cfg.ReadReplicaDSNs {
		poolConfig, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			slog.Warn("Failed to parse read replica DSN", "index", i, "error", err)
			continue
		}
		poolConfig.MaxConns = readMaxConns
		poolConfig.MinConns = readMinConns
		poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
		poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
		poolConfig.HealthCheckPeriod = time.Minute
		poolConfig.MaxConnIdleTime = 5 * time.Minute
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

		readPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
		if err != nil {
			slog.Warn("Failed to create read replica pool", "index", i, "error", err)
			continue
		}
		if err := readPool.Ping(ctx); err != nil {
			readPool.Close()
			slog.Warn("Read replica ping failed", "index", i, "error", err)
			continue
		}

		p.readPools = append(p.readPools, readPool)
		weight := 1
		if i < len(cfg.ReadReplicaWeight) && cfg.ReadReplicaWeight[i] > 0 {
			weight = cfg.ReadReplicaWeight[i]
		}
		p.readWeights = append(p.readWeights, weight)
		slog.Info("Read replica pool initialized", "index", i, "weight", weight)
	}
}

// GetReadPool returns a read replica pool using weighted round-robin.
// Returns primary pool if no read replicas available.
func (p *Pool) GetReadPool() *pgxpool.Pool {
	if len(p.readPools) == 0 {
		return p.pool
	}

	// Weighted round-robin selection
	totalWeight := 0
	for _, w := range p.readWeights {
		totalWeight += w
	}
	if totalWeight == 0 {
		// Fallback to simple round-robin
		idx := atomic.AddUint64(&p.readIndex, 1) % uint64(len(p.readPools))
		return p.readPools[idx]
	}

	// Select based on weight
	r := rand.Intn(totalWeight)
	cumulative := 0
	for i, w := range p.readWeights {
		cumulative += w
		if r < cumulative {
			return p.readPools[i]
		}
	}
	// Fallback (should not happen)
	return p.readPools[0]
}

func buildDSN(cfg Config) string {
	sslMode := cfg.SSLMode
	if sslMode == "" {
		sslMode = "disable"
	}
	return "host=" + cfg.Host + " port=" + itoa(cfg.Port) + " user=" + cfg.User + " password=" + cfg.Password + " dbname=" + cfg.Name + " sslmode=" + sslMode
}
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var buf [12]byte
	pos := len(buf)
	neg := i < 0
	if neg {
		i = -i
	}
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func (p *Pool) GetPool() *pgxpool.Pool                { return p.pool }
func (p *Pool) Close()                                { p.pool.Close() }
func (p *Pool) HealthCheck(ctx context.Context) error { return p.pool.Ping(ctx) }
func (p *Pool) Stats() *pgxpool.Stat                  { return p.pool.Stat() }

// GetReadPools returns all read replica pools for monitoring
func (p *Pool) GetReadPools() []*pgxpool.Pool {
	return p.readPools
}

// startStatsCollection starts a background goroutine that logs connection pool stats periodically.
func (p *Pool) startStatsCollection(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	statsCtx, cancel := context.WithCancel(ctx)
	p.statsCancel = cancel
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-statsCtx.Done():
				return
			case <-ticker.C:
				p.logStats()
			}
		}
	}()
}

// logStats logs current connection pool statistics.
func (p *Pool) logStats() {
	stat := p.pool.Stat()
	slog.Info("database_pool_stats",
		"total_conns", stat.TotalConns(),
		"idle_conns", stat.IdleConns(),
		"acquired_conns", stat.AcquiredConns(),
		"max_conns", stat.MaxConns(),
		"constructing_conns", stat.ConstructingConns(),
	)
	// Log read pool stats
	for i, rp := range p.readPools {
		if rp != nil {
			rs := rp.Stat()
			slog.Info("database_read_pool_stats",
				"replica_index", i,
				"total_conns", rs.TotalConns(),
				"idle_conns", rs.IdleConns(),
				"acquired_conns", rs.AcquiredConns(),
				"max_conns", rs.MaxConns(),
			)
		}
	}
}

// StopStatsCollection stops the periodic stats collection.
func (p *Pool) StopStatsCollection() {
	p.statsMu.Lock()
	defer p.statsMu.Unlock()
	if p.statsCancel != nil {
		p.statsCancel()
		p.statsCancel = nil
	}
}

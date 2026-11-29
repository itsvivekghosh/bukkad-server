package datasource

import (
	"context"
	"database/sql"
	"sync"
	"sync/atomic"
	"time"
)

// Config holds database connection configuration.
type Config struct {
	Host            string        `json:"host" yaml:"host"`
	Port            int           `json:"port" yaml:"port"`
	Database        string        `json:"database" yaml:"database"`
	Username        string        `json:"username" yaml:"username"`
	Password        string        `json:"password" yaml:"password"`
	SSLMode         string        `json:"ssl_mode" yaml:"ssl_mode"`
	MaxOpenConns    int           `json:"max_open_conns" yaml:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns" yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime" yaml:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time" yaml:"conn_max_idle_time"`
}

// ReadReplicaProperties holds read replica configuration.
type ReadReplicaProperties struct {
	Enabled             bool          `json:"enabled" yaml:"enabled"`
	MaxLag              time.Duration `json:"max_lag" yaml:"max_lag"`
	RoutingStrategy     string        `json:"routing_strategy" yaml:"routing_strategy"`
	HealthCheckInterval time.Duration `json:"health_check_interval" yaml:"health_check_interval"`
}

// ReplicaRoutingConfig holds replica routing configuration.
type ReplicaRoutingConfig struct {
	Enabled           bool          `json:"enabled" yaml:"enabled"`
	MaxLag            time.Duration `json:"max_lag" yaml:"max_lag"`
	Strategy          string        `json:"strategy" yaml:"strategy"`
	FailoverToPrimary bool          `json:"failover_to_primary" yaml:"failover_to_primary"`
}

// ReplicaRoutingProperties holds replica routing properties (string durations).
type ReplicaRoutingProperties struct {
	Enabled             bool   `json:"enabled" yaml:"enabled"`
	MaxLag              string `json:"max_lag" yaml:"max_lag"`
	HealthCheckInterval string `json:"health_check_interval" yaml:"health_check_interval"`
	Strategy            string `json:"strategy" yaml:"strategy"`
	FailoverToPrimary   bool   `json:"failover_to_primary" yaml:"failover_to_primary"`
}

// PgBouncerProperties holds PgBouncer connection pool properties.
type PgBouncerProperties struct {
	Enabled          bool          `json:"enabled" yaml:"enabled"`
	PoolMode         string        `json:"pool_mode" yaml:"pool_mode"`
	MaxClientConn    int           `json:"max_client_conn" yaml:"max_client_conn"`
	DefaultPoolSize  int           `json:"default_pool_size" yaml:"default_pool_size"`
	MinPoolSize      int           `json:"min_pool_size" yaml:"min_pool_size"`
	ReservePoolSize  int           `json:"reserve_pool_size" yaml:"reserve_pool_size"`
	ReservePoolTimeout time.Duration `json:"reserve_pool_timeout" yaml:"reserve_pool_timeout"`
}

func NewPgBouncerProperties() *PgBouncerProperties {
	return &PgBouncerProperties{
		Enabled:         false,
		PoolMode:        "transaction",
		MaxClientConn:   100,
		DefaultPoolSize: 20,
		MinPoolSize:     5,
		ReservePoolSize: 5,
	}
}

// PgBouncerDataSourceConfig holds PgBouncer data source configuration.
type PgBouncerDataSourceConfig struct {
	Properties *PgBouncerProperties `json:"properties" yaml:"properties"`
}

// PgBouncerMetricsCollector collects PgBouncer metrics.
type PgBouncerMetricsCollector struct {
	requests   int64
	waitTime   int64 // nanoseconds
	poolUsage  float64
}

func NewPgBouncerMetricsCollector() *PgBouncerMetricsCollector {
	return &PgBouncerMetricsCollector{}
}

func (c *PgBouncerMetricsCollector) RecordRequest() {
	atomic.AddInt64(&c.requests, 1)
}

func (c *PgBouncerMetricsCollector) RecordWaitTime(d time.Duration) {
	atomic.AddInt64(&c.waitTime, int64(d))
}

func (c *PgBouncerMetricsCollector) SetPoolUsage(usage float64) {
	c.poolUsage = usage
}

func (c *PgBouncerMetricsCollector) GetMetrics() (int64, time.Duration, float64) {
	return atomic.LoadInt64(&c.requests), time.Duration(atomic.LoadInt64(&c.waitTime)), c.poolUsage
}

// Shard represents a database shard.
type Shard struct {
	ID       string `json:"id" yaml:"id"`
	Name     string `json:"name" yaml:"name"`
	Host     string `json:"host" yaml:"host"`
	Port     int    `json:"port" yaml:"port"`
	Database string `json:"database" yaml:"database"`
	Weight   int    `json:"weight" yaml:"weight"`
	Active   bool   `json:"active" yaml:"active"`
}

// ShardRouter routes queries to shards.
type ShardRouter struct {
	mu     sync.RWMutex
	shards map[string]*Shard
}

func NewShardRouter() *ShardRouter {
	return &ShardRouter{shards: make(map[string]*Shard)}
}

func (r *ShardRouter) RegisterShard(shard *Shard) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shards[shard.ID] = shard
}

func (r *ShardRouter) GetShard(id string) (*Shard, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.shards[id]
	return s, ok
}

func (r *ShardRouter) GetAllShards() []*Shard {
	r.mu.RLock()
	defer r.mu.RUnlock()
	shards := make([]*Shard, 0, len(r.shards))
	for _, s := range r.shards {
		if s.Active {
			shards = append(shards, s)
		}
	}
	return shards
}

func (r *ShardRouter) RouteByKey(key string) *Shard {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.shards) == 0 {
		return nil
	}
	// Simple hash-based routing
	hash := 0
	for _, c := range key {
		hash = 31*hash + int(c)
	}
	activeShards := make([]*Shard, 0)
	for _, s := range r.shards {
		if s.Active {
			activeShards = append(activeShards, s)
		}
	}
	if len(activeShards) == 0 {
		return nil
	}
	return activeShards[hash%len(activeShards)]
}

// DynamicHikariPoolConfig provides dynamic pool configuration.
type DynamicHikariPoolConfig struct {
	maxOpenConns int
	maxIdleConns int
}

func NewDynamicHikariPoolConfig() *DynamicHikariPoolConfig {
	return &DynamicHikariPoolConfig{maxOpenConns: 20, maxIdleConns: 10}
}

func (c *DynamicHikariPoolConfig) GetMaxOpenConns() int { return c.maxOpenConns }
func (c *DynamicHikariPoolConfig) GetMaxIdleConns() int { return c.maxIdleConns }
func (c *DynamicHikariPoolConfig) SetMaxOpenConns(v int) { c.maxOpenConns = v }
func (c *DynamicHikariPoolConfig) SetMaxIdleConns(v int) { c.maxIdleConns = v }

// ReplicaLagMetrics tracks replica lag.
type ReplicaLagMetrics struct {
	mu   sync.RWMutex
	lags map[string]time.Duration
}

func NewReplicaLagMetrics() *ReplicaLagMetrics {
	return &ReplicaLagMetrics{lags: make(map[string]time.Duration)}
}

func (m *ReplicaLagMetrics) RecordLag(replica string, lag time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lags[replica] = lag
}

func (m *ReplicaLagMetrics) GetLag(replica string) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lags[replica]
}

func (m *ReplicaLagMetrics) GetMaxLag() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var max time.Duration
	for _, lag := range m.lags {
		if lag > max {
			max = lag
		}
	}
	return max
}

func (m *ReplicaLagMetrics) GetAvgLag() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.lags) == 0 {
		return 0
	}
	var sum time.Duration
	for _, lag := range m.lags {
		sum += lag
	}
	return sum / time.Duration(len(m.lags))
}

// WriteFenceContext provides write fencing for sharding.
type WriteFenceContext struct {
	mu     sync.Mutex
	fences map[string]int64
	global int64
}

func NewWriteFenceContext() *WriteFenceContext {
	return &WriteFenceContext{fences: make(map[string]int64)}
}

func (w *WriteFenceContext) NextFence() int64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.global++
	return w.global
}

func (w *WriteFenceContext) GetFence(key string) (int64, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if key == "global" {
		return w.global, true
	}
	f, ok := w.fences[key]
	return f, ok
}

func (w *WriteFenceContext) SetFence(key string, value int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.fences[key] = value
}

// ReplicaInfo holds replica information.
type ReplicaInfo struct {
	Name     string
	Host     string
	Port     int
	Database string
	Lag      time.Duration
	Healthy  bool
}

// ReadReplicaContext holds read replica context.
type ReadReplicaContext struct {
	replicas []*ReplicaInfo
}

// LatencyAwareReplicaSelector selects replicas based on latency.
type LatencyAwareReplicaSelector struct {
	router   *Router
	metrics  *ReplicaLagMetrics
}

func NewLatencyAwareReplicaSelector(router *Router, metrics *ReplicaLagMetrics) *LatencyAwareReplicaSelector {
	return &LatencyAwareReplicaSelector{router: router, metrics: metrics}
}

func (s *LatencyAwareReplicaSelector) Select(ctx context.Context) (*sql.DB, error) {
	if s.router == nil {
		return nil, nil
	}
	return s.router.Read(ctx, "default")
}

func (s *LatencyAwareReplicaSelector) ReportLag(replica string, lag time.Duration) {
	if s.metrics != nil {
		s.metrics.RecordLag(replica, lag)
	}
}

func (s *LatencyAwareReplicaSelector) MarkUnhealthy(replica string) {
	// Implementation would mark replica as unhealthy
}

// ReadReplicaRoutingDataSource routes reads to replicas.
type ReadReplicaRoutingDataSource struct {
	writeDB   *sql.DB
	selector  *LatencyAwareReplicaSelector
	useReplica bool
}

func NewReadReplicaRoutingDataSource(writeDB *sql.DB, selector *LatencyAwareReplicaSelector) *ReadReplicaRoutingDataSource {
	return &ReadReplicaRoutingDataSource{writeDB: writeDB, selector: selector, useReplica: true}
}

func (d *ReadReplicaRoutingDataSource) SetUseReplica(use bool) {
	d.useReplica = use
}

func (d *ReadReplicaRoutingDataSource) GetClient(ctx context.Context) (*sql.DB, error) {
	if !d.useReplica || d.selector == nil {
		return d.writeDB, nil
	}
	return d.selector.Select(ctx)
}

// ReadReplicaAspect is an AOP aspect for read replicas.
type ReadReplicaAspect struct{}

func NewReadReplicaAspect() *ReadReplicaAspect {
	return &ReadReplicaAspect{}
}

// UseReadReplica marks a method to use read replica.
type UseReadReplica struct{}

func NewUseReadReplica() *UseReadReplica {
	return &UseReadReplica{}
}

// Router provides read/write splitting and tenant-based DB routing.
type Router struct {
	mu        sync.RWMutex
	readDBs   map[string]*sql.DB
	writeDB   *sql.DB
	tenantDBs map[string]*sql.DB // tenantID -> DB
}

func NewRouter(writeDB *sql.DB) *Router {
	return &Router{
		readDBs:   make(map[string]*sql.DB),
		writeDB:   writeDB,
		tenantDBs: make(map[string]*sql.DB),
	}
}

func (r *Router) AddReadReplica(name string, db *sql.DB) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.readDBs[name] = db
}

func (r *Router) Read(ctx context.Context, replica string) (*sql.DB, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if db, ok := r.readDBs[replica]; ok {
		return db, nil
	}
	return r.writeDB, nil
}

func (r *Router) Write(ctx context.Context) *sql.DB {
	return r.writeDB
}

func (r *Router) TenantDB(tenantID string) (*sql.DB, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	db, ok := r.tenantDBs[tenantID]
	return db, ok
}

func (r *Router) RegisterTenantDB(tenantID string, db *sql.DB) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tenantDBs[tenantID] = db
}

// ReadReplica provides read replica connection management.
type ReadReplica struct {
	router *Router
}

func NewReadReplica(router *Router) *ReadReplica {
	return &ReadReplica{router: router}
}

func (rr *ReadReplica) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	db, err := rr.router.Read(ctx, "default")
	if err != nil {
		return nil, err
	}
	return db.QueryContext(ctx, query, args...)
}

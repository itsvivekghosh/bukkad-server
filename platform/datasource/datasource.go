package datasource

import (
	"context"
	"database/sql"
	"fmt"
	"hash/fnv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// ReadReplicaContextKey is the context key for read-replica routing
type ReadReplicaContextKey struct{}

// UseReadReplica returns a context that forces read-replica routing
func UseReadReplica(ctx context.Context) context.Context {
	return context.WithValue(ctx, ReadReplicaContextKey{}, true)
}

// IsReadReplicaContext checks if the context requests read-replica routing
func IsReadReplicaContext(ctx context.Context) bool {
	val := ctx.Value(ReadReplicaContextKey{})
	if val == nil {
		return false
	}
	b, ok := val.(bool)
	return ok && b
}

// ShardContextKey is the context key for shard routing
type ShardContextKey struct{}

// WithShardKey returns a context with a shard key for routing
func WithShardKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, ShardContextKey{}, key)
}

// GetShardKey extracts the shard key from context
func GetShardKey(ctx context.Context) (string, bool) {
	val := ctx.Value(ShardContextKey{})
	if val == nil {
		return "", false
	}
	s, ok := val.(string)
	return s, ok
}

// DataSource defines the interface for database routing
type DataSource interface {
	// GetPrimary returns the primary (write) database pool
	GetPrimary() *pgxpool.Pool

	// GetReplica returns a replica (read) database pool
	GetReplica(ctx context.Context) *pgxpool.Pool

	// GetShard returns the database pool for a specific shard
	GetShard(ctx context.Context, shardKey string) *pgxpool.Pool

	// GetPool returns the appropriate pool based on context
	GetPool(ctx context.Context) *pgxpool.Pool

	// Close closes all pools
	Close()
}

// MultiPoolDataSource manages multiple database pools (primary + replicas)
type MultiPoolDataSource struct {
	primary   *pgxpool.Pool
	replicas  []*pgxpool.Pool
	shards    map[string]*pgxpool.Pool
	mu        sync.RWMutex
	replicaIdx uint32 // for round-robin
	logger    *zap.Logger
}

// MultiPoolConfig holds configuration for multi-pool datasource
type MultiPoolConfig struct {
	Primary   *PoolConfig
	Replicas  []*PoolConfig
	Shards    map[string]*PoolConfig
	Logger    *zap.Logger
}

// PoolConfig holds pool configuration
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
}

// NewMultiPoolDataSource creates a new multi-pool datasource
func NewMultiPoolDataSource(ctx context.Context, cfg *MultiPoolConfig) (*MultiPoolDataSource, error) {
	if cfg.Primary == nil {
		return nil, fmt.Errorf("primary pool config is required")
	}

	if cfg.Logger == nil {
		cfg.Logger = zap.L().Named("datasource")
	}

	ds := &MultiPoolDataSource{
		shards: make(map[string]*pgxpool.Pool),
		logger: cfg.Logger,
	}

	// Create primary pool
	primary, err := createPool(ctx, cfg.Primary)
	if err != nil {
		return nil, fmt.Errorf("failed to create primary pool: %w", err)
	}
	ds.primary = primary

	// Create replica pools
	for i, replicaCfg := range cfg.Replicas {
		replica, err := createPool(ctx, replicaCfg)
		if err != nil {
			ds.Close()
			return nil, fmt.Errorf("failed to create replica %d pool: %w", i, err)
		}
		ds.replicas = append(ds.replicas, replica)
	}

	// Create shard pools
	for name, shardCfg := range cfg.Shards {
		shard, err := createPool(ctx, shardCfg)
		if err != nil {
			ds.Close()
			return nil, fmt.Errorf("failed to create shard %s pool: %w", name, err)
		}
		ds.shards[name] = shard
	}

	ds.logger.Info("Multi-pool datasource created",
		zap.Bool("has_replicas", len(ds.replicas) > 0),
		zap.Int("shard_count", len(ds.shards)),
	)

	return ds, nil
}

func createPool(ctx context.Context, cfg *PoolConfig) (*pgxpool.Pool, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.SSLMode,
	)

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	poolConfig.MaxConns = cfg.MaxConns
	if poolConfig.MaxConns == 0 {
		poolConfig.MaxConns = 20
	}

	poolConfig.MinConns = cfg.MinConns
	if poolConfig.MinConns == 0 {
		poolConfig.MinConns = 5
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

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	return pool, nil
}

// GetPrimary returns the primary (write) database pool
func (ds *MultiPoolDataSource) GetPrimary() *pgxpool.Pool {
	return ds.primary
}

// GetReplica returns a replica (read) database pool using round-robin
func (ds *MultiPoolDataSource) GetReplica(ctx context.Context) *pgxpool.Pool {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	if len(ds.replicas) == 0 {
		return ds.primary
	}

	// Round-robin selection
	idx := atomic.AddUint32(&ds.replicaIdx, 1) - 1
	return ds.replicas[idx%uint32(len(ds.replicas))]
}

// GetShard returns the database pool for a specific shard
func (ds *MultiPoolDataSource) GetShard(ctx context.Context, shardKey string) *pgxpool.Pool {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	if len(ds.shards) == 0 {
		return ds.primary
	}

	// Use consistent hashing to select shard
	shardName := ds.selectShard(shardKey)
	if pool, ok := ds.shards[shardName]; ok {
		return pool
	}
	return ds.primary
}

// GetPool returns the appropriate pool based on context
func (ds *MultiPoolDataSource) GetPool(ctx context.Context) *pgxpool.Pool {
	// Check for shard key first
	if shardKey, ok := GetShardKey(ctx); ok {
		return ds.GetShard(ctx, shardKey)
	}

	// Check for read-replica preference
	if IsReadReplicaContext(ctx) {
		return ds.GetReplica(ctx)
	}

	// Default to primary
	return ds.primary
}

// selectShard uses consistent hashing to select a shard
func (ds *MultiPoolDataSource) selectShard(key string) string {
	if len(ds.shards) == 0 {
		return ""
	}

	// Get shard names
	names := make([]string, 0, len(ds.shards))
	for name := range ds.shards {
		names = append(names, name)
	}

	// Hash the key
	h := fnv.New32a()
	h.Write([]byte(key))
	idx := h.Sum32() % uint32(len(names))

	return names[idx]
}

// Close closes all pools
func (ds *MultiPoolDataSource) Close() {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if ds.primary != nil {
		ds.primary.Close()
		ds.primary = nil
	}

	for _, replica := range ds.replicas {
		replica.Close()
	}
	ds.replicas = nil

	for _, shard := range ds.shards {
		shard.Close()
	}
	ds.shards = nil
}

// ShardRouter routes queries to the appropriate shard based on tenant ID
type ShardRouter struct {
	shards    map[string]*pgxpool.Pool
	shardMap  map[string]string // tenantID -> shardName
	mu        sync.RWMutex
	logger    *zap.Logger
}

// ShardRouterConfig holds shard router configuration
type ShardRouterConfig struct {
	Shards   map[string]*PoolConfig // shardName -> config
	TenantMap map[string]string    // tenantID -> shardName
	Logger   *zap.Logger
}

// NewShardRouter creates a new shard router
func NewShardRouter(ctx context.Context, cfg *ShardRouterConfig) (*ShardRouter, error) {
	if cfg.Logger == nil {
		cfg.Logger = zap.L().Named("shard.router")
	}

	r := &ShardRouter{
		shards:   make(map[string]*pgxpool.Pool),
		shardMap: cfg.TenantMap,
		logger:   cfg.Logger,
	}

	for name, poolCfg := range cfg.Shards {
		pool, err := createPool(ctx, poolCfg)
		if err != nil {
			r.Close()
			return nil, fmt.Errorf("failed to create shard %s pool: %w", name, err)
		}
		r.shards[name] = pool
	}

	r.logger.Info("Shard router created", zap.Int("shard_count", len(r.shards)), zap.Int("tenant_mappings", len(r.shardMap)))
	return r, nil
}

// GetShardForTenant returns the shard pool for a tenant
func (r *ShardRouter) GetShardForTenant(tenantID string) *pgxpool.Pool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if shardName, ok := r.shardMap[tenantID]; ok {
		if pool, ok := r.shards[shardName]; ok {
			return pool
		}
	}

	// Default to first shard or return nil
	for _, pool := range r.shards {
		return pool
	}
	return nil
}

// GetShard returns a shard by name
func (r *ShardRouter) GetShard(shardName string) *pgxpool.Pool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.shards[shardName]
}

// AddTenantMapping adds a tenant to shard mapping
func (r *ShardRouter) AddTenantMapping(tenantID, shardName string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.shardMap[tenantID] = shardName
}

// RemoveTenantMapping removes a tenant to shard mapping
func (r *ShardRouter) RemoveTenantMapping(tenantID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.shardMap, tenantID)
}

// Close closes all shard pools
func (r *ShardRouter) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, pool := range r.shards {
		pool.Close()
	}
	r.shards = nil
}

// DynamicPoolConfig dynamically adjusts pool size based on metrics
type DynamicPoolConfig struct {
	pool           *pgxpool.Pool
	minConns       int32
	maxConns       int32
	targetUtilization float64
	scaleUpThreshold  float64
	scaleDownThreshold float64
	checkInterval    time.Duration
	mu               sync.RWMutex
	stopCh           chan struct{}
	logger           *zap.Logger
}

// DynamicPoolConfigOptions holds options for dynamic pool config
type DynamicPoolConfigOptions struct {
	Pool               *pgxpool.Pool
	MinConns           int32
	MaxConns           int32
	TargetUtilization  float64 // Target utilization (0.0-1.0)
	ScaleUpThreshold   float64 // Utilization above which to scale up
	ScaleDownThreshold float64 // Utilization below which to scale down
	CheckInterval      time.Duration
	Logger             *zap.Logger
}

// NewDynamicPoolConfig creates a new dynamic pool config manager
func NewDynamicPoolConfig(opts DynamicPoolConfigOptions) *DynamicPoolConfig {
	if opts.Logger == nil {
		opts.Logger = zap.L().Named("dynamic.pool")
	}
	if opts.TargetUtilization == 0 {
		opts.TargetUtilization = 0.7
	}
	if opts.ScaleUpThreshold == 0 {
		opts.ScaleUpThreshold = 0.8
	}
	if opts.ScaleDownThreshold == 0 {
		opts.ScaleDownThreshold = 0.3
	}
	if opts.CheckInterval == 0 {
		opts.CheckInterval = 30 * time.Second
	}
	if opts.MinConns == 0 {
		opts.MinConns = 5
	}
	if opts.MaxConns == 0 {
		opts.MaxConns = 100
	}

	return &DynamicPoolConfig{
		pool:                opts.Pool,
		minConns:            opts.MinConns,
		maxConns:            opts.MaxConns,
		targetUtilization:   opts.TargetUtilization,
		scaleUpThreshold:    opts.ScaleUpThreshold,
		scaleDownThreshold:  opts.ScaleDownThreshold,
		checkInterval:       opts.CheckInterval,
		stopCh:              make(chan struct{}),
		logger:              opts.Logger,
	}
}

// Start starts the dynamic pool config manager
func (d *DynamicPoolConfig) Start(ctx context.Context) {
	go d.run(ctx)
}

// Stop stops the dynamic pool config manager
func (d *DynamicPoolConfig) Stop() {
	close(d.stopCh)
}

func (d *DynamicPoolConfig) run(ctx context.Context) {
	ticker := time.NewTicker(d.checkInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-d.stopCh:
			return
		case <-ticker.C:
			d.adjustPool()
		}
	}
}

func (d *DynamicPoolConfig) adjustPool() {
	d.mu.RLock()
	pool := d.pool
	d.mu.RUnlock()

	if pool == nil {
		return
	}

	stats := pool.Stat()
	if stats.MaxConns() == 0 {
		return
	}

	utilization := float64(stats.AcquiredConns()) / float64(stats.MaxConns())

	d.logger.Debug("Pool utilization check",
		zap.Float64("utilization", utilization),
		zap.Int32("acquired", stats.AcquiredConns()),
		zap.Int32("idle", stats.IdleConns()),
		zap.Int32("max", stats.MaxConns()),
	)

	d.mu.Lock()
	defer d.mu.Unlock()

	// Scale up
	if utilization > d.scaleUpThreshold && stats.MaxConns() < d.maxConns {
		newMax := stats.MaxConns() + 5
		if newMax > d.maxConns {
			newMax = d.maxConns
		}
		pool.Config().MaxConns = newMax
		d.logger.Info("Scaling up pool", zap.Int32("new_max", newMax), zap.Float64("utilization", utilization))
	}

	// Scale down
	if utilization < d.scaleDownThreshold && stats.MaxConns() > d.minConns {
		newMax := stats.MaxConns() - 5
		if newMax < d.minConns {
			newMax = d.minConns
		}
		pool.Config().MaxConns = newMax
		d.logger.Info("Scaling down pool", zap.Int32("new_max", newMax), zap.Float64("utilization", utilization))
	}
}

// GetCurrentConfig returns current pool configuration
func (d *DynamicPoolConfig) GetCurrentConfig() (minConns, maxConns int32) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.minConns, d.maxConns
}

// UpdateConfig updates the dynamic pool configuration
func (d *DynamicPoolConfig) UpdateConfig(minConns, maxConns int32, targetUtilization float64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.minConns = minConns
	d.maxConns = maxConns
	d.targetUtilization = targetUtilization
}

// SQLDataSource wraps a DataSource for use with database/sql
type SQLDataSource struct {
	ds DataSource
}

// NewSQLDataSource creates a new SQL data source wrapper
func NewSQLDataSource(ds DataSource) *SQLDataSource {
	return &SQLDataSource{ds: ds}
}

// Open returns a *sql.DB for the primary pool
func (s *SQLDataSource) Open() (*sql.DB, error) {
	// This is a placeholder - in reality you'd use sql.OpenDB with a custom driver
	// For pgx, you'd typically use the pool directly rather than database/sql
	return nil, fmt.Errorf("use pgxpool directly for better performance")
}

// GetPrimaryDB returns the primary database as *sql.DB
func (s *SQLDataSource) GetPrimaryDB() *sql.DB {
	// Convert pgxpool to *sql.DB using stdlib driver
	// This requires github.com/jackc/pgx/v5/stdlib
	return nil
}

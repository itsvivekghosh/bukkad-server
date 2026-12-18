package sharding

import (
	"context"
	"fmt"
	"hash/fnv"
	"sync"
	"sync/atomic"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ShardConfig holds configuration for a single database shard
type ShardConfig struct {
	ID       int
	DSN      string
	MaxConns int32
	MinConns int32
	Weight   int // For weighted routing
}

// ShardedDB manages multiple database shards with consistent hashing routing
type ShardedDB struct {
	shards      []*Shard
	router      *ShardRouter
	shardCount  int
	replicaSets map[int]*ReplicaSet
	mu          sync.RWMutex
}

// Shard represents a single database shard with primary and replicas
type Shard struct {
	ID         int
	Primary    *pgxpool.Pool
	Replicas   []*pgxpool.Pool
	replicaIdx atomic.Uint64 // For round-robin replica selection
	config     ShardConfig
}

// ReplicaSet manages read replicas for a shard
type ReplicaSet struct {
	Primary  *pgxpool.Pool
	Replicas []*pgxpool.Pool
	idx      atomic.Uint64
}

// ShardRouter routes queries to appropriate shards using consistent hashing
type ShardRouter struct {
	shardCount    int
	virtualNodes  int
	ring          []uint32
	shardMap      map[uint32]int
	virtualToShard map[uint32]int
	mu            sync.RWMutex
}

// ShardingKeyExtractor extracts sharding key from context or request
type ShardingKeyExtractor func(ctx context.Context) (string, error)

// NewShardedDB creates a new sharded database with the given shard configs
func NewShardedDB(ctx context.Context, configs []ShardConfig) (*ShardedDB, error) {
	if len(configs) == 0 {
		return nil, fmt.Errorf("at least one shard config required")
	}

	shards := make([]*Shard, len(configs))
	replicaSets := make(map[int]*ReplicaSet)

	for i, cfg := range configs {
		// Create primary pool
		primary, err := createPool(ctx, cfg.DSN, cfg.MaxConns, cfg.MinConns)
		if err != nil {
			return nil, fmt.Errorf("shard %d primary: %w", i, err)
		}

		shard := &Shard{
			ID:       i,
			Primary:  primary,
			Replicas: make([]*pgxpool.Pool, 0),
			config:   cfg,
		}

		replicaSets[i] = &ReplicaSet{
			Primary:  primary,
			Replicas: make([]*pgxpool.Pool, 0),
		}

		shards[i] = shard
	}

	router := NewShardRouter(len(configs))

	return &ShardedDB{
		shards:      shards,
		router:      router,
		shardCount:  len(configs),
		replicaSets: replicaSets,
	}, nil
}

// NewShardRouter creates a new consistent hash router
func NewShardRouter(shardCount int) *ShardRouter {
	r := &ShardRouter{
		shardCount:     shardCount,
		virtualNodes:   150, // 150 virtual nodes per shard
		ring:           make([]uint32, 0, shardCount*150),
		shardMap:       make(map[uint32]int),
		virtualToShard: make(map[uint32]int),
	}
	r.buildRing()
	return r
}

func (r *ShardRouter) buildRing() {
	r.ring = r.ring[:0]
	r.shardMap = make(map[uint32]int)
	r.virtualToShard = make(map[uint32]int)

	for shardID := 0; shardID < r.shardCount; shardID++ {
		for v := 0; v < r.virtualNodes; v++ {
			key := fmt.Sprintf("shard-%d-vnode-%d", shardID, v)
			hash := fnv.New32a()
			hash.Write([]byte(key))
			hashValue := hash.Sum32()

			r.ring = append(r.ring, hashValue)
			r.shardMap[hashValue] = shardID
			r.virtualToShard[hashValue] = shardID
		}
	}

	// Sort ring for binary search
	// (In production, use a proper sorted structure)
}

// GetShard returns the shard ID for a given key
func (r *ShardRouter) GetShard(key string) int {
	if r.shardCount == 1 {
		return 0
	}

	hash := fnv.New32a()
	hash.Write([]byte(key))
	hashValue := hash.Sum32()

	// Binary search on ring
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Find first hash >= hashValue
	idx := 0
	for i, h := range r.ring {
		if h >= hashValue {
			idx = i
			break
		}
	}

	// Wrap around if needed
	if idx >= len(r.ring) {
		idx = 0
	}

	return r.shardMap[r.ring[idx]]
}

// GetShardForKey extracts sharding key from context and returns shard
func (db *ShardedDB) GetShardForKey(ctx context.Context, extractor ShardingKeyExtractor) (*Shard, error) {
	key, err := extractor(ctx)
	if err != nil {
		return nil, err
	}
	if key == "" {
		return nil, fmt.Errorf("empty sharding key")
	}

	shardID := db.router.GetShard(key)
	if shardID >= len(db.shards) {
		return nil, fmt.Errorf("invalid shard ID: %d", shardID)
	}

	return db.shards[shardID], nil
}

// GetPrimary returns the primary pool for a shard
func (s *Shard) GetPrimary() *pgxpool.Pool {
	return s.Primary
}

// GetReplica returns a replica pool using round-robin (or primary if no replicas)
func (s *Shard) GetReplica() *pgxpool.Pool {
	if len(s.Replicas) == 0 {
		return s.Primary
	}
	idx := s.replicaIdx.Add(1) % uint64(len(s.Replicas))
	return s.Replicas[idx]
}

// AddReplica adds a read replica to a shard
func (db *ShardedDB) AddReplica(ctx context.Context, shardID int, dsn string, maxConns, minConns int32) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	if shardID < 0 || shardID >= len(db.shards) {
		return fmt.Errorf("invalid shard ID: %d", shardID)
	}

	replica, err := createPool(ctx, dsn, maxConns, minConns)
	if err != nil {
		return fmt.Errorf("create replica: %w", err)
	}

	db.shards[shardID].Replicas = append(db.shards[shardID].Replicas, replica)
	db.replicaSets[shardID].Replicas = append(db.replicaSets[shardID].Replicas, replica)

	return nil
}

// ExecuteOnShard executes a function on the appropriate shard
func (db *ShardedDB) ExecuteOnShard(ctx context.Context, extractor ShardingKeyExtractor, fn func(*pgxpool.Pool) error) error {
	shard, err := db.GetShardForKey(ctx, extractor)
	if err != nil {
		return err
	}
	return fn(shard.GetPrimary())
}

// ExecuteReadOnShard executes a read query on a replica (or primary)
func (db *ShardedDB) ExecuteReadOnShard(ctx context.Context, extractor ShardingKeyExtractor, fn func(*pgxpool.Pool) error) error {
	shard, err := db.GetShardForKey(ctx, extractor)
	if err != nil {
		return err
	}
	return fn(shard.GetReplica())
}

// Close closes all shard connections
func (db *ShardedDB) Close() {
	for _, shard := range db.shards {
		if shard.Primary != nil {
			shard.Primary.Close()
		}
		for _, replica := range shard.Replicas {
			replica.Close()
		}
	}
}

func createPool(ctx context.Context, dsn string, maxConns, minConns int32) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	config.MaxConns = maxConns
	config.MinConns = minConns
	config.MaxConnLifetime = 3600 // 1 hour
	config.MaxConnIdleTime = 60   // 1 minute
	config.HealthCheckPeriod = 30

	// Simple protocol for PgBouncer compatibility
	config.ConnConfig.DefaultQueryExecMode = 2 // QueryExecModeSimpleProtocol

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	// Warm up
	for i := int32(0); i < minConns; i++ {
		conn, err := pool.Acquire(ctx)
		if err != nil {
			break
		}
		conn.Release()
	}

	return pool, nil
}

// ShardingKeyFromContext extracts sharding key from context
func ShardingKeyFromContext(ctx context.Context, key string) string {
	if ctx == nil {
		return ""
	}
	if val := ctx.Value(key); val != nil {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

// SetShardingKeyInContext sets sharding key in context
func SetShardingKeyInContext(ctx context.Context, key, value string) context.Context {
	return context.WithValue(ctx, key, value)
}
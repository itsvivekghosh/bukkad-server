package redis

import (
	"context"
	"crypto/tls"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bhukkad/admin/pkg/logger"
	"github.com/bhukkad/platform/config"
)

// RedisClient wraps go-redis client (single node or cluster) with logging.
type RedisClient struct {
	client     *redis.Client
	cluster    *redis.ClusterClient
	log        *logger.Logger
	isCluster  bool
}

// RedisConfig holds Redis configuration.
type RedisConfig struct {
	Host           string
	Port           int
	Password       string
	DB             int
	PoolSize       int
	ClusterEnabled bool
	ClusterNodes   string
	TLSEnabled     bool
	TLSCAFile      string
	TLSCertFile    string
	TLSKeyFile     string
	TLSSkipVerify  bool
}

// NewRedisClient creates a new Redis client (single node or cluster).
func NewRedisClient(cfg RedisConfig, log *logger.Logger) (*RedisClient, error) {
	var tlsConfig *tls.Config
	if cfg.TLSEnabled {
		tlsConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: cfg.TLSSkipVerify,
		}
	}

	if cfg.ClusterEnabled {
		return newClusterClient(cfg, log, tlsConfig)
	}
	return newSingleClient(cfg, log, tlsConfig)
}

func newSingleClient(cfg RedisConfig, log *logger.Logger, tlsConfig *tls.Config) (*RedisClient, error) {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: 5,
		TLSConfig:    tlsConfig,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisClient{client: client, log: log, isCluster: false}, nil
}

func newClusterClient(cfg RedisConfig, log *logger.Logger, tlsConfig *tls.Config) (*RedisClient, error) {
	nodes := strings.Split(cfg.ClusterNodes, ",")
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no cluster nodes provided")
	}

	client := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:         nodes,
		Password:      cfg.Password,
		PoolSize:      cfg.PoolSize,
		MinIdleConns:  5,
		TLSConfig:     tlsConfig,
		ReadOnly:      false,
		RouteByLatency: true,
		RouteRandomly:  false,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis Cluster: %w", err)
	}

	// Verify cluster slots coverage
	if err := verifyClusterSlots(ctx, client); err != nil {
		log.WarnContext(ctx, "cluster slots verification failed", "error", err)
	}

	return &RedisClient{cluster: client, log: log, isCluster: true}, nil
}

func verifyClusterSlots(ctx context.Context, client *redis.ClusterClient) error {
	slots, err := client.ClusterSlots(ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to get cluster slots: %w", err)
	}

	totalSlots := 0
	for _, slot := range slots {
		totalSlots += int(slot.End - slot.Start + 1)
	}

	if totalSlots != 16384 {
		return fmt.Errorf("incomplete slot coverage: %d/16384 slots", totalSlots)
	}

	return nil
}

// Client returns the underlying go-redis client.
func (r *RedisClient) Client() *redis.Client {
	return r.client
}

// ClusterClient returns the underlying cluster client if in cluster mode.
func (r *RedisClient) ClusterClient() *redis.ClusterClient {
	return r.cluster
}

// IsCluster returns true if using Redis Cluster mode.
func (r *RedisClient) IsCluster() bool {
	return r.isCluster
}

// Get retrieves a value from Redis.
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	start := time.Now()
	var val string
	var err error

	if r.isCluster {
		val, err = r.cluster.Get(ctx, key).Result()
	} else {
		val, err = r.client.Get(ctx, key).Result()
	}

	duration := time.Since(start)
	if err != nil && err != redis.Nil {
		r.log.ErrorContext(ctx, "redis_get_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return "", err
	}
	if err == nil {
		r.log.DebugContext(ctx, "redis_get_hit", "key", key, "duration_ms", duration.Milliseconds())
	} else {
		r.log.DebugContext(ctx, "redis_get_miss", "key", key, "duration_ms", duration.Milliseconds())
	}
	return val, err
}

// Set stores a value in Redis with expiration.
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	start := time.Now()
	var err error

	if r.isCluster {
		err = r.cluster.Set(ctx, key, value, expiration).Err()
	} else {
		err = r.client.Set(ctx, key, value, expiration).Err()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_set_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return err
	}
	r.log.DebugContext(ctx, "redis_set", "key", key, "duration_ms", duration.Milliseconds())
	return nil
}

// Del deletes a key from Redis.
func (r *RedisClient) Del(ctx context.Context, keys ...string) error {
	start := time.Now()
	var err error

	if r.isCluster {
		err = r.cluster.Del(ctx, keys...).Err()
	} else {
		err = r.client.Del(ctx, keys...).Err()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_del_error", "keys", keys, "error", err, "duration_ms", duration.Milliseconds())
		return err
	}
	r.log.DebugContext(ctx, "redis_del", "keys", keys, "duration_ms", duration.Milliseconds())
	return nil
}

// Exists checks if a key exists in Redis.
func (r *RedisClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	start := time.Now()
	var count int64
	var err error

	if r.isCluster {
		count, err = r.cluster.Exists(ctx, keys...).Result()
	} else {
		count, err = r.client.Exists(ctx, keys...).Result()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_exists_error", "keys", keys, "error", err, "duration_ms", duration.Milliseconds())
		return 0, err
	}
	r.log.DebugContext(ctx, "redis_exists", "keys", keys, "count", count, "duration_ms", duration.Milliseconds())
	return count, nil
}

// Incr increments a key in Redis.
func (r *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	start := time.Now()
	var val int64
	var err error

	if r.isCluster {
		val, err = r.cluster.Incr(ctx, key).Result()
	} else {
		val, err = r.client.Incr(ctx, key).Result()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_incr_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return 0, err
	}
	r.log.DebugContext(ctx, "redis_incr", "key", key, "value", val, "duration_ms", duration.Milliseconds())
	return val, nil
}

// Expire sets expiration on a key.
func (r *RedisClient) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	start := time.Now()
	var result bool
	var err error

	if r.isCluster {
		result, err = r.cluster.Expire(ctx, key, expiration).Result()
	} else {
		result, err = r.client.Expire(ctx, key, expiration).Result()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_expire_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return false, err
	}
	r.log.DebugContext(ctx, "redis_expire", "key", key, "result", result, "duration_ms", duration.Milliseconds())
	return result, nil
}

// TTL returns the time to live of a key.
func (r *RedisClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	start := time.Now()
	var val time.Duration
	var err error

	if r.isCluster {
		val, err = r.cluster.TTL(ctx, key).Result()
	} else {
		val, err = r.client.TTL(ctx, key).Result()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_ttl_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return 0, err
	}
	r.log.DebugContext(ctx, "redis_ttl", "key", key, "ttl", val, "duration_ms", duration.Milliseconds())
	return val, nil
}

// Ping checks Redis connectivity.
func (r *RedisClient) Ping(ctx context.Context) error {
	start := time.Now()
	var err error

	if r.isCluster {
		err = r.cluster.Ping(ctx).Err()
	} else {
		err = r.client.Ping(ctx).Err()
	}

	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_ping_error", "error", err, "duration_ms", duration.Milliseconds())
		return err
	}
	r.log.DebugContext(ctx, "redis_ping", "duration_ms", duration.Milliseconds())
	return nil
}

// HealthCheck performs a comprehensive health check.
func (r *RedisClient) HealthCheck(ctx context.Context) error {
	if r.isCluster {
		return r.clusterHealthCheck(ctx)
	}
	return r.singleHealthCheck(ctx)
}

func (r *RedisClient) singleHealthCheck(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	info, err := r.client.Info(ctx, "server", "memory", "clients").Result()
	if err != nil {
		return fmt.Errorf("info failed: %w", err)
	}
	r.log.DebugContext(ctx, "redis_health_info", "info", info)
	return nil
}

func (r *RedisClient) clusterHealthCheck(ctx context.Context) error {
	if err := r.cluster.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	slots, err := r.cluster.ClusterSlots(ctx).Result()
	if err != nil {
		return fmt.Errorf("cluster slots failed: %w", err)
	}

	totalSlots := 0
	for _, slot := range slots {
		totalSlots += int(slot.End - slot.Start + 1)
	}

	if totalSlots != 16384 {
		return fmt.Errorf("incomplete slot coverage: %d/16384", totalSlots)
	}

	return nil
}

// Close closes the Redis connection.
func (r *RedisClient) Close() error {
	if r.isCluster {
		return r.cluster.Close()
	}
	return r.client.Close()
}

// NewRedisClientFromConfig creates a Redis client from platform config.
func NewRedisClientFromConfig(cfg config.RedisConfig, log *logger.Logger) (*RedisClient, error) {
	redisCfg := RedisConfig{
		Host:           cfg.Host,
		Port:           cfg.Port,
		Password:       cfg.Password,
		DB:             cfg.DB,
		PoolSize:       cfg.PoolSize,
		ClusterEnabled: cfg.ClusterEnabled,
		ClusterNodes:   cfg.ClusterNodes,
		TLSEnabled:     cfg.TLSEnabled,
		TLSCAFile:      cfg.TLSCAFile,
		TLSCertFile:    cfg.TLSCertFile,
		TLSKeyFile:     cfg.TLSKeyFile,
		TLSSkipVerify:  cfg.TLSSkipVerify,
	}
	return NewRedisClient(redisCfg, log)
}

// Pipeline creates a pipeline for batch operations.
func (r *RedisClient) Pipeline() redis.Pipeliner {
	if r.isCluster {
		return r.cluster.Pipeline()
	}
	return r.client.Pipeline()
}

// TxPipeline creates a transaction pipeline.
func (r *RedisClient) TxPipeline() redis.Pipeliner {
	if r.isCluster {
		return r.cluster.TxPipeline()
	}
	return r.client.TxPipeline()
}

// Eval executes a Lua script.
func (r *RedisClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
	if r.isCluster {
		return r.cluster.Eval(ctx, script, keys, args...).Result()
	}
	return r.client.Eval(ctx, script, keys, args...).Result()
}

// EvalSha executes a Lua script by SHA.
func (r *RedisClient) EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) (interface{}, error) {
	if r.isCluster {
		return r.cluster.EvalSha(ctx, sha1, keys, args...).Result()
	}
	return r.client.EvalSha(ctx, sha1, keys, args...).Result()
}

// ScriptLoad loads a Lua script.
func (r *RedisClient) ScriptLoad(ctx context.Context, script string) (string, error) {
	if r.isCluster {
		return r.cluster.ScriptLoad(ctx, script).Result()
	}
	return r.client.ScriptLoad(ctx, script).Result()
}

// Keys returns keys matching pattern (use with caution in production).
func (r *RedisClient) Keys(ctx context.Context, pattern string) ([]string, error) {
	if r.isCluster {
		return r.cluster.Keys(ctx, pattern).Result()
	}
	return r.client.Keys(ctx, pattern).Result()
}

// Scan iterates over keys.
func (r *RedisClient) Scan(ctx context.Context, cursor uint64, match string, count int64) ([]string, uint64, error) {
	if r.isCluster {
		return r.cluster.Scan(ctx, cursor, match, count).Result()
	}
	return r.client.Scan(ctx, cursor, match, count).Result()
}

// GetClusterInfo returns cluster information (cluster mode only).
func (r *RedisClient) GetClusterInfo(ctx context.Context) (map[string]interface{}, error) {
	if !r.isCluster {
		return nil, fmt.Errorf("not in cluster mode")
	}

	info := make(map[string]interface{})
	nodes, err := r.cluster.ClusterNodes(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster nodes: %w", err)
	}
	info["nodes"] = nodes

	slots, err := r.cluster.ClusterSlots(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster slots: %w", err)
	}
	info["slots"] = slots

	clusterInfo, err := r.cluster.Info(ctx, "cluster").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get cluster info: %w", err)
	}
	info["cluster_info"] = clusterInfo

	return info, nil
}

// Helper to convert platform config to local config
func ConfigFromPlatform(cfg config.RedisConfig) RedisConfig {
	return RedisConfig{
		Host:           cfg.Host,
		Port:           cfg.Port,
		Password:       cfg.Password,
		DB:             cfg.DB,
		PoolSize:       cfg.PoolSize,
		ClusterEnabled: cfg.ClusterEnabled,
		ClusterNodes:   cfg.ClusterNodes,
		TLSEnabled:     cfg.TLSEnabled,
		TLSCAFile:      cfg.TLSCAFile,
		TLSCertFile:    cfg.TLSCertFile,
		TLSKeyFile:     cfg.TLSKeyFile,
		TLSSkipVerify:  cfg.TLSSkipVerify,
	}
}

// ParseClusterNodes parses cluster nodes string into host:port slice.
func ParseClusterNodes(nodes string) []string {
	if nodes == "" {
		return nil
	}
	return strings.Split(nodes, ",")
}

// BuildClusterNodes builds cluster nodes string from slice.
func BuildClusterNodes(nodes []string) string {
	return strings.Join(nodes, ",")
}

// DefaultClusterNodes returns default cluster nodes for development.
func DefaultClusterNodes() string {
	return "redis-1:6380,redis-2:6381,redis-3:6382,redis-4:6383,redis-5:6384,redis-6:6385"
}

var _ = context.Background
var _ = strconv.Atoi
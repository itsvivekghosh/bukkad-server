package redis

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/bhukkad/platform/config"
	"github.com/redis/go-redis/v9"
)

// RedisClientInterface defines the interface for Redis client operations
// This enables mocking for unit tests
type RedisClientInterface interface {
	Universal() redis.UniversalClient
	IsCluster() bool
	GetClusterClient() *redis.ClusterClient
	Close() error
	Ping(ctx context.Context) error
	HealthCheck(ctx context.Context) error
}

// Client wraps the Redis client with gateway-specific functionality
type Client struct {
	*redis.Client
	cluster *redis.ClusterClient
}

// Ensure Client implements RedisClientInterface
var _ RedisClientInterface = (*Client)(nil)

// Config holds Redis configuration for the gateway
type Config struct {
	Host            string
	Port            int
	Password        string
	DB              int
	PoolSize        int
	MinIdleConns    int
	UseCluster      bool
	ClusterNodes    string
	SentinelAddrs   []string
	SentinelMaster  string
	TLSEnabled      bool
	TLSCertFile     string
	TLSKeyFile      string
	TLSCAFile       string
	TLSSkipVerify   bool
	DialTimeout     time.Duration
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	MaxRetries      int
	MinRetryBackoff time.Duration
	MaxRetryBackoff time.Duration
}

// DefaultConfig returns default Redis configuration
func DefaultConfig() Config {
	return Config{
		Host:            getEnv("REDIS_HOST", "localhost"),
		Port:            getEnvAsInt("REDIS_PORT", 6379),
		Password:        getEnv("REDIS_PASSWORD", ""),
		DB:              getEnvAsInt("REDIS_DB", 0),
		PoolSize:        getEnvAsInt("REDIS_POOL_SIZE", 200),
		MinIdleConns:    getEnvAsInt("REDIS_MIN_IDLE_CONNS", 25),
		UseCluster:      getEnv("REDIS_USE_CLUSTER", "false") == "true",
		ClusterNodes:    getEnv("REDIS_CLUSTER_NODES", ""),
		SentinelAddrs:   splitCommaEnv("REDIS_SENTINEL_ADDRS"),
		SentinelMaster:  getEnv("REDIS_SENTINEL_MASTER", "mymaster"),
		TLSEnabled:      getEnv("REDIS_TLS_ENABLED", "false") == "true",
		TLSCertFile:     getEnv("REDIS_TLS_CERT_FILE", ""),
		TLSKeyFile:      getEnv("REDIS_TLS_KEY_FILE", ""),
		TLSCAFile:       getEnv("REDIS_TLS_CA_FILE", ""),
		TLSSkipVerify:   getEnv("REDIS_TLS_SKIP_VERIFY", "false") == "true",
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		MaxRetries:      3,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
	}
}

// NewClient creates a new Redis client for the gateway
func NewClient(cfg Config) (*Client, error) {
	if len(cfg.SentinelAddrs) > 0 {
		return newSentinelClient(cfg)
	}
	if cfg.UseCluster && cfg.ClusterNodes != "" {
		return newClusterClient(cfg)
	}
	return newStandaloneClient(cfg)
}

// newSentinelClient creates a Redis Sentinel failover client. The underlying
// *redis.Client performs automatic master discovery/failover via sentinels.
func newSentinelClient(cfg Config) (*Client, error) {
	master := cfg.SentinelMaster
	if master == "" {
		master = "mymaster"
	}
	client := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:      master,
		SentinelAddrs:   cfg.SentinelAddrs,
		Password:        cfg.Password,
		DB:              cfg.DB,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis via sentinels: %w", err)
	}
	return &Client{Client: client}, nil
}

func splitCommaEnv(key string) []string {
	v := getEnv(key, "")
	if v == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	out := parts[:0]
	for _, part := range parts {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// newStandaloneClient creates a standalone Redis client
func newStandaloneClient(cfg Config) (*Client, error) {
	var tlsConfig *tls.Config
	if cfg.TLSEnabled {
		tlsConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
		if cfg.TLSCAFile != "" {
			caCert, err := os.ReadFile(cfg.TLSCAFile)
			if err == nil {
				caPool := x509.NewCertPool()
				caPool.AppendCertsFromPEM(caCert)
				tlsConfig.RootCAs = caPool
			}
		}
		if cfg.TLSCertFile != "" && cfg.TLSKeyFile != "" {
			cert, err := tls.LoadX509KeyPair(cfg.TLSCertFile, cfg.TLSKeyFile)
			if err == nil {
				tlsConfig.Certificates = []tls.Certificate{cert}
			}
		}
	}

	client := redis.NewClient(&redis.Options{
		Addr:            fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:        cfg.Password,
		DB:              cfg.DB,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,
		TLSConfig:       tlsConfig,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Client{Client: client}, nil
}

// newClusterClient creates a Redis Cluster client
func newClusterClient(cfg Config) (*Client, error) {
	opts := &redis.ClusterOptions{
		Addrs:           parseClusterNodes(cfg.ClusterNodes),
		Password:        cfg.Password,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.MinIdleConns,
		DialTimeout:     cfg.DialTimeout,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: cfg.MinRetryBackoff,
		MaxRetryBackoff: cfg.MaxRetryBackoff,
		RouteByLatency:  true,
		RouteRandomly:   false,
	}

	if cfg.TLSEnabled {
		opts.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS12,
		}
	}

	client := redis.NewClusterClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis Cluster: %w", err)
	}

	return &Client{cluster: client}, nil
}

// parseClusterNodes parses comma-separated cluster nodes
func parseClusterNodes(nodes string) []string {
	var result []string
	for _, node := range splitAndTrim(nodes, ",") {
		if node != "" {
			result = append(result, node)
		}
	}
	return result
}

// splitAndTrim splits a string by separator and trims whitespace
func splitAndTrim(s, sep string) []string {
	var result []string
	for _, part := range split(s, sep) {
		trimmed := trimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// split splits a string by separator (simple implementation)
func split(s, sep string) []string {
	if sep == "" {
		return []string{s}
	}
	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); i++ {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

// trimSpace trims whitespace (simple implementation)
func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

// IsCluster returns true if using Redis Cluster
// Universal returns the underlying client as a redis.UniversalClient
// (ClusterClient when cluster mode is enabled, else the standalone client).
func (c *Client) Universal() redis.UniversalClient {
	if c.cluster != nil {
		return c.cluster
	}
	return c.Client
}

func (c *Client) IsCluster() bool {
	return c.cluster != nil
}

// GetClusterClient returns the cluster client if using cluster mode
func (c *Client) GetClusterClient() *redis.ClusterClient {
	return c.cluster
}

// Close closes the Redis connection
func (c *Client) Close() error {
	if c.cluster != nil {
		return c.cluster.Close()
	}
	return c.Client.Close()
}

// Ping checks Redis connectivity
func (c *Client) Ping(ctx context.Context) error {
	if c.cluster != nil {
		return c.cluster.Ping(ctx).Err()
	}
	return c.Client.Ping(ctx).Err()
}

// HealthCheck performs a comprehensive health check
func (c *Client) HealthCheck(ctx context.Context) error {
	if err := c.Ping(ctx); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}

	if c.cluster != nil {
		slots, err := c.cluster.ClusterSlots(ctx).Result()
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
	}

	return nil
}

// NewClientFromPlatformConfig creates a Redis client from platform config
func NewClientFromPlatformConfig(cfg config.RedisConfig) (*Client, error) {
	clientCfg := Config{
		Host:            cfg.Host,
		Port:            cfg.Port,
		Password:        cfg.Password,
		DB:              cfg.DB,
		PoolSize:        cfg.PoolSize,
		MinIdleConns:    cfg.PoolSize / 4,
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		MaxRetries:      3,
		MinRetryBackoff: 8 * time.Millisecond,
		MaxRetryBackoff: 512 * time.Millisecond,
		SentinelAddrs:   cfg.SentinelAddrs,
		SentinelMaster:  cfg.SentinelMaster,
	}
	if clientCfg.MinIdleConns < 1 {
		clientCfg.MinIdleConns = 1
	}
	return NewClient(clientCfg)
}

// getEnv gets an environment variable with a default
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt gets an environment variable as int with a default
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		fmt.Sscanf(value, "%d", &result)
		if result > 0 {
			return result
		}
	}
	return defaultValue
}

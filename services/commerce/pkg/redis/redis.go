package redis

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// IdempotencyLuaScript atomically checks for existing key and sets new value if not exists.
// Returns: (cached_value, hit, error)
// - hit=true, cached_value != nil: cache hit, return cached value
// - hit=false, cached_value = nil: cache miss, caller should proceed
// - error: Redis error
const IdempotencyLuaScript = `
local existing = redis.call('GET', KEYS[1])
if existing then
    return {1, existing}
end
redis.call('SET', KEYS[1], ARGV[1], 'EX', ARGV[2])
return {0, nil}
`

// ClientInterface defines the interface for Redis client
type ClientInterface interface {
	Get(ctx context.Context, key string) *redis.StringCmd
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd
	GetWithCircuitBreaker(ctx context.Context, key string) (*redis.StringCmd, error)
	SetWithCircuitBreaker(ctx context.Context, key string, value interface{}, expiration time.Duration) (*redis.StatusCmd, error)
	CheckAndSetIdempotency(ctx context.Context, key string, value []byte, ttl time.Duration) ([]byte, bool, error)
	Del(ctx context.Context, keys ...string) *redis.IntCmd
	Exists(ctx context.Context, keys ...string) *redis.IntCmd
	Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd
	GetUnderlyingClient() interface{}
	PingError(ctx context.Context) error
	Close() error
	CircuitBreakerState() CircuitBreakerState
}

// CircuitBreakerState represents the state of the circuit breaker
type CircuitBreakerState int

const (
	CircuitBreakerClosed CircuitBreakerState = iota
	CircuitBreakerOpen
	CircuitBreakerHalfOpen
)

// CircuitBreaker implements a simple circuit breaker pattern
type CircuitBreaker struct {
	mu            sync.RWMutex
	state         CircuitBreakerState
	failures      int
	maxFailures   int
	timeout       time.Duration
	lastFailure   time.Time
	halfOpenCalls int
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:       CircuitBreakerClosed,
		maxFailures: maxFailures,
		timeout:     timeout,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitBreakerClosed:
		return true
	case CircuitBreakerOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitBreakerHalfOpen
			cb.halfOpenCalls = 0
			return true
		}
		return false
	case CircuitBreakerHalfOpen:
		cb.halfOpenCalls++
		return cb.halfOpenCalls <= 1
	}
	return false
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitBreakerHalfOpen {
		cb.state = CircuitBreakerClosed
		cb.failures = 0
	}
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailure = time.Now()

	if cb.state == CircuitBreakerHalfOpen {
		cb.state = CircuitBreakerOpen
		return
	}

	if cb.failures >= cb.maxFailures {
		cb.state = CircuitBreakerOpen
	}
}

// Client wraps redis.Client with circuit breaker protection
type Client struct {
	*redis.Client
	circuitBreaker *CircuitBreaker
}

var _ ClientInterface = (*Client)(nil)

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

func New(cfg RedisConfig) (*Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     envIntOr("REDIS_POOL_SIZE", 200),
		MinIdleConns: envIntOr("REDIS_MIN_IDLE_CONNS", 50),
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{
		Client:         client,
		circuitBreaker: NewCircuitBreaker(5, 30*time.Second),
	}, nil
}

func (c *Client) Close() error {
	return c.Client.Close()
}

// GetWithCircuitBreaker wraps Redis GET with circuit breaker protection.
// Returns an error if the circuit breaker is open.
func (c *Client) GetWithCircuitBreaker(ctx context.Context, key string) (*redis.StringCmd, error) {
	if !c.circuitBreaker.Allow() {
		return nil, fmt.Errorf("circuit breaker open: redis reads rejected")
	}
	cmd := c.Client.Get(ctx, key)
	if cmd.Err() != nil {
		c.circuitBreaker.RecordFailure()
		return cmd, cmd.Err()
	}
	c.circuitBreaker.RecordSuccess()
	return cmd, nil
}

// SetWithCircuitBreaker wraps Redis SET with circuit breaker protection.
// Returns an error if the circuit breaker is open.
func (c *Client) SetWithCircuitBreaker(ctx context.Context, key string, value interface{}, expiration time.Duration) (*redis.StatusCmd, error) {
	if !c.circuitBreaker.Allow() {
		return nil, fmt.Errorf("circuit breaker open: redis writes rejected")
	}
	cmd := c.Client.Set(ctx, key, value, expiration)
	if cmd.Err() != nil {
		c.circuitBreaker.RecordFailure()
		return cmd, cmd.Err()
	}
	c.circuitBreaker.RecordSuccess()
	return cmd, nil
}

// CircuitBreakerState returns the current state of the Redis circuit breaker.
func (c *Client) CircuitBreakerState() CircuitBreakerState {
	c.circuitBreaker.mu.RLock()
	defer c.circuitBreaker.mu.RUnlock()
	return c.circuitBreaker.state
}

func (c *Client) PingError(ctx context.Context) error {
	return c.Client.Ping(ctx).Err()
}

func (c *Client) GetUnderlyingClient() interface{} {
	return c.Client
}

// CheckAndSetIdempotency atomically checks for existing key and sets new value if not exists.
// Returns: (cached_value, hit, error)
// - hit=true, cached_value != nil: cache hit, return cached value
// - hit=false, cached_value = nil: cache miss, caller should proceed
// - error: Redis error
func (c *Client) CheckAndSetIdempotency(ctx context.Context, key string, value []byte, ttl time.Duration) ([]byte, bool, error) {
	if !c.circuitBreaker.Allow() {
		return nil, false, fmt.Errorf("circuit breaker open: redis writes rejected")
	}

	script := redis.NewScript(IdempotencyLuaScript)
	ttlSeconds := int(ttl.Seconds())
	if ttlSeconds <= 0 {
		ttlSeconds = 86400 // 24 hours default
	}

	// Execute Lua script
	result, err := script.Run(ctx, c.Client, []string{key}, value, ttlSeconds).Slice()
	if err != nil {
		if err == redis.Nil {
			return nil, false, nil // Cache miss
		}
		c.circuitBreaker.RecordFailure()
		return nil, false, err
	}
	c.circuitBreaker.RecordSuccess()

	// Result is [hit, value] where hit is int64 (0 or 1)
	if len(result) >= 2 {
		hitVal, ok := result[0].(int64)
		if ok && hitVal == 1 {
			// Cache hit - return existing value
			if cachedVal, ok := result[1].(string); ok {
				return []byte(cachedVal), true, nil
			}
		}
	}

	// Cache miss - caller should proceed with creation
	return nil, false, nil
}

func envIntOr(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return def
}

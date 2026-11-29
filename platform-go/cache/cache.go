package cache

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
	Close() error
}

type MultiLevelCache struct {
	l1 *LocalCache
	l2 *RedisCache
}

type LocalCache struct {
	data     map[string]*cacheEntry
	mu       sync.RWMutex
	maxSize  int
}

type cacheEntry struct {
	value      []byte
	expiration time.Time
}

type RedisCache struct {
	client *redis.Client
}

func NewLocalCache(maxSize int) *LocalCache {
	lc := &LocalCache{
		data:     make(map[string]*cacheEntry),
		maxSize: maxSize,
	}
	go lc.cleanup()
	return lc
}

func (l *LocalCache) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		l.mu.Lock()
		now := time.Now()
		for k, v := range l.data {
			if now.After(v.expiration) {
				delete(l.data, k)
			}
		}
		l.mu.Unlock()
	}
}

func (l *LocalCache) Get(ctx context.Context, key string) ([]byte, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	entry, ok := l.data[key]
	if !ok || time.Now().After(entry.expiration) {
		return nil, fmt.Errorf("key not found")
	}
	return entry.value, nil
}

func (l *LocalCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.data) >= l.maxSize && l.maxSize > 0 {
		for k := range l.data {
			delete(l.data, k)
			break
		}
	}
	l.data[key] = &cacheEntry{
		value:      value,
		expiration: time.Now().Add(ttl),
	}
	return nil
}

func (l *LocalCache) Delete(ctx context.Context, key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.data, key)
	return nil
}

func (l *LocalCache) Exists(ctx context.Context, key string) (bool, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	_, ok := l.data[key]
	return ok, nil
}

func (l *LocalCache) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.data = nil
	return nil
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	return r.client.Get(ctx, key).Bytes()
}

func (r *RedisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	count, err := r.client.Exists(ctx, key).Result()
	return count > 0, err
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}

func NewMultiLevelCache(l1 *LocalCache, l2 *RedisCache) *MultiLevelCache {
	return &MultiLevelCache{l1: l1, l2: l2}
}

func (m *MultiLevelCache) Get(ctx context.Context, key string) ([]byte, error) {
	val, err := m.l1.Get(ctx, key)
	if err == nil {
		return val, nil
	}
	val, err = m.l2.Get(ctx, key)
	if err == nil {
		m.l1.Set(ctx, key, val, 5*time.Minute)
		return val, nil
	}
	return nil, fmt.Errorf("key not found in any level")
}

func (m *MultiLevelCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	err := m.l1.Set(ctx, key, value, ttl)
	if err != nil {
		return err
	}
	return m.l2.Set(ctx, key, value, ttl)
}

func (m *MultiLevelCache) Delete(ctx context.Context, key string) error {
	m.l1.Delete(ctx, key)
	return m.l2.Delete(ctx, key)
}

func (m *MultiLevelCache) Exists(ctx context.Context, key string) (bool, error) {
	_, err := m.l1.Get(ctx, key)
	if err == nil {
		return true, nil
	}
	return m.l2.Exists(ctx, key)
}

func (m *MultiLevelCache) Close() error {
	m.l1.Close()
	return m.l2.Close()
}

type CacheConfig struct {
	L1MaxSize   int
	L1TTL       time.Duration
	L2TTL       time.Duration
	RedisClient *redis.Client
}

func NewCache(config CacheConfig) (Cache, error) {
	if config.RedisClient == nil {
		return nil, fmt.Errorf("redis client is required")
	}
	l1 := NewLocalCache(config.L1MaxSize)
	l2 := NewRedisCache(config.RedisClient)
	return NewMultiLevelCache(l1, l2), nil
}
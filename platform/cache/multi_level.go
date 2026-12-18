package cache

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"time"
)

// MultiLevelCache provides L1 (local) → L2 (Redis) → L3 (cache-aside) caching
type MultiLevelCache struct {
	l1    *LocalCache   // In-process, ~1min TTL
	l2    *RedisCache   // Redis, 5min TTL
	stats *CacheStats
}

type CacheStats struct {
	l1Hits int64
	l2Hits int64
	l3Hits int64
	misses int64
	errors int64
}

func NewMultiLevelCache(l1 *LocalCache, l2 *RedisCache) *MultiLevelCache {
	return &MultiLevelCache{
		l1:    l1,
		l2:    l2,
		stats: &CacheStats{},
	}
}

func (m *MultiLevelCache) Get(ctx context.Context, key string, dest interface{}, loader func() (interface{}, error)) error {
	// L1: Local cache (fastest)
	if val, ok := m.l1.Get(key); ok {
		atomic.AddInt64(&m.stats.l1Hits, 1)
		return copyToDest(val, dest)
	}
	
	// L2: Redis (short timeout: a sick Redis must never stall a request;
	// fall through to L3 compute instead of waiting out dial/read retries)
	l2Ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	valStr, err := m.l2.Get(l2Ctx, key)
	cancel()
	if err == nil {
		atomic.AddInt64(&m.stats.l2Hits, 1)
		// Populate L1
		var val interface{}
		if err := json.Unmarshal([]byte(valStr), &val); err == nil {
			m.l1.Set(key, val, time.Minute)
			return copyToDest(val, dest)
		}
	}
	
	// L3: Cache-aside (compute on miss)
	loadedVal, err := loader()
	if err != nil {
		if err == ErrCacheMiss {
			atomic.AddInt64(&m.stats.misses, 1)
			return ErrCacheMiss
		}
		atomic.AddInt64(&m.stats.errors, 1)
		return err
	}
	
	atomic.AddInt64(&m.stats.l3Hits, 1)
	
	// Populate L1 and L2 (L2 best-effort with short timeout)
	m.l1.Set(key, loadedVal, time.Minute)
	setCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	_ = m.l2.Set(setCtx, key, loadedVal, 5*time.Minute)
	cancel()
	
	// Copy to destination
	return copyToDest(loadedVal, dest)
}

func (m *MultiLevelCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	// Write to all levels
	m.l1.Set(key, value, time.Minute)
	return m.l2.Set(ctx, key, value, ttl)
}

func (m *MultiLevelCache) Delete(ctx context.Context, key string) {
	m.l1.Delete(key)
	m.l2.Delete(ctx, key)
}

func (m *MultiLevelCache) DeletePattern(ctx context.Context, pattern string) {
	// Note: LocalCache doesn't support pattern deletion efficiently
	// For production, you'd need to track keys or accept eventual consistency
	m.l2.DeletePattern(ctx, pattern)
}

func (m *MultiLevelCache) Stats() CacheStats {
	return CacheStats{
		l1Hits: atomic.LoadInt64(&m.stats.l1Hits),
		l2Hits: atomic.LoadInt64(&m.stats.l2Hits),
		l3Hits: atomic.LoadInt64(&m.stats.l3Hits),
		misses: atomic.LoadInt64(&m.stats.misses),
		errors: atomic.LoadInt64(&m.stats.errors),
	}
}

func (m *MultiLevelCache) HitRatio() float64 {
	hits := atomic.LoadInt64(&m.stats.l1Hits) + atomic.LoadInt64(&m.stats.l2Hits) + atomic.LoadInt64(&m.stats.l3Hits)
	total := hits + atomic.LoadInt64(&m.stats.misses)
	if total == 0 {
		return 0
	}
	return float64(hits) / float64(total)
}

func copyToDest(src, dest interface{}) error {
	data, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}

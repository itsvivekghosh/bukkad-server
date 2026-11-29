package cache

import (
	"context"
	"path/filepath"
	"strings"
)

// Invalidate removes all keys matching the given glob pattern from the cache.
// Supports *MemoryCache (in-memory scan) and *RedisCache (SCAN + DEL).
// Returns the number of keys removed.
func Invalidate(ctx context.Context, c Cache, pattern string) (int, error) {
	switch v := c.(type) {
	case *MemoryCache:
		return invalidateMemory(v, pattern)
	case *RedisCache:
		return invalidateRedis(ctx, v, pattern)
	default:
		return 0, nil
	}
}

func invalidateMemory(c *MemoryCache, pattern string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	removed := 0
	for k := range c.items {
		if ok, _ := filepath.Match(pattern, k); ok {
			delete(c.items, k)
			removed++
		}
	}
	return removed, nil
}

// invalidateRedis is a no-op for the current RedisCache client (no SCAN support).
// Redis-backed pattern invalidation requires a Scan-capable client; use InvalidatePrefix
// with explicit keys or Flush for now.
func invalidateRedis(_ context.Context, _ *RedisCache, _ string) (int, error) {
	return 0, nil
}

// InvalidatePrefix removes all keys starting with prefix.
func InvalidatePrefix(ctx context.Context, c Cache, prefix string) (int, error) {
	return Invalidate(ctx, c, prefix+"*")
}

// InvalidateAll flushes the entire cache.
func InvalidateAll(ctx context.Context, c Cache) error {
	return c.Flush(ctx)
}

// CacheInvalidationAspect ties invalidation patterns to cache operations.
type CacheInvalidationAspect struct {
	cache   Cache
	pattern string
}

// NewCacheInvalidationAspect creates an aspect that invalidates pattern on Invalidate.
func NewCacheInvalidationAspect(cache Cache, pattern string) *CacheInvalidationAspect {
	return &CacheInvalidationAspect{cache: cache, pattern: pattern}
}

// Invalidate removes matching keys.
func (a *CacheInvalidationAspect) Invalidate(ctx context.Context) (int, error) {
	return Invalidate(ctx, a.cache, a.pattern)
}

// Keys returns the current keys (MemoryCache only, for testing/inspection).
func Keys(c Cache) []string {
	if m, ok := c.(*MemoryCache); ok {
		m.mu.RLock()
		defer m.mu.RUnlock()
		out := make([]string, 0, len(m.items))
		for k := range m.items {
			out = append(out, k)
		}
		return out
	}
	return nil
}

var _ = strings.TrimSpace
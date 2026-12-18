package service

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	redis_pkg "github.com/bhukkad/commerce/pkg/redis"
	"github.com/bhukkad/platform/cache"
	"github.com/redis/go-redis/v9"
)

// CachedCatalogClient provides local L1 cache for catalog prices with Redis invalidation.
type CachedCatalogClient struct {
	repo         order_repo.RepositoryInterface
	localCache   *cache.LocalCache
	redisClient  *redis_pkg.Client
	invalidateCh chan string
	wg           sync.WaitGroup
	mu           sync.RWMutex
	stats        CacheStats
}

// CacheStats tracks cache performance.
type CacheStats struct {
	mu       sync.RWMutex
	Hits     int64
	Misses   int64
	Evictions int64
}

func (cs *CacheStats) RecordHit() {
	cs.mu.Lock()
	cs.Hits++
	cs.mu.Unlock()
}

func (cs *CacheStats) RecordMiss() {
	cs.mu.Lock()
	cs.Misses++
	cs.mu.Unlock()
}

func (cs *CacheStats) RecordEviction() {
	cs.mu.Lock()
	cs.Evictions++
cs.mu.Unlock()
}

func (cs *CacheStats) HitRate() float64 {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	total := cs.Hits + cs.Misses
	if total == 0 {
		return 0
	}
	return float64(cs.Hits) / float64(total)
}

// NewCachedCatalogClient creates a new cached catalog client.
func NewCachedCatalogClient(repo order_repo.RepositoryInterface, redisClient *redis_pkg.Client) *CachedCatalogClient {
	c := &CachedCatalogClient{
		repo:         repo,
		localCache:   cache.NewLocalCache(10000, 5*time.Minute, nil),
		redisClient:  redisClient,
		invalidateCh: make(chan string, 1000),
	}

	// Start invalidation listener
	c.wg.Add(1)
	go c.listenForInvalidation()

	return c
}

// GetMenuItemPricesByUUIDs retrieves menu item prices with L1 cache.
func (c *CachedCatalogClient) GetMenuItemPricesByUUIDs(ctx context.Context, uuids []string) (map[string]order_repo.MenuItemPrice, error) {
	result := make(map[string]order_repo.MenuItemPrice, len(uuids))
	missing := make([]string, 0)

	// Check local cache first
	for _, uuid := range uuids {
		cacheKey := "menu_price:" + uuid
		if val, ok := c.localCache.Get(cacheKey); ok {
			result[uuid] = val.(order_repo.MenuItemPrice)
			c.stats.RecordHit()
		} else {
			missing = append(missing, uuid)
			c.stats.RecordMiss()
		}
	}

	// Fetch missing from database
	if len(missing) > 0 {
		prices, err := c.repo.GetMenuItemPricesByUUIDs(ctx, missing)
		if err != nil {
			return nil, err
		}
		for k, v := range prices {
			result[k] = v
			c.localCache.Set("menu_price:"+k, v, 5*time.Minute)
		}
	}

	return result, nil
}

// listenForInvalidation listens for cache invalidation messages from Redis.
func (c *CachedCatalogClient) listenForInvalidation() {
	defer c.wg.Done()

	// Get underlying redis client
	underlying := c.redisClient.GetUnderlyingClient()
	redisClient, ok := underlying.(*redis.Client)
	if !ok {
		return
	}

	pubsub := redisClient.Subscribe(context.Background(), "cache:invalidation")
	defer pubsub.Close()

	ch := pubsub.Channel()
	for msg := range ch {
		// Parse invalidation message
		var invMsg cache.InvalidationMessage
		if err := json.Unmarshal([]byte(msg.Payload), &invMsg); err != nil {
			continue
		}

		// Evict matching keys from local cache
		c.evictPattern(invMsg.Pattern)
	}
}

// evictPattern evicts local cache entries matching the pattern.
func (c *CachedCatalogClient) evictPattern(pattern string) {
	// Simple prefix match for now
	// In production, use proper pattern matching (e.g., glob)
	c.mu.Lock()
	defer c.mu.Unlock()

	// For now, just evict all - production would use pattern matching
	c.localCache.Delete(pattern)
	c.stats.RecordEviction()
}

// GetStats returns cache statistics.
func (c *CachedCatalogClient) GetStats() (hits, misses, evictions int64, hitRate float64) {
	c.stats.mu.RLock()
	defer c.stats.mu.RUnlock()
	hits = c.stats.Hits
	misses = c.stats.Misses
	evictions = c.stats.Evictions
	total := hits + misses
	if total == 0 {
		hitRate = 0
	} else {
		hitRate = float64(hits) / float64(total)
	}
	return
}

// Close stops the invalidation listener.
func (c *CachedCatalogClient) Close() {
	underlying := c.redisClient.GetUnderlyingClient()
	redisClient, ok := underlying.(*redis.Client)
	if ok {
		redisClient.Close()
	}
	c.wg.Wait()
}
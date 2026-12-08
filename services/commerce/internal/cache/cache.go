package cache

import (
	"container/list"
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/commerce/pkg/redis"
)

const (
	defaultL1TTL  = 30 * time.Second
	defaultL2TTL  = 5 * time.Minute
	defaultL1Cap  = 1000
	defaultKeyVer = "v1"
)

// Loader abstracts database access used on cache misses.
type Loader interface {
	LoadRestaurant(ctx context.Context, id int64) (interface{}, error)
	LoadMenuItems(ctx context.Context, restaurantID int64) (interface{}, error)
}

// Option configures the Cache.
type Option func(*Options)

type Options struct {
	L1TTL      time.Duration
	L2TTL      time.Duration
	KeyVersion string
	L1Cap      int
}

// WithL1TTL sets the in-memory L1 cache TTL (default 30s).
func WithL1TTL(d time.Duration) Option { return func(o *Options) { o.L1TTL = d } }

// WithL2TTL sets the Redis L2 cache TTL (default 5m).
func WithL2TTL(d time.Duration) Option { return func(o *Options) { o.L2TTL = d } }

// WithKeyVersion sets the cache key version used for all keys. Bump this on
// schema changes to invalidate all cached entries without a flush.
func WithKeyVersion(v string) Option { return func(o *Options) { o.KeyVersion = v } }

// WithL1Cap sets the maximum number of entries in the L1 cache (default 1000).
func WithL1Cap(n int) Option { return func(o *Options) { o.L1Cap = n } }

type lruEntry struct {
	value  interface{}
	expiry time.Time
	elem   *list.Element
}

// lruCache is a small thread-safe LRU cache with per-entry TTL expiry.
type lruCache struct {
	mu    sync.RWMutex
	items map[string]*lruEntry
	order *list.List
	cap   int
	ttl   time.Duration
}

func newLRU(cap int, ttl time.Duration) *lruCache {
	return &lruCache{
		items: make(map[string]*lruEntry, cap),
		order: list.New(),
		cap:   cap,
		ttl:   ttl,
	}
}

func (c *lruCache) get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiry) {
		c.removeLocked(key)
		return nil, false
	}
	c.order.MoveToFront(e.elem)
	return e.value, true
}

func (c *lruCache) set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	if e, ok := c.items[key]; ok {
		e.value = value
		e.expiry = now.Add(c.ttl)
		c.order.MoveToFront(e.elem)
		return
	}
	elem := c.order.PushFront(key)
	c.items[key] = &lruEntry{value: value, expiry: now.Add(c.ttl), elem: elem}

	if c.order.Len() > c.cap {
		back := c.order.Back()
		if back != nil {
			c.order.Remove(back)
			delete(c.items, back.Value.(string))
		}
	}
}

func (c *lruCache) removeLocked(key string) {
	e, ok := c.items[key]
	if !ok {
		return
	}
	if e.elem != nil {
		c.order.Remove(e.elem)
	}
	delete(c.items, key)
}

func (c *lruCache) delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.removeLocked(key)
}

// Cache implements a multi-layer (L1 in-memory LRU + L2 Redis) read-through cache
// with write-through invalidation and cache key versioning.
type Cache struct {
	l1    *lruCache
	l2    redis.ClientInterface
	loader Loader
	ver   string
	l1TTL time.Duration
	l2TTL time.Duration
}

// New creates a Cache. The loader is invoked on cache misses to fetch data from the DB.
func New(l2 redis.ClientInterface, loader Loader, opts ...Option) *Cache {
	options := Options{
		L1TTL:      defaultL1TTL,
		L2TTL:      defaultL2TTL,
		KeyVersion: defaultKeyVer,
		L1Cap:      defaultL1Cap,
	}
	for _, o := range opts {
		o(&options)
	}
	if options.KeyVersion == "" {
		options.KeyVersion = defaultKeyVer
	}
	return &Cache{
		l1:    newLRU(options.L1Cap, options.L1TTL),
		l2:    l2,
		loader: loader,
		ver:   options.KeyVersion,
		l1TTL: options.L1TTL,
		l2TTL: options.L2TTL,
	}
}

func (c *Cache) restaurantKey(id int64) string {
	return fmt.Sprintf("%s:restaurant:%d", c.ver, id)
}

func (c *Cache) menuKey(restaurantID int64) string {
	return fmt.Sprintf("%s:menu:restaurant:%d", c.ver, restaurantID)
}

// GetRestaurant returns a restaurant, checking L1 then L2 then the DB (read-through).
// On a DB hit the result is written through to L1 and L2.
func (c *Cache) GetRestaurant(ctx context.Context, id int64) (interface{}, error) {
	return c.getOrLoad(ctx, c.restaurantKey(id), func() (interface{}, error) {
		return c.loader.LoadRestaurant(ctx, id)
	})
}

// GetMenuItems returns cached menu items for a restaurant, checking L1 then L2 then the DB.
func (c *Cache) GetMenuItems(ctx context.Context, restaurantID int64) (interface{}, error) {
	return c.getOrLoad(ctx, c.menuKey(restaurantID), func() (interface{}, error) {
		return c.loader.LoadMenuItems(ctx, restaurantID)
	})
}

// InvalidateRestaurant removes a restaurant and its menu items from L1 and L2
// (write-through invalidation).
func (c *Cache) InvalidateRestaurant(ctx context.Context, id int64) error {
	c.l1.delete(c.restaurantKey(id))
	c.l1.delete(c.menuKey(id))

	if _, err := c.l2.Del(ctx, c.restaurantKey(id), c.menuKey(id)).Result(); err != nil {
		return err
	}
	return nil
}

// getOrLoad implements read-through: L1 -> L2 -> loader -> write-through to L1 and L2.
func (c *Cache) getOrLoad(ctx context.Context, key string, load func() (interface{}, error)) (interface{}, error) {
	if v, ok := c.l1.get(key); ok {
		return v, nil
	}

	if cmd := c.l2.Get(ctx, key); cmd != nil {
		if val, err := cmd.Result(); err == nil && val != "" {
			var v interface{}
			if jerr := json.Unmarshal([]byte(val), &v); jerr == nil {
				c.l1.set(key, v)
				return v, nil
			}
		}
	}

	v, err := load()
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, nil
	}

	data, merr := json.Marshal(v)
	if merr != nil {
		return nil, merr
	}
	c.l2.Set(ctx, key, data, c.l2TTL)
	c.l1.set(key, v)
	return v, nil
}

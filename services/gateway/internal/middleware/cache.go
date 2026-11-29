package middleware

import (
	"encoding/binary"
	"crypto/rand"
	"math"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// EdgeCacheFilter caches GET responses for public endpoints.
type EdgeCacheFilter struct {
	enabled   bool
	ttlSecs   int64
	cache     map[string]*cacheEntry
	mu        sync.Mutex
}

// cacheEntry holds a cached response.
type cacheEntry struct {
	body      []byte
	status    int
	expiresAt time.Time
}

// Public GET prefixes that are cacheable.
var publicGetPrefixes = []string{
	"/api/v1/restaurants/public",
	"/api/v1/cuisines",
	"/api/v1/menu/items",
	"/api/v1/reviews",
	"/api/v1/feed",
	"/api/v1/search",
	"/api/v1/home/feed",
	"/api/v1/home/banners",
	"/api/v1/home/trending",
}

// NewEdgeCacheFilter creates a new EdgeCacheFilter.
func NewEdgeCacheFilter(enabled bool, ttlSecs int64) *EdgeCacheFilter {
	return &EdgeCacheFilter{
		enabled: enabled,
		ttlSecs: ttlSecs,
		cache:   make(map[string]*cacheEntry),
	}
}

// Middleware returns the Fiber handler for edge caching.
func (f *EdgeCacheFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !f.enabled {
			return c.Next()
		}

		if c.Method() != fiber.MethodGet {
			return c.Next()
		}

		path := c.Path()
		if !isCacheablePath(path) {
			return c.Next()
		}

		cacheKey := buildCacheKey(c)

		// Check cache
		if entry, ok := f.cache[cacheKey]; ok && time.Now().Before(entry.expiresAt) {
			c.Set("X-Edge-Cache", "HIT")
			c.Status(entry.status)
			c.Set(fiber.HeaderContentType, "application/json")
			return c.SendString(string(entry.body))
		}

		// Cache miss - proceed to handler, then store the response.
		if err := c.Next(); err != nil {
			return err
		}
		if c.Response().StatusCode() == fiber.StatusOK {
			body := c.Response().Body()
			cp := make([]byte, len(body))
			copy(cp, body)
			f.mu.Lock()
			f.cache[cacheKey] = &cacheEntry{
				body:      cp,
				status:    fiber.StatusOK,
				expiresAt: time.Now().Add(time.Duration(jitteredTTL(f.ttlSecs)) * time.Second),
			}
			f.mu.Unlock()
			c.Set("X-Edge-Cache", "MISS")
		}
		return nil
	}
}

func isCacheablePath(path string) bool {
	for _, prefix := range publicGetPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func buildCacheKey(c *fiber.Ctx) string {
	var sb strings.Builder
	sb.WriteString("edge:cache:")
	sb.WriteString(c.Method())
	sb.WriteString(":")
	sb.WriteString(c.Path())

	if query := c.Request().URI().QueryString(); len(query) > 0 {
		params, _ := url.ParseQuery(string(query))
		keys := make([]string, 0, len(params))
		for k := range params {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			sb.WriteString("?")
			sb.WriteString(url.QueryEscape(k))
			for _, v := range params[k] {
				sb.WriteString("=")
				sb.WriteString(url.QueryEscape(v))
			}
		}
	}
	return sb.String()
}

// jitteredTTL adds random jitter to prevent cache stampede.
func jitteredTTL(ttlSecs int64) int64 {
	if ttlSecs <= 0 {
		return ttlSecs
	}
	b := make([]byte, 8)
	rand.Read(b)
	val := math.Float64frombits(binary.BigEndian.Uint64(b))
	jitter := (val - 0.5) * 2 * float64(ttlSecs) * 0.1
	return ttlSecs + int64(jitter)
}

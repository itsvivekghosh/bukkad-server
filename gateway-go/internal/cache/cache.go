package cache

import (
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
)

// Entry is a cached upstream response.
type Entry struct {
	Status int
	Header http.Header
	Body   []byte
}

// variant is a single Vary-dimensioned cached response.
type variant struct {
	entry     Entry
	expiresAt time.Time
}

// storeEntry holds all variants for a cache key plus the Vary fields that
// produced them.
type storeEntry struct {
	variants   map[string]*variant
	varyFields []string
}

// TTLCache is a concurrency-safe in-memory TTL cache with Vary support.
type TTLCache struct {
	mu      sync.RWMutex
	items   map[string]*storeEntry
	ttl     time.Duration
	maxSize int
	stop    chan struct{}
	once    sync.Once
}

// New creates a TTL cache. maxSize <= 0 means unbounded. ttl <= 0 disables
// expiry (entries live until evicted).
func New(ttl time.Duration, maxSize int) *TTLCache {
	c := &TTLCache{
		items:   make(map[string]*storeEntry),
		ttl:     ttl,
		maxSize: maxSize,
		stop:    make(chan struct{}),
	}
	go c.janitor()
	return c
}

// janitor periodically removes expired variants.
func (c *TTLCache) janitor() {
	interval := c.ttl
	if interval <= 0 || interval > time.Minute {
		interval = time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.stop:
			return
		case now := <-ticker.C:
			c.mu.Lock()
			for key, se := range c.items {
				for vk, v := range se.variants {
					if !v.expiresAt.IsZero() && now.After(v.expiresAt) {
						delete(se.variants, vk)
					}
				}
				if len(se.variants) == 0 {
					delete(c.items, key)
				}
			}
			c.mu.Unlock()
		}
	}
}

// Get returns the cached entry matching key and the request headers, honouring
// the Vary fields recorded when the entry was stored.
func (c *TTLCache) Get(key string, reqHeader http.Header) (Entry, bool) {
	c.mu.RLock()
	se, ok := c.items[key]
	if !ok {
		c.mu.RUnlock()
		return Entry{}, false
	}
	vk := varyFingerprint(se.varyFields, reqHeader)
	v, ok := se.variants[vk]
	if !ok {
		c.mu.RUnlock()
		return Entry{}, false
	}
	if !v.expiresAt.IsZero() && time.Now().After(v.expiresAt) {
		c.mu.RUnlock()
		c.mu.Lock()
		delete(se.variants, vk)
		if len(se.variants) == 0 {
			delete(c.items, key)
		}
		c.mu.Unlock()
		return Entry{}, false
	}
	entry := v.entry
	c.mu.RUnlock()
	return entry, true
}

// Set stores an entry under key. varyFields names the request headers the
// response varies on; reqHeader is the request that produced the entry and is
// used to compute the variant fingerprint. ttl <= 0 uses the cache default.
func (c *TTLCache) Set(key string, entry Entry, varyFields []string, reqHeader http.Header, ttl time.Duration) {
	if ttl <= 0 {
		ttl = c.ttl
	}
	var expires time.Time
	if ttl > 0 {
		expires = time.Now().Add(ttl)
	}

	vk := varyFingerprint(varyFields, reqHeader)

	c.mu.Lock()
	defer c.mu.Unlock()

	se, ok := c.items[key]
	if !ok {
		c.evictLocked()
		se = &storeEntry{variants: make(map[string]*variant)}
		c.items[key] = se
	}
	se.varyFields = normalizeVary(varyFields)
	se.variants[vk] = &variant{entry: entry, expiresAt: expires}
}

// Delete removes all variants for key.
func (c *TTLCache) Delete(key string) {
	c.mu.Lock()
	delete(c.items, key)
	c.mu.Unlock()
}

// Len returns the number of distinct cache keys.
func (c *TTLCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

// Close stops the janitor goroutine. Safe to call multiple times.
func (c *TTLCache) Close() {
	c.once.Do(func() { close(c.stop) })
}

// evictLocked drops an arbitrary key when the cache is full.
func (c *TTLCache) evictLocked() {
	if c.maxSize <= 0 || len(c.items) < c.maxSize {
		return
	}
	for k := range c.items {
		delete(c.items, k)
		return
	}
}

// BuildKey builds the canonical cache key from method, path and query values.
// Query parameters are sorted by key (and by value within a key) so equivalent
// requests map to the same key regardless of parameter order.
func BuildKey(method, path string, query url.Values) string {
	var b strings.Builder
	b.WriteString(strings.ToUpper(method))
	b.WriteByte(':')
	b.WriteString(path)
	if len(query) == 0 {
		return b.String()
	}
	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	b.WriteByte('?')
	first := true
	for _, k := range keys {
		values := append([]string(nil), query[k]...)
		sort.Strings(values)
		for _, v := range values {
			if !first {
				b.WriteByte('&')
			}
			first = false
			b.WriteString(url.QueryEscape(k))
			b.WriteByte('=')
			b.WriteString(url.QueryEscape(v))
		}
	}
	return b.String()
}

// varyFingerprint produces a stable fingerprint of the request headers named by
// varyFields. Missing headers are treated as the empty string.
func varyFingerprint(varyFields []string, header http.Header) string {
	fields := normalizeVary(varyFields)
	if len(fields) == 0 {
		return ""
	}
	var b strings.Builder
	for i, f := range fields {
		if i > 0 {
			b.WriteByte('|')
		}
		b.WriteString(strings.ToLower(f))
		b.WriteByte('=')
		b.WriteString(header.Get(f))
	}
	return b.String()
}

func normalizeVary(fields []string) []string {
	if len(fields) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(fields))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		key := strings.ToLower(f)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}
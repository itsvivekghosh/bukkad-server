package middleware

import (
	"hash/fnv"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

// SSEConsistentHashConfig configures consistent hashing for SSE connections
type SSEConsistentHashConfig struct {
	// Header to use for hashing (e.g., "X-User-ID", "Authorization")
	HashHeader string
	// Fallback to client IP if header not present
	FallbackToIP bool
	// Number of virtual nodes per upstream (for better distribution)
	VirtualNodes int
	// List of upstream servers for SSE
	Upstreams []string
}

// sseHasher implements consistent hashing
type sseHasher struct {
	upstreams    []string
	virtualNodes int
	hashRing     map[uint32]string
	sortedKeys   []uint32
}

func newSSEHasher(upstreams []string, virtualNodes int) *sseHasher {
	if virtualNodes <= 0 {
		virtualNodes = 150
	}
	h := &sseHasher{
		upstreams:    upstreams,
		virtualNodes: virtualNodes,
		hashRing:     make(map[uint32]string),
		sortedKeys:   make([]uint32, 0, len(upstreams)*virtualNodes),
	}
	h.rebuild()
	return h
}

func (h *sseHasher) rebuild() {
	h.hashRing = make(map[uint32]string)
	h.sortedKeys = make([]uint32, 0, len(h.upstreams)*h.virtualNodes)

	for _, upstream := range h.upstreams {
		for i := 0; i < h.virtualNodes; i++ {
			key := h.hash(upstream + "#" + string(rune(i)))
			h.hashRing[key] = upstream
			h.sortedKeys = append(h.sortedKeys, key)
		}
	}

	// Sort keys
	sort.Slice(h.sortedKeys, func(i, j int) bool {
		return h.sortedKeys[i] < h.sortedKeys[j]
	})
}

func (h *sseHasher) hash(key string) uint32 {
	hasher := fnv.New32a()
	hasher.Write([]byte(key))
	return hasher.Sum32()
}

func (h *sseHasher) get(key string) string {
	if len(h.sortedKeys) == 0 {
		return ""
	}

	hash := h.hash(key)
	// Binary search for the first key >= hash
	idx := sort.Search(len(h.sortedKeys), func(i int) bool {
		return h.sortedKeys[i] >= hash
	})
	if idx == len(h.sortedKeys) {
		idx = 0 // Wrap around
	}
	return h.hashRing[h.sortedKeys[idx]]
}

// SSEConsistentHashMiddleware routes SSE connections consistently to upstreams
func SSEConsistentHashMiddleware(cfg SSEConsistentHashConfig) gin.HandlerFunc {
	if cfg.HashHeader == "" {
		cfg.HashHeader = "X-User-ID"
	}
	if cfg.VirtualNodes <= 0 {
		cfg.VirtualNodes = 150
	}

	var hasher *sseHasher
	if len(cfg.Upstreams) > 0 {
		hasher = newSSEHasher(cfg.Upstreams, cfg.VirtualNodes)
	}

	return func(c *gin.Context) {
		// Only apply to SSE/EventSource requests
		accept := c.GetHeader("Accept")
		if !strings.Contains(accept, "text/event-stream") {
			c.Next()
			return
		}

		if hasher == nil {
			c.Next()
			return
		}

		// Determine hash key
		hashKey := c.GetHeader(cfg.HashHeader)
		if hashKey == "" && cfg.FallbackToIP {
			hashKey = c.ClientIP()
		}
		if hashKey == "" {
			c.Next()
			return
		}

		// Get upstream
		upstream := hasher.get(hashKey)
		if upstream != "" {
			c.Set("sse_upstream", upstream)
			c.Header("X-SSE-Upstream", upstream)
		}

		c.Next()
	}
}
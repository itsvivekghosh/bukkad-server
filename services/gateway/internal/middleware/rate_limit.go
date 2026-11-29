package middleware

import (
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// EdgeRateLimitFilter provides in-memory fixed-window rate limiting at the edge.
type EdgeRateLimitFilter struct {
	enabled  bool
	failOpen bool
	rules    []rateRule

	mu     sync.Mutex
	counts map[string]*windowCount
}

type windowCount struct {
	count int
	reset time.Time
}

// rateRule defines a single rate limit rule.
type rateRule struct {
	bucket     string
	method     string
	pathPrefix string
	limit      int
	windowSecs int
}

// NewEdgeRateLimitFilter creates a new EdgeRateLimitFilter.
func NewEdgeRateLimitFilter(enabled, failOpen bool) *EdgeRateLimitFilter {
	return &EdgeRateLimitFilter{
		enabled:  enabled,
		failOpen: failOpen,
		counts:   make(map[string]*windowCount),
		rules: []rateRule{
			{"edge-login", "POST", "/api/v1/auth/login", 10, 60},
			{"edge-order-create", "POST", "/api/v1/orders", 20, 60},
			{"edge-order-create", "POST", "/api/v1/customers/", 20, 60},
			{"edge-customer-wallet", "POST", "/api/v1/customers/", 60, 60},
			{"edge-payment", "POST", "/api/v1/payments/", 100, 60},
			{"edge-notification", "POST", "/api/v1/notifications/", 120, 60},
			{"edge-webhook", "POST", "/api/v1/payments/webhooks/", 600, 60},
		},
	}
}

// Middleware returns the Fiber handler for rate limiting.
func (f *EdgeRateLimitFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !f.enabled {
			return c.Next()
		}
		rule := f.matchRule(c)
		if rule == nil {
			return c.Next()
		}
		// client key: bucket + client IP
		key := rule.bucket + "|" + c.IP()
		allowed, retryAfter := f.increment(key, rule.limit, rule.windowSecs)
		if !allowed {
			c.Set("Retry-After", itoa(retryAfter))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    "RATE_LIMITED",
				"message": "too many requests",
			})
		}
		return c.Next()
	}
}

// increment records a hit and reports whether it is within the limit.
func (f *EdgeRateLimitFilter) increment(key string, limit, windowSecs int) (bool, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	w, ok := f.counts[key]
	if !ok || now.After(w.reset) {
		f.counts[key] = &windowCount{count: 1, reset: now.Add(time.Duration(windowSecs) * time.Second)}
		return true, 0
	}
	if w.count >= limit {
		return false, int(time.Until(w.reset).Seconds()) + 1
	}
	w.count++
	return true, 0
}

func (f *EdgeRateLimitFilter) matchRule(c *fiber.Ctx) *rateRule {
	for i := range f.rules {
		r := &f.rules[i]
		if c.Method() == r.method && strings.HasPrefix(c.Path(), r.pathPrefix) {
			return r
		}
	}
	return nil
}

func itoa(n int) string {
	if n <= 0 {
		return "1"
	}
	// small helper avoiding strconv import churn
	digits := ""
	for n > 0 {
		digits = string(rune('0'+n%10)) + digits
		n /= 10
	}
	return digits
}
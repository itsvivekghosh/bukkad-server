package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// EdgeAccountLockoutFilter locks accounts after repeated failed logins.
type EdgeAccountLockoutFilter struct {
	enabled   bool
	threshold int
	window    time.Duration
	lockFor   time.Duration

	mu      sync.Mutex
	fails   map[string]*failRecord
}

type failRecord struct {
	count   int
	resetAt time.Time
	locked  bool
}

// NewEdgeAccountLockoutFilter creates a lockout filter. Window/lock are in seconds.
func NewEdgeAccountLockoutFilter(enabled bool, threshold, windowSecs, lockSecs int) *EdgeAccountLockoutFilter {
	if threshold <= 0 {
		threshold = 5
	}
	window := time.Duration(windowSecs) * time.Second
	lockFor := time.Duration(lockSecs) * time.Second
	if window <= 0 {
		window = 15 * time.Minute
	}
	if lockFor <= 0 {
		lockFor = 15 * time.Minute
	}
	return &EdgeAccountLockoutFilter{enabled: enabled, threshold: threshold, window: window, lockFor: lockFor, fails: make(map[string]*failRecord)}
}

// IsLocked reports whether the key (e.g., email/IP) is currently locked.
func (f *EdgeAccountLockoutFilter) IsLocked(key string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	r, ok := f.fails[key]
	if !ok {
		return false
	}
	if r.locked && time.Now().After(r.resetAt) {
		// lock expired
		delete(f.fails, key)
		return false
	}
	return r.locked
}

// RecordFailure records a failed attempt; locks the key if threshold reached.
func (f *EdgeAccountLockoutFilter) RecordFailure(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	r, ok := f.fails[key]
	if !ok || now.After(r.resetAt) {
		r = &failRecord{resetAt: now.Add(f.window)}
		f.fails[key] = r
	}
	r.count++
	if r.count >= f.threshold {
		r.locked = true
		r.resetAt = now.Add(f.lockFor)
	}
}

// Reset clears failures for a key (on successful login).
func (f *EdgeAccountLockoutFilter) Reset(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.fails, key)
}

// Middleware returns the Fiber handler.
func (f *EdgeAccountLockoutFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if !f.enabled {
			return c.Next()
		}
		key := c.Get("X-Account-Key", c.IP())
		if f.IsLocked(key) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    "ACCOUNT_LOCKED",
				"message": "account temporarily locked",
			})
		}
		return c.Next()
	}
}
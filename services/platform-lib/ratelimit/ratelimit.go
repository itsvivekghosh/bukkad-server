package ratelimit

import (
	"sync"
	"time"
)

// Limiter is a rate limiter.
type Limiter struct {
	tokens map[string]*tokenBucket
	mu     sync.RWMutex
	rate   int
	period time.Duration
}

type tokenBucket struct {
	tokens   int
	lastTime time.Time
}

// NewLimiter creates a new rate limiter.
func NewLimiter(rate int, period time.Duration) *Limiter {
	return &Limiter{
		tokens: make(map[string]*tokenBucket),
		rate:   rate,
		period: period,
	}
}

// Allow checks if a request is allowed for the given key.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket, ok := l.tokens[key]
	if !ok {
		bucket = &tokenBucket{
			tokens:   l.rate,
			lastTime: time.Now(),
		}
		l.tokens[key] = bucket
	}

	now := time.Now()
	elapsed := now.Sub(bucket.lastTime)
	bucket.lastTime = now

	refill := int(elapsed.Nanoseconds() / l.period.Nanoseconds()) * l.rate
	bucket.tokens += refill
	if bucket.tokens > l.rate {
		bucket.tokens = l.rate
	}

	if bucket.tokens > 0 {
		bucket.tokens--
		return true
	}
	return false
}

// Remaining returns the remaining tokens for a key.
func (l *Limiter) Remaining(key string) int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	bucket, ok := l.tokens[key]
	if !ok {
		return l.rate
	}
	return bucket.tokens
}

// Reset resets the token bucket for a key.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.tokens[key] = &tokenBucket{
		tokens:   l.rate,
		lastTime: time.Now(),
	}
}

// SetRate sets the rate limit.
func (l *Limiter) SetRate(rate int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rate = rate
}

// SetPeriod sets the rate limit period.
func (l *Limiter) SetPeriod(period time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.period = period
}
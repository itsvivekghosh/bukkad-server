package ratelimit

import (
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimitExceededException is returned when a login is rate-limited.
type RateLimitExceededException struct {
	Message      string
	RetryAfter   int
}

func (e *RateLimitExceededException) Error() string {
	return e.Message
}

// LoginLockoutService manages Redis-backed failed-login lockout per
// (email, IP) with an exponential lockout window.
type LoginLockoutService struct {
	lockouts map[string]*lockoutEntry
	mu       sync.RWMutex
	properties *LoginLockoutProperties
}

type lockoutEntry struct {
	failures   int
	lastFailure time.Time
	lockUntil  time.Time
	strikes    int
}

// NewLoginLockoutService creates a new LoginLockoutService.
func NewLoginLockoutService(properties *LoginLockoutProperties) *LoginLockoutService {
	return &LoginLockoutService{
		lockouts:  make(map[string]*lockoutEntry),
		properties: properties,
	}
}

// assertAllowed throws RateLimitExceededException while the (email, IP) pair
// is locked out.
func (s *LoginLockoutService) AssertAllowed(email, ip string) error {
	s.mu.RLock()
	entry, exists := s.lockouts[key(kindLock, email, ip)]
	s.mu.RUnlock()

	if exists && entry.lockUntil.After(time.Now()) {
		remaining := time.Until(entry.lockUntil)
		retryAfterSeconds := int(math.Ceil(remaining.Seconds()))
		if retryAfterSeconds < 1 {
			retryAfterSeconds = 1
		}
		return &RateLimitExceededException{
			Message:     "Too many failed login attempts for this account; try again later",
			RetryAfter: retryAfterSeconds,
		}
	}
	return nil
}

// RecordFailure records a failed credential attempt. Returns a signed verdict:
// a positive value is the running failure count within the window (still below
// the threshold), a negative value is the negated lock horizon in milliseconds
// — the remaining TTL of an active lock, or the freshly imposed escalating
// duration on the crossing attempt.
func (s *LoginLockoutService) RecordFailure(email, ip string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := key(kindLock, email, ip)
	entry, exists := s.lockouts[key]
	if !exists {
		entry = &lockoutEntry{}
		s.lockouts[key] = entry
	}

	now := time.Now()

	// If lock has expired, reset counters
	if entry.lockUntil.After(now) {
		// Still locked, return negative remaining
		remaining := entry.lockUntil.Sub(now).Milliseconds()
		return -remaining
	}

	// Reset if outside failure window
	if entry.lastFailure.Add(time.Duration(s.properties.FailureWindowSeconds) * time.Second).Before(now) {
		entry.failures = 0
		entry.strikes = 0
	}

	entry.failures++
	entry.lastFailure = now

	if entry.failures >= s.properties.Threshold {
		// Crossed threshold - impose lock
		entry.strikes++
		lockMillis := s.properties.BaseLockSeconds * 1000
		doublings := entry.strikes - 1
		for i := 0; i < doublings; i++ {
			lockMillis *= 2
		}
		if lockMillis > s.properties.MaxLockSeconds*1000 {
			lockMillis = s.properties.MaxLockSeconds * 1000
		}
		entry.lockUntil = now.Add(time.Duration(lockMillis) * time.Millisecond)
		return -int64(lockMillis)
	}

	return int64(entry.failures)
}

// RecordSuccess clears counters, lock and escalation history on successful
// credential check.
func (s *LoginLockoutService) RecordSuccess(email, ip string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.lockouts, key(kindLock, email, ip))
}

// IsLockedOut returns true if the (email, IP) pair is currently locked out.
func (s *LoginLockoutService) IsLockedOut(email, ip string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, exists := s.lockouts[key(kindLock, email, ip)]
	if !exists {
		return false
	}
	return entry.lockUntil.After(time.Now())
}

// GetRemainingAttempts returns the number of remaining attempts before lockout.
func (s *LoginLockoutService) GetRemainingAttempts(email, ip string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, exists := s.lockouts[key(kindLock, email, ip)]
	if !exists {
		return s.properties.Threshold
	}
	remaining := s.properties.Threshold - entry.failures
	if remaining < 0 {
		return 0
	}
	return remaining
}

const (
	kindLock   = "lock"
	kindFail   = "fail"
	kindStrike = "strikes"
)

func key(kind, email, ip string) string {
	return fmt.Sprintf("%s:%s", kind, identityOf(email, ip))
}

// identityOf returns a normalized (email, IP) pair, email normalized so casing
// cannot split the counter.
func identityOf(email, ip string) string {
	normalizedEmail := "unknown"
	if email != "" {
		normalizedEmail = strings.ToLower(strings.TrimSpace(email))
	}
	normalizedIP := "unknown"
	if ip != "" && ip != "unknown" {
		normalizedIP = strings.ReplaceAll(ip, ":", "_")
	}
	return normalizedEmail + "|" + normalizedIP
}

// RemoteIP extracts the client IP from an HTTP request. Remote address only
// — X-Forwarded-For is client-spoofable (same posture as the platform
// WebRateLimitKeyResolver).
func RemoteIP(r *http.Request) string {
	if r == nil {
		return "unknown"
	}
	ip := r.RemoteAddr
	if ip == "" || ip == "unknown" {
		return "unknown"
	}
	return ip
}

package middleware

import (
	"sync"
	"time"
)

// EdgeFeatureFlags manages edge feature flags for kill switches.
type EdgeFeatureFlags struct {
	overrides map[string]bool
	rollout   map[string]int
	mu        sync.RWMutex
	ttl       time.Duration
	lastLoad  time.Time
}

// NewEdgeFeatureFlags creates a new EdgeFeatureFlags.
func NewEdgeFeatureFlags(ttl time.Duration) *EdgeFeatureFlags {
	return &EdgeFeatureFlags{
		overrides: make(map[string]bool),
		rollout:   make(map[string]int),
		ttl:       ttl,
	}
}

// IsRouteEnabled checks if a route flag is enabled (with optional rollout by subjectID bucket 0-99).
func (f *EdgeFeatureFlags) IsRouteEnabled(flagKey string, subjectID int64) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()

	if override, ok := f.overrides[flagKey]; ok {
		return override
	}
	if pct, ok := f.rollout[flagKey]; ok {
		bucket := int(subjectID % 100)
		if bucket < 0 {
			bucket = -bucket
		}
		return bucket < pct
	}
	return true
}

// SetFlag sets a flag override.
func (f *EdgeFeatureFlags) SetFlag(key string, value bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.overrides[key] = value
	f.lastLoad = time.Now()
}

// SetRollout sets the rollout percentage (0-100) for a flag.
func (f *EdgeFeatureFlags) SetRollout(key string, pct int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	f.rollout[key] = pct
	f.lastLoad = time.Now()
}

// PrimeOverride sets a flag override for testing.
func (f *EdgeFeatureFlags) PrimeOverride(key string, value bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.overrides[key] = value
	f.lastLoad = time.Now()
}

// RemoveOverride removes a flag override.
func (f *EdgeFeatureFlags) RemoveOverride(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.overrides, key)
	f.lastLoad = time.Now()
}

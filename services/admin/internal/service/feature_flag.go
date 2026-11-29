package service

import (
	"sync"
)

// FeatureFlagService manages feature flags with in-memory store + rollout.
type FeatureFlagService struct {
	mu     sync.RWMutex
	flags  map[string]bool
	rollout map[string]int // percentage 0-100
}

// NewFeatureFlagService creates a feature flag service.
func NewFeatureFlagService() *FeatureFlagService {
	return &FeatureFlagService{flags: make(map[string]bool), rollout: make(map[string]int)}
}

// Set sets a flag's enabled state.
func (s *FeatureFlagService) Set(key string, enabled bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.flags[key] = enabled
}

// SetRollout sets the rollout percentage for a flag.
func (s *FeatureFlagService) SetRollout(key string, pct int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	s.rollout[key] = pct
}

// IsEnabled reports whether a flag is enabled for a given user bucket (0-99).
func (s *FeatureFlagService) IsEnabled(key string, userBucket int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.flags[key] {
		return false
	}
	pct, ok := s.rollout[key]
	if !ok {
		return true // fully rolled out
	}
	return userBucket < pct
}

// List returns all flag states.
func (s *FeatureFlagService) List() map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]bool, len(s.flags))
	for k, v := range s.flags {
		out[k] = v
	}
	return out
}
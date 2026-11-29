package service

import (
	"context"
	"sync"
)

// LikeCounterManager tracks like counts for posts with in-memory caching.
type LikeCounterManager struct {
	mu     sync.RWMutex
	counts map[int64]int
}

// NewLikeCounterManager creates a new LikeCounterManager.
func NewLikeCounterManager() *LikeCounterManager {
	return &LikeCounterManager{counts: make(map[int64]int)}
}

// Increment increments the like count for a post.
func (m *LikeCounterManager) Increment(ctx context.Context, postID int64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counts[postID]++
	return m.counts[postID]
}

// Decrement decrements the like count for a post (min 0).
func (m *LikeCounterManager) Decrement(ctx context.Context, postID int64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counts[postID] > 0 {
		m.counts[postID]--
	}
	return m.counts[postID]
}

// Get returns the like count for a post.
func (m *LikeCounterManager) Get(ctx context.Context, postID int64) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.counts[postID]
}

// Reset clears the counter for a post.
func (m *LikeCounterManager) Reset(ctx context.Context, postID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.counts, postID)
}
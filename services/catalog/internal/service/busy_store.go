package service

import (
	"context"
	"sync"
)

// InMemoryBusyStore is a simple in-memory implementation of RestaurantBusyStore.
type InMemoryBusyStore struct {
	mu    sync.RWMutex
	busy  map[int64]bool
	extra map[int64]int
}

// NewInMemoryBusyStore creates a new in-memory busy store.
func NewInMemoryBusyStore() *InMemoryBusyStore {
	return &InMemoryBusyStore{
		busy:  make(map[int64]bool),
		extra: make(map[int64]int),
	}
}

// SetBusy sets the busy status for a restaurant.
func (s *InMemoryBusyStore) SetBusy(ctx context.Context, restaurantID int64, busy bool, extraPrepMinutes int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.busy[restaurantID] = busy
	s.extra[restaurantID] = extraPrepMinutes
	return nil
}

// IsBusy returns the busy status and extra prep minutes for a restaurant.
func (s *InMemoryBusyStore) IsBusy(ctx context.Context, restaurantID int64) (bool, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.busy[restaurantID], s.extra[restaurantID], nil
}
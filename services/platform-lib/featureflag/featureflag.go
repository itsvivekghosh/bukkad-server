package featureflag

import (
	"context"
	"sync"
	"time"
)

// Flag represents a feature flag.
type Flag struct {
	Key        string    `json:"key"`
	Enabled    bool      `json:"enabled"`
	Variants   map[string]interface{} `json:"variants,omitempty"`
	Rollout    float64   `json:"rollout,omitempty"` // 0.0 to 1.0
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Store stores feature flags.
type Store interface {
	Get(ctx context.Context, key string) (*Flag, error)
	Set(ctx context.Context, flag *Flag) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context) ([]*Flag, error)
}

// Manager manages feature flags.
type Manager struct {
	store Store
	flags map[string]*Flag
	mu    sync.RWMutex
}

// NewManager creates a new feature flag manager.
func NewManager(store Store) *Manager {
	return &Manager{
		store: store,
		flags: make(map[string]*Flag),
	}
}

// Get returns a feature flag by key.
func (m *Manager) Get(ctx context.Context, key string) (*Flag, error) {
	m.mu.RLock()
	flag, ok := m.flags[key]
	m.mu.RUnlock()

	if ok {
		return flag, nil
	}

	flag, err := m.store.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	m.flags[key] = flag
	m.mu.Unlock()

	return flag, nil
}

// IsEnabled checks if a feature flag is enabled.
func (m *Manager) IsEnabled(ctx context.Context, key string) (bool, error) {
	flag, err := m.Get(ctx, key)
	if err != nil {
		return false, err
	}
	return flag.Enabled, nil
}

// Set creates or updates a feature flag.
func (m *Manager) Set(ctx context.Context, flag *Flag) error {
	flag.UpdatedAt = time.Now()
	if err := m.store.Set(ctx, flag); err != nil {
		return err
	}

	m.mu.Lock()
	m.flags[flag.Key] = flag
	m.mu.Unlock()
	return nil
}

// Delete removes a feature flag.
func (m *Manager) Delete(ctx context.Context, key string) error {
	if err := m.store.Delete(ctx, key); err != nil {
		return err
	}

	m.mu.Lock()
	delete(m.flags, key)
	m.mu.Unlock()
	return nil
}

// List returns all feature flags.
func (m *Manager) List(ctx context.Context) ([]*Flag, error) {
	return m.store.List(ctx)
}
package secrets

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"time"
)

// ErrSecretNotFound is returned when a secret key does not exist.
var ErrSecretNotFound = errors.New("secrets: not found")

// Secret represents a cached secret value.
type Secret struct {
	Key        string    `json:"key"`
	Value      string    `json:"value"`
	Version    int       `json:"version"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// Store is the interface for secret storage backends.
type Store interface {
	Get(ctx context.Context, key string) (*Secret, error)
	Set(ctx context.Context, secret *Secret) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context) ([]*Secret, error)
}

// Manager provides secret management with caching.
type Manager struct {
	store  Store
	cache  sync.Map
	ttl    time.Duration
}

// NewManager creates a new secrets manager.
func NewManager(store Store, ttl time.Duration) *Manager {
	return &Manager{
		store: store,
		ttl:   ttl,
	}
}

func (m *Manager) Get(ctx context.Context, key string) (*Secret, error) {
	if cached, ok := m.cache.Load(key); ok {
		return cached.(*Secret), nil
	}
	secret, err := m.store.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	m.cache.Store(key, secret)
	return secret, nil
}

func (m *Manager) Set(ctx context.Context, secret *Secret) error {
	if err := m.store.Set(ctx, secret); err != nil {
		return err
	}
	m.cache.Store(secret.Key, secret)
	return nil
}

func (m *Manager) Delete(ctx context.Context, key string) error {
	if err := m.store.Delete(ctx, key); err != nil {
		return err
	}
	m.cache.Delete(key)
	return nil
}

func (m *Manager) List(ctx context.Context) ([]*Secret, error) {
	return m.store.List(ctx)
}

// EnvStore resolves secrets from environment variables (optionally prefixed).
// Set/Delete are no-ops (env is read-only); use for local/dev or as a fallback.
type EnvStore struct {
	mu     sync.RWMutex
	prefix string
	// cache of resolved values to support List
	known map[string]*Secret
}

// NewEnvStore creates an EnvStore. If prefix is non-empty, keys are looked up as prefix+KEY.
func NewEnvStore(prefix string) *EnvStore {
	return &EnvStore{prefix: prefix, known: make(map[string]*Secret)}
}

func (s *EnvStore) envKey(key string) string { return s.prefix + key }

func (s *EnvStore) Get(_ context.Context, key string) (*Secret, error) {
	// First check known cache
	s.mu.RLock()
	if sec, ok := s.known[key]; ok {
		s.mu.RUnlock()
		return sec, nil
	}
	s.mu.RUnlock()

	// Then check environment
	v, ok := os.LookupEnv(s.envKey(key))
	if !ok {
		return nil, ErrSecretNotFound
	}
	now := time.Now().UTC()
	sec := &Secret{Key: key, Value: v, Version: 1, CreatedAt: now, UpdatedAt: now}
	s.mu.Lock()
	s.known[key] = sec
	s.mu.Unlock()
	return sec, nil
}

func (s *EnvStore) Set(_ context.Context, secret *Secret) error {
	// env is read-only; record as known for List.
	s.mu.Lock()
	s.known[secret.Key] = secret
	s.mu.Unlock()
	return nil
}

func (s *EnvStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	delete(s.known, key)
	s.mu.Unlock()
	return nil
}

func (s *EnvStore) List(_ context.Context) ([]*Secret, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Secret, 0, len(s.known))
	for _, v := range s.known {
		out = append(out, v)
	}
	return out, nil
}

// FileStore loads secrets from a flat properties file (KEY=VALUE per line).
type FileStore struct {
	mu     sync.RWMutex
	values map[string]string
}

// NewFileStore parses a properties-style secret file.
func NewFileStore(content string) *FileStore {
	fs := &FileStore{values: make(map[string]string)}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, "="); i > 0 {
			fs.values[strings.TrimSpace(line[:i])] = strings.TrimSpace(line[i+1:])
		}
	}
	return fs
}

func (f *FileStore) Get(_ context.Context, key string) (*Secret, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	v, ok := f.values[key]
	if !ok {
		return nil, ErrSecretNotFound
	}
	now := time.Now().UTC()
	return &Secret{Key: key, Value: v, Version: 1, CreatedAt: now, UpdatedAt: now}, nil
}

func (f *FileStore) Set(_ context.Context, secret *Secret) error {
	f.mu.Lock()
	f.values[secret.Key] = secret.Value
	f.mu.Unlock()
	return nil
}

func (f *FileStore) Delete(_ context.Context, key string) error {
	f.mu.Lock()
	delete(f.values, key)
	f.mu.Unlock()
	return nil
}

func (f *FileStore) List(_ context.Context) ([]*Secret, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make([]*Secret, 0, len(f.values))
	now := time.Now().UTC()
	for k, v := range f.values {
		out = append(out, &Secret{Key: k, Value: v, CreatedAt: now, UpdatedAt: now})
	}
	return out, nil
}

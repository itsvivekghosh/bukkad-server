package secrets

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// SecretsManagerClient is the minimal AWS Secrets Manager interface.
type SecretsManagerClient interface {
	GetSecretValue(ctx context.Context, secretID string) (string, error)
	PutSecretValue(ctx context.Context, secretID, value string) error
	DeleteSecret(ctx context.Context, secretID string) error
	ListSecrets(ctx context.Context) ([]string, error)
}

// SecretsManagerStore resolves secrets from AWS Secrets Manager with caching.
type SecretsManagerStore struct {
	client SecretsManagerClient
	mu     sync.RWMutex
	cache  map[string]*Secret
	ttl    time.Duration
}

// NewSecretsManagerStore creates a Secrets Manager-backed store.
func NewSecretsManagerStore(client SecretsManagerClient, ttl time.Duration) *SecretsManagerStore {
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &SecretsManagerStore{client: client, cache: make(map[string]*Secret), ttl: ttl}
}

func (s *SecretsManagerStore) Get(ctx context.Context, key string) (*Secret, error) {
	s.mu.RLock()
	if sec, ok := s.cache[key]; ok && time.Since(sec.UpdatedAt) < s.ttl {
		s.mu.RUnlock()
		return sec, nil
	}
	s.mu.RUnlock()

	v, err := s.client.GetSecretValue(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("secretsmanager get %s: %w", key, err)
	}
	now := time.Now().UTC()
	sec := &Secret{Key: key, Value: v, Version: 1, CreatedAt: now, UpdatedAt: now}
	s.mu.Lock()
	s.cache[key] = sec
	s.mu.Unlock()
	return sec, nil
}

func (s *SecretsManagerStore) Set(ctx context.Context, secret *Secret) error {
	if err := s.client.PutSecretValue(ctx, secret.Key, secret.Value); err != nil {
		return err
	}
	s.mu.Lock()
	secret.UpdatedAt = time.Now().UTC()
	s.cache[secret.Key] = secret
	s.mu.Unlock()
	return nil
}

func (s *SecretsManagerStore) Delete(ctx context.Context, key string) error {
	if err := s.client.DeleteSecret(ctx, key); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.cache, key)
	s.mu.Unlock()
	return nil
}

func (s *SecretsManagerStore) List(ctx context.Context) ([]*Secret, error) {
	keys, err := s.client.ListSecrets(ctx)
	if err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Secret, 0, len(keys))
	for _, k := range keys {
		if sec, ok := s.cache[k]; ok {
			out = append(out, sec)
		} else {
			out = append(out, &Secret{Key: k})
		}
	}
	return out, nil
}

var _ = strings.TrimSpace
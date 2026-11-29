package secrets

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

type testSecretsRepository struct {
	secrets map[string]*Secret
	mu      sync.RWMutex
}

func newTestSecretsRepository() *testSecretsRepository {
	return &testSecretsRepository{
		secrets: make(map[string]*Secret),
	}
}

func (r *testSecretsRepository) Get(ctx context.Context, key string) (*Secret, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if secret, ok := r.secrets[key]; ok {
		return secret, nil
	}
	return nil, fmt.Errorf("secret not found: %s", key)
}

func (r *testSecretsRepository) Set(ctx context.Context, secret *Secret) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.secrets[secret.Key] = secret
	return nil
}

func (r *testSecretsRepository) Delete(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.secrets, key)
	return nil
}

func (r *testSecretsRepository) List(ctx context.Context) ([]*Secret, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var secrets []*Secret
	for _, secret := range r.secrets {
		secrets = append(secrets, secret)
	}
	return secrets, nil
}

func TestSecretsManager_GetAndSet(t *testing.T) {
	repo := newTestSecretsRepository()
	manager := NewManager(repo, time.Minute)

	secret := &Secret{
		Key:       "test-key",
		Value:     "secret-value",
		Version:   1,
		CreatedAt: time.Now(),
	}

	err := manager.Set(context.Background(), secret)
	if err != nil {
		t.Fatalf("failed to set secret: %v", err)
	}

	retrieved, err := manager.Get(context.Background(), "test-key")
	if err != nil {
		t.Fatalf("failed to get secret: %v", err)
	}
	if retrieved.Value != "secret-value" {
		t.Fatalf("expected value secret-value, got %s", retrieved.Value)
	}
}

func TestSecretsManager_GetMissing(t *testing.T) {
	repo := newTestSecretsRepository()
	manager := NewManager(repo, time.Minute)

	_, err := manager.Get(context.Background(), "nonexistent")
	if err == nil {
		t.Fatal("expected error for missing secret")
	}
}

func TestSecretsManager_Delete(t *testing.T) {
	repo := newTestSecretsRepository()
	manager := NewManager(repo, time.Minute)

	secret := &Secret{
		Key:       "test-key",
		Value:     "secret-value",
		Version:   1,
		CreatedAt: time.Now(),
	}

	err := manager.Set(context.Background(), secret)
	if err != nil {
		t.Fatalf("failed to set secret: %v", err)
	}

	err = manager.Delete(context.Background(), "test-key")
	if err != nil {
		t.Fatalf("failed to delete secret: %v", err)
	}

	_, err = manager.Get(context.Background(), "test-key")
	if err == nil {
		t.Fatal("expected error for deleted secret")
	}
}

func TestSecretsManager_List(t *testing.T) {
	repo := newTestSecretsRepository()
	manager := NewManager(repo, time.Minute)

	for i := 0; i < 3; i++ {
		secret := &Secret{
			Key:       fmt.Sprintf("key-%d", i),
			Value:     fmt.Sprintf("value-%d", i),
			Version:   1,
			CreatedAt: time.Now(),
		}
		err := manager.Set(context.Background(), secret)
		if err != nil {
			t.Fatalf("failed to set secret %d: %v", i, err)
		}
	}

	secrets, err := manager.List(context.Background())
	if err != nil {
		t.Fatalf("failed to list secrets: %v", err)
	}
	if len(secrets) != 3 {
		t.Fatalf("expected 3 secrets, got %d", len(secrets))
	}
}
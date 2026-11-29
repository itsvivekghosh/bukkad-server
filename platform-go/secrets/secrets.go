package secrets

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/hashicorp/vault/api"
)

type SecretManager interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context) ([]string, error)
	Close() error
}

type Secret struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LocalSecretManager struct {
	secrets map[string]*Secret
	mu      sync.RWMutex
}

func NewLocalSecretManager() *LocalSecretManager {
	return &LocalSecretManager{
		secrets: make(map[string]*Secret),
	}
}

func (s *LocalSecretManager) Get(ctx context.Context, key string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	secret, ok := s.secrets[key]
	if !ok {
		return "", errors.New("secret not found")
	}
	return secret.Value, nil
}

func (s *LocalSecretManager) Set(ctx context.Context, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.secrets[key] = &Secret{
		Key:       key,
		Value:     value,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	return nil
}

func (s *LocalSecretManager) Delete(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.secrets, key)
	return nil
}

func (s *LocalSecretManager) List(ctx context.Context) ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.secrets))
	for key := range s.secrets {
		keys = append(keys, key)
	}
	return keys, nil
}

func (s *LocalSecretManager) Close() error {
	return nil
}

type VaultSecretManager struct {
	client *api.Client
	mu     sync.RWMutex
}

func NewVaultSecretManager(address, token string, ttl time.Duration) (*VaultSecretManager, error) {
	config := api.DefaultConfig()
	config.Address = address
	client, err := api.NewClient(config)
	if err != nil {
		return nil, err
	}
	client.SetToken(token)

	return &VaultSecretManager{
		client: client,
	}, nil
}

func (v *VaultSecretManager) Get(ctx context.Context, key string) (string, error) {
	secret, err := v.client.Logical().Read(key)
	if err != nil {
		return "", err
	}

	if secret == nil || secret.Data == nil {
		return "", errors.New("secret not found")
	}

	value, ok := secret.Data["value"].(string)
	if !ok {
		return "", errors.New("secret value not found")
	}

	return value, nil
}

func (v *VaultSecretManager) Set(ctx context.Context, key, value string) error {
	_, err := v.client.Logical().Write(key, map[string]interface{}{
		"value": value,
	})
	return err
}

func (v *VaultSecretManager) Delete(ctx context.Context, key string) error {
	_, err := v.client.Logical().Delete(key)
	return err
}

func (v *VaultSecretManager) List(ctx context.Context) ([]string, error) {
	secret, err := v.client.Logical().List("")
	if err != nil {
		return nil, err
	}

	if secret == nil || secret.Data == nil {
		return []string{}, nil
	}

	keys, ok := secret.Data["keys"].([]interface{})
	if !ok {
		return []string{}, nil
	}

	result := make([]string, len(keys))
	for i, k := range keys {
		result[i] = k.(string)
	}

	return result, nil
}

func (v *VaultSecretManager) Close() error {
	return nil
}

func NewSecretManager(config SecretConfig) (SecretManager, error) {
	switch config.Provider {
	case "vault":
		return NewVaultSecretManager(config.Address, config.Token, config.TTL)
	case "local":
		return NewLocalSecretManager(), nil
	default:
		return nil, fmt.Errorf("unknown secret provider: %s", config.Provider)
	}
}

type SecretConfig struct {
	Provider string
	Address  string
	Token    string
	TTL      time.Duration
}
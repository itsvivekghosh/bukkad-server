package secrets

import (
	"context"
	"os"
)

type SecretManager interface {
	GetSecret(ctx context.Context, key string) (string, error)
	SetSecret(ctx context.Context, key, value string) error
}

type EnvFileSecretManager struct{}

func NewEnvFileSecretManager() *EnvFileSecretManager {
	return &EnvFileSecretManager{}
}

func (m *EnvFileSecretManager) GetSecret(ctx context.Context, key string) (string, error) {
	// Convert key to environment variable format
	envKey := convertKeyToEnv(key)
	if val := os.Getenv(envKey); val != "" {
		return val, nil
	}
	return "", nil
}

func (m *EnvFileSecretManager) SetSecret(ctx context.Context, key, value string) error {
	// EnvFileSecretManager doesn't support setting secrets
	return nil
}

func convertKeyToEnv(key string) string {
	// Convert jwt/private_key to JWT_PRIVATE_KEY
	result := ""
	for _, c := range key {
		if c == '/' || c == '-' || c == '.' {
			result += "_"
		} else {
			result += string(c)
		}
	}
	return result
}

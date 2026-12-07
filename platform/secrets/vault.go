package secrets

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/hashicorp/vault/api"
)

type VaultConfig struct {
	Address  string
	RoleID   string
	SecretID string
	MountPath string
	AuthPath string
}

type Client struct {
	client      *api.Client
	mountPath   string
	authPath    string
	roleID      string
	secretID    string
	address     string
	prefix      string
	authenticated bool
}

func NewVaultClient(config VaultConfig) (*Client, error) {
	if config.Address == "" {
		return nil, fmt.Errorf("vault address is required")
	}
	// For direct client creation, require auth credentials
	if config.RoleID == "" || config.SecretID == "" {
		return nil, fmt.Errorf("role_id and secret_id are required")
	}

	if config.MountPath == "" {
		config.MountPath = "secret"
	}
	if config.AuthPath == "" {
		config.AuthPath = "auth/approle"
	}

	addr := strings.TrimSuffix(config.Address, "/")
	mountPath := strings.TrimSuffix(config.MountPath, "/")
	authPath := strings.TrimSuffix(config.AuthPath, "/")

		apiConfig := api.DefaultConfig()
		apiConfig.Address = addr

		client, err := api.NewClient(apiConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create Vault client: %w", err)
		}

		// Don't authenticate immediately - defer to first use
		client.SetToken("")

		return &Client{
			client:      client,
			mountPath:   mountPath,
			authPath:    authPath,
			roleID:      config.RoleID,
			secretID:    config.SecretID,
			address:     addr,
			prefix:      "",
			authenticated: false,
		}, nil
	}

func newVaultClientWithoutAuth(config VaultConfig, prefix string) (*Client, error) {
	if config.Address == "" {
		return nil, fmt.Errorf("vault address is required")
	}

	if config.MountPath == "" {
		config.MountPath = "secret"
	}
	if config.AuthPath == "" {
		config.AuthPath = "auth/approle"
	}

	addr := strings.TrimSuffix(config.Address, "/")
	mountPath := strings.TrimSuffix(config.MountPath, "/")
	authPath := strings.TrimSuffix(config.AuthPath, "/")

	apiConfig := api.DefaultConfig()
	apiConfig.Address = addr

	client, err := api.NewClient(apiConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Vault client: %w", err)
	}

	// Don't authenticate immediately - defer to first use
	client.SetToken("")

	return &Client{
		client:      client,
		mountPath:   mountPath,
		authPath:    authPath,
		roleID:      config.RoleID,
		secretID:    config.SecretID,
		address:     addr,
		prefix:      prefix,
		authenticated: false,
	}, nil
}

func NewVaultClientWithEnvFallback(prefix string) (*Client, error) {
	addr := os.Getenv(fmt.Sprintf("%s_VAULT_ADDR", prefix))
	if addr == "" {
		addr = os.Getenv("VAULT_ADDR")
	}
	if addr == "" {
		addr = "http://vault:8200"
	}

	roleID := os.Getenv(fmt.Sprintf("%s_VAULT_ROLE_ID", prefix))
	if roleID == "" {
		roleID = os.Getenv("VAULT_ROLE_ID")
	}

	secretID := os.Getenv(fmt.Sprintf("%s_VAULT_SECRET_ID", prefix))
	if secretID == "" {
		secretID = os.Getenv("VAULT_SECRET_ID")
	}

	// Allow creating client without Vault credentials for testing
	// If roleID/secretID not set, create client without auth
	if roleID == "" || secretID == "" {
		return newVaultClientWithoutAuth(VaultConfig{
			Address: addr,
		}, prefix)
	}

	return NewVaultClient(VaultConfig{
		Address:  addr,
		RoleID:   roleID,
		SecretID: secretID,
	})
}

func (c *Client) ensureAuthenticated(ctx context.Context) error {
	if c.authenticated {
		return nil
	}

	// If roleID/secretID not set, skip authentication (for testing)
	if c.roleID == "" || c.secretID == "" {
		return nil // Allow fallback to environment variables
	}

	secret, err := c.client.Logical().Write(c.authPath+"/login", map[string]interface{}{
		"role_id":   c.roleID,
		"secret_id": c.secretID,
	})
	if err != nil {
		// If Vault is not available, return error but don't fail completely
		// Allow fallback to environment variables
		return fmt.Errorf("failed to authenticate with Vault: %w", err)
	}

	if secret == nil || secret.Auth == nil {
		return fmt.Errorf("no auth response from Vault")
	}

	c.client.SetToken(secret.Auth.ClientToken)
	c.authenticated = true
	return nil
}

func (c *Client) GetSecret(ctx context.Context, path string) (map[string]interface{}, error) {
	if err := c.ensureAuthenticated(ctx); err != nil {
		// If authentication fails, return empty data and nil error to allow fallback in GetSecretFromEnv
		return nil, nil
	}

	fullPath := strings.TrimPrefix(path, "/")
	secret, err := c.client.KVv2(c.mountPath).Get(ctx, fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read secret %s: %w", path, err)
	}
	return secret.Data, nil
}

func (c *Client) GetSecretMap(ctx context.Context, path string) (map[string]string, error) {
	data, err := c.GetSecret(ctx, path)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(data))
	for k, v := range data {
		result[k] = fmt.Sprintf("%v", v)
	}
	return result, nil
}

func (c *Client) GetDatabaseCredentials(ctx context.Context, role string) (map[string]interface{}, error) {
	if err := c.ensureAuthenticated(ctx); err != nil {
		return nil, err
	}

	secret, err := c.client.Logical().Read(fmt.Sprintf("database/creds/%s", role))
	if err != nil {
		return nil, fmt.Errorf("failed to get database credentials: %w", err)
	}
	if secret == nil {
		return nil, fmt.Errorf("no credentials found for role %s", role)
	}
	return secret.Data, nil
}

func (c *Client) GetSecretWithRetry(ctx context.Context, path string, maxRetries int) (map[string]interface{}, error) {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		secret, err := c.GetSecret(ctx, path)
		if err == nil {
			return secret, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}
	}
	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

func (c *Client) GetSecretFromEnv(ctx context.Context, key string) (string, error) {
	// Use client's prefix if available
	var envKey string
	if c.prefix == "" {
		envKey = strings.ToUpper(strings.ReplaceAll(key, "/", "_"))
		envKey = strings.ReplaceAll(envKey, "-", "_")
	} else {
		envKey = strings.ToUpper(fmt.Sprintf("%s_%s", c.prefix, key))
		envKey = strings.ReplaceAll(envKey, "/", "_")
		envKey = strings.ReplaceAll(envKey, "-", "_")
	}

	// Try Vault first
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := c.GetSecret(ctx, key)
	if err == nil {
		if val, ok := data["value"].(string); ok {
			return val, nil
		}
		// Try common keys
		for _, k := range []string{"value", "password", "secret", "token", "key"} {
			if val, ok := data[k].(string); ok {
				return val, nil
			}
		}
	}

	// Fallback to environment variable
	if val := os.Getenv(envKey); val != "" {
		return val, nil
	}

	return "", fmt.Errorf("secret not found in Vault or environment: %s", key)
}

func (c *Client) GetSecretFromEnvWithPrefix(ctx context.Context, prefix, key string) (string, error) {
	envKey := strings.ToUpper(fmt.Sprintf("%s_%s", prefix, key))
	envKey = strings.ReplaceAll(envKey, "/", "_")
	envKey = strings.ReplaceAll(envKey, "-", "_")

	// Try Vault first
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	data, err := c.GetSecret(ctx, key)
	if err == nil {
		if val, ok := data["value"].(string); ok {
			return val, nil
		}
		for _, k := range []string{"value", "password", "secret", "token", "key"} {
			if val, ok := data[k].(string); ok {
				return val, nil
			}
		}
	}

	// Fallback to environment variable
	if val := os.Getenv(envKey); val != "" {
		return val, nil
	}

	return "", fmt.Errorf("secret not found in Vault or environment: %s", key)
}

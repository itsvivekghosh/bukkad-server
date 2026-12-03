package secrets

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/vault/api"
)

type VaultClient struct {
	client        *api.Client
	mountPath     string
	cache         map[string]*cachedSecret
	cacheMux      sync.RWMutex
	ttl           time.Duration
	roleID        string
	secretID      string
	authPath      string
	tokenMu       sync.Mutex
	token         string
	tokenExpiry   time.Time
	envPrefix     string // for env fallback
}

type cachedSecret struct {
	value     string
	expiresAt time.Time
}

// VaultConfig holds configuration for Vault client
type VaultConfig struct {
	Address    string
	RoleID     string
	SecretID   string
	MountPath  string
	AuthPath   string // default: "auth/approle"
	TokenTTL   time.Duration
	CacheTTL   time.Duration
}

// NewVaultClient creates a new Vault client with AppRole authentication
func NewVaultClient(cfg VaultConfig) (*VaultClient, error) {
	if cfg.Address == "" {
		cfg.Address = os.Getenv("VAULT_ADDR")
	}
	if cfg.Address == "" {
		return nil, fmt.Errorf("vault address is required")
	}

	if cfg.RoleID == "" {
		cfg.RoleID = os.Getenv("VAULT_ROLE_ID")
	}
	if cfg.SecretID == "" {
		cfg.SecretID = os.Getenv("VAULT_SECRET_ID")
	}
	if cfg.RoleID == "" || cfg.SecretID == "" {
		return nil, fmt.Errorf("vault role_id and secret_id are required for AppRole auth")
	}

	if cfg.MountPath == "" {
		cfg.MountPath = "secret"
	}
	if cfg.AuthPath == "" {
		cfg.AuthPath = "auth/approle"
	}
	if cfg.TokenTTL == 0 {
		cfg.TokenTTL = 1 * time.Hour
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 5 * time.Minute
	}

	config := api.DefaultConfig()
	config.Address = cfg.Address

	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create vault client: %w", err)
	}

	vc := &VaultClient{
		client:    client,
		mountPath: cfg.MountPath,
		cache:     make(map[string]*cachedSecret),
		ttl:       cfg.CacheTTL,
		roleID:    cfg.RoleID,
		secretID:  cfg.SecretID,
		authPath:  cfg.AuthPath,
	}

	// Initial authentication
	if err := vc.authenticate(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to authenticate with vault: %w", err)
	}

	// Start token renewal background goroutine
	go vc.renewToken(context.Background())

	return vc, nil
}

// authenticate performs AppRole authentication
func (v *VaultClient) authenticate(ctx context.Context) error {
	v.tokenMu.Lock()
	defer v.tokenMu.Unlock()

	secret, err := v.client.Logical().WriteWithContext(ctx, v.authPath+"/login", map[string]interface{}{
		"role_id":   v.roleID,
		"secret_id": v.secretID,
	})
	if err != nil {
		return fmt.Errorf("approle login failed: %w", err)
	}

	if secret == nil || secret.Auth == nil {
		return fmt.Errorf("no auth data returned from vault")
	}

	v.token = secret.Auth.ClientToken
	// Calculate token expiry with a 5-minute buffer
	if secret.Auth.LeaseDuration > 0 {
		v.tokenExpiry = time.Now().Add(time.Duration(secret.Auth.LeaseDuration) * time.Second).Add(-5 * time.Minute)
	} else {
		v.tokenExpiry = time.Now().Add(v.tokenExpiry.Sub(time.Now())) // Use default TTL
	}

	v.client.SetToken(v.token)
	return nil
}

// ensureValidToken ensures the token is valid, re-authenticating if necessary
func (v *VaultClient) ensureValidToken(ctx context.Context) error {
	v.tokenMu.Lock()
	expired := time.Now().After(v.tokenExpiry)
	v.tokenMu.Unlock()

	if expired {
		return v.authenticate(ctx)
	}
	return nil
}

func (v *VaultClient) GetSecret(ctx context.Context, path string) (string, error) {
	// Check cache
	v.cacheMux.RLock()
	if cached, ok := v.cache[path]; ok && time.Now().Before(cached.expiresAt) {
		v.cacheMux.RUnlock()
		return cached.value, nil
	}
	v.cacheMux.RUnlock()

	// Ensure token is valid
	if err := v.ensureValidToken(ctx); err != nil {
		return "", err
	}

	// Fetch from Vault
	secret, err := v.client.KVv2(v.mountPath).Get(ctx, path)
	if err != nil {
		return "", fmt.Errorf("failed to get secret from vault: %w", err)
	}

	value, ok := secret.Data["data"].(map[string]interface{})["value"].(string)
	if !ok {
		// Try alternative format
		if val, ok := secret.Data["value"].(string); ok {
			value = val
		} else {
			return "", fmt.Errorf("secret not found or invalid format at path: %s", path)
		}
	}

	// Cache
	v.cacheMux.Lock()
	v.cache[path] = &cachedSecret{
		value:     value,
		expiresAt: time.Now().Add(v.ttl),
	}
	v.cacheMux.Unlock()

	return value, nil
}

func (v *VaultClient) GetSecretMap(ctx context.Context, path string) (map[string]string, error) {
	if err := v.ensureValidToken(ctx); err != nil {
		return nil, err
	}

	secret, err := v.client.KVv2(v.mountPath).Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to get secret map from vault: %w", err)
	}

	result := make(map[string]string)
	data, ok := secret.Data["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("secret data format invalid at path: %s", path)
	}

	for k, v := range data {
		if str, ok := v.(string); ok {
			result[k] = str
		}
	}
	return result, nil
}

// Database credentials rotation
func (v *VaultClient) GetDatabaseCredentials(ctx context.Context, role string) (username, password string, err error) {
	if err := v.ensureValidToken(ctx); err != nil {
		return "", "", err
	}

	creds, err := v.client.Logical().ReadWithContext(ctx, fmt.Sprintf("database/creds/%s", role))
	if err != nil {
		return "", "", fmt.Errorf("failed to get database credentials: %w", err)
	}

	username, _ = creds.Data["username"].(string)
	password, _ = creds.Data["password"].(string)
	if username == "" || password == "" {
		return "", "", fmt.Errorf("invalid database credentials format")
	}
	return username, password, nil
}

func (v *VaultClient) renewToken(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Minute) // Renew every 15 minutes
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			v.tokenMu.Lock()
			// Renew if token expires within 30 minutes
			if time.Now().Add(30 * time.Minute).After(v.tokenExpiry) {
				v.tokenMu.Unlock()
				if err := v.authenticate(ctx); err != nil {
					// Log error but continue - token might still be valid
				}
			} else {
				v.tokenMu.Unlock()
			}
		}
	}
}

// ConfigLoader loads configuration from Vault
type ConfigLoader struct {
	vault *VaultClient
}

func NewConfigLoader(vault *VaultClient) *ConfigLoader {
	return &ConfigLoader{vault: vault}
}

func (cl *ConfigLoader) LoadSecret(ctx context.Context, path string) (string, error) {
	return cl.vault.GetSecret(ctx, path)
}

func (cl *ConfigLoader) LoadSecretMap(ctx context.Context, path string) (map[string]string, error) {
	return cl.vault.GetSecretMap(ctx, path)
}

// WithFallback creates a VaultClient that falls back to environment variables
func WithFallback(cfg VaultConfig, fallbackEnvPrefix string) (*VaultClient, error) {
	client, err := NewVaultClient(cfg)
	if err != nil {
		// If Vault is unavailable, try to load from environment
		if fallbackEnvPrefix != "" {
			return NewVaultClientWithEnvFallback(fallbackEnvPrefix)
		}
		return nil, err
	}
	return client, nil
}

// NewVaultClientWithEnvFallback creates a client that only uses environment variables
func NewVaultClientWithEnvFallback(prefix string) (*VaultClient, error) {
	return &VaultClient{
		client:    nil,
		mountPath: "env",
		cache:     make(map[string]*cachedSecret),
		ttl:       5 * time.Minute,
		envPrefix: prefix,
	}, nil
}

func (v *VaultClient) GetSecretFromEnv(ctx context.Context, path string) (string, error) {
	// Convert path like "database/credentials" to env var like "DATABASE_CREDENTIALS"
	envKey := v.envPrefix + "_" + pathToEnvKey(path)
	return os.Getenv(envKey), nil
}

func pathToEnvKey(path string) string {
	return strings.ToUpper(strings.ReplaceAll(path, "/", "_"))
}
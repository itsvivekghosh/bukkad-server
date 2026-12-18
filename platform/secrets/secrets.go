package secrets

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager/types"
	"github.com/hashicorp/vault/api"
	"go.uber.org/zap"
)

// SecretsBackend defines the interface for secrets backends
type SecretsBackend interface {
	// GetSecret retrieves a secret by key
	GetSecret(ctx context.Context, key string) (string, error)

	// GetSecretMap retrieves multiple secrets as a map
	GetSecretMap(ctx context.Context, prefix string) (map[string]string, error)

	// SetSecret stores a secret
	SetSecret(ctx context.Context, key, value string) error

	// DeleteSecret deletes a secret
	DeleteSecret(ctx context.Context, key string) error

	// ListSecrets lists secret keys with a prefix
	ListSecrets(ctx context.Context, prefix string) ([]string, error)

	// Close closes the backend
	Close() error

	// BackendType returns the backend type
	BackendType() string
}

// SecretsManager manages secrets from multiple backends
type SecretsManager struct {
	backends       map[string]SecretsBackend
	defaultBackend string
	logger         *zap.Logger
	mu             sync.RWMutex
}

// NewSecretsManager creates a new secrets manager
func NewSecretsManager(logger *zap.Logger) *SecretsManager {
	if logger == nil {
		logger = zap.L().Named("secrets")
	}
	return &SecretsManager{
		backends: make(map[string]SecretsBackend),
		logger:   logger,
	}
}

// RegisterBackend registers a secrets backend
func (m *SecretsManager) RegisterBackend(name string, backend SecretsBackend) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.backends[name] = backend
	if m.defaultBackend == "" {
		m.defaultBackend = name
	}
	m.logger.Info("Secrets backend registered", zap.String("name", name), zap.String("type", backend.BackendType()))
}

// SetDefaultBackend sets the default backend
func (m *SecretsManager) SetDefaultBackend(name string) error {
	m.mu.RLock()
	_, ok := m.backends[name]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("backend %s not registered", name)
	}
	m.mu.Lock()
	m.defaultBackend = name
	m.mu.Unlock()
	return nil
}

// GetSecret retrieves a secret from the default backend
func (m *SecretsManager) GetSecret(ctx context.Context, key string) (string, error) {
	m.mu.RLock()
	backend, ok := m.backends[m.defaultBackend]
	m.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("no default backend configured")
	}

	return backend.GetSecret(ctx, key)
}

// GetSecretFromBackend retrieves a secret from a specific backend
func (m *SecretsManager) GetSecretFromBackend(ctx context.Context, backendName, key string) (string, error) {
	m.mu.RLock()
	backend, ok := m.backends[backendName]
	m.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("backend %s not found", backendName)
	}

	return backend.GetSecret(ctx, key)
}

// GetSecretMap retrieves multiple secrets from the default backend
func (m *SecretsManager) GetSecretMap(ctx context.Context, prefix string) (map[string]string, error) {
	m.mu.RLock()
	backend, ok := m.backends[m.defaultBackend]
	m.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("no default backend configured")
	}

	return backend.GetSecretMap(ctx, prefix)
}

// SetSecret stores a secret in the default backend
func (m *SecretsManager) SetSecret(ctx context.Context, key, value string) error {
	m.mu.RLock()
	backend, ok := m.backends[m.defaultBackend]
	m.mu.RUnlock()

	if !ok {
		return fmt.Errorf("no default backend configured")
	}

	return backend.SetSecret(ctx, key, value)
}

// RotateSecret replaces a secret's value in the default backend using the
// supplied generator and returns the new value. The old value is overwritten
// in place (backends with versioning, e.g. Vault KV v2 / AWS SM, retain
// history server-side). Callers must reload dependent clients after rotation.
func (m *SecretsManager) RotateSecret(ctx context.Context, key string, generate func() (string, error)) (string, error) {
	if generate == nil {
		generate = GenerateRandomSecret
	}
	newValue, err := generate()
	if err != nil {
		return "", fmt.Errorf("generate new secret: %w", err)
	}
	if err := m.SetSecret(ctx, key, newValue); err != nil {
		return "", fmt.Errorf("store rotated secret: %w", err)
	}
	m.logger.Info("Secret rotated", zap.String("key", key))
	return newValue, nil
}

// GenerateRandomSecret returns a cryptographically random secret (48 bytes, base64url).
func GenerateRandomSecret() (string, error) {
	b := make([]byte, 48)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// StartRotationLoop rotates each key on a ticker until ctx is cancelled.
// Failures are logged and rotation continues with the next key/interval;
// a failed rotation leaves the old value in place (SetSecret is atomic per
// backend). Intended for long-lived services: call with a background ctx
// tied to process lifetime, keys are secret names (never values).
func (m *SecretsManager) StartRotationLoop(ctx context.Context, keys []string, interval time.Duration) {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				m.logger.Info("Secret rotation loop stopped", zap.Strings("keys", keys))
				return
			case <-ticker.C:
				for _, key := range keys {
					if _, err := m.RotateSecret(ctx, key, nil); err != nil {
						m.logger.Error("Secret rotation failed", zap.String("key", key), zap.Error(err))
					}
				}
			}
		}
	}()
}

// DeleteSecret deletes a secret from the default backend
func (m *SecretsManager) DeleteSecret(ctx context.Context, key string) error {
	m.mu.RLock()
	backend, ok := m.backends[m.defaultBackend]
	m.mu.RUnlock()

	if !ok {
		return fmt.Errorf("no default backend configured")
	}

	return backend.DeleteSecret(ctx, key)
}

// Close closes all backends
func (m *SecretsManager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errs []string
	for name, backend := range m.backends {
		if err := backend.Close(); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", name, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing backends: %s", strings.Join(errs, "; "))
	}
	return nil
}

// AWSSecretsManagerConfig holds AWS Secrets Manager configuration
type AWSSecretsManagerConfig struct {
	Region          string
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	CacheTTL        time.Duration
	Logger          *zap.Logger
}

// AWSSecretsManagerBackend implements SecretsBackend using AWS Secrets Manager
type AWSSecretsManagerBackend struct {
	client   *secretsmanager.Client
	cache    map[string]*cachedSecret
	cacheTTL time.Duration
	cacheMu  sync.RWMutex
	logger   *zap.Logger
}

type cachedSecret struct {
	value     string
	expiresAt time.Time
}

// NewAWSSecretsManagerBackend creates a new AWS Secrets Manager backend
func NewAWSSecretsManagerBackend(ctx context.Context, cfg AWSSecretsManagerConfig) (*AWSSecretsManagerBackend, error) {
	if cfg.Logger == nil {
		cfg.Logger = zap.L().Named("secrets.aws")
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 5 * time.Minute
	}

	opts := []func(*config.LoadOptions) error{
		config.WithRegion(cfg.Region),
	}

	if cfg.Endpoint != "" {
		opts = append(opts, config.WithBaseEndpoint(cfg.Endpoint))
	}

	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		creds := aws.CredentialsProviderFunc(func(ctx context.Context) (aws.Credentials, error) {
			return aws.Credentials{
				AccessKeyID:     cfg.AccessKeyID,
				SecretAccessKey: cfg.SecretAccessKey,
				SessionToken:    cfg.SessionToken,
			}, nil
		})
		opts = append(opts, config.WithCredentialsProvider(creds))
	}

	awsCfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := secretsmanager.NewFromConfig(awsCfg)

	return &AWSSecretsManagerBackend{
		client:   client,
		cache:    make(map[string]*cachedSecret),
		cacheTTL: cfg.CacheTTL,
		logger:   cfg.Logger,
	}, nil
}

// BackendType returns the backend type
func (b *AWSSecretsManagerBackend) BackendType() string {
	return "aws-secretsmanager"
}

// GetSecret retrieves a secret by key
func (b *AWSSecretsManagerBackend) GetSecret(ctx context.Context, key string) (string, error) {
	// Check cache first
	b.cacheMu.RLock()
	if cached, ok := b.cache[key]; ok && time.Now().Before(cached.expiresAt) {
		b.cacheMu.RUnlock()
		return cached.value, nil
	}
	b.cacheMu.RUnlock()

	// Fetch from AWS
	output, err := b.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(key),
	})
	if err != nil {
		// Check if it's a not found error
		if isNotFoundError(err) {
			return "", fmt.Errorf("secret not found: %s", key)
		}
		return "", fmt.Errorf("failed to get secret: %w", err)
	}

	value := aws.ToString(output.SecretString)

	// Update cache
	b.cacheMu.Lock()
	b.cache[key] = &cachedSecret{
		value:     value,
		expiresAt: time.Now().Add(b.cacheTTL),
	}
	b.cacheMu.Unlock()

	return value, nil
}

// GetSecretMap retrieves multiple secrets as a map
func (b *AWSSecretsManagerBackend) GetSecretMap(ctx context.Context, prefix string) (map[string]string, error) {
	var result map[string]string

	paginator := secretsmanager.NewListSecretsPaginator(b.client, &secretsmanager.ListSecretsInput{
		Filters: []types.Filter{
			{
				Key:    types.FilterNameStringType("name"),
				Values: []string{prefix},
			},
		},
	})

	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list secrets: %w", err)
		}

		for _, secret := range output.SecretList {
			name := aws.ToString(secret.Name)
			if strings.HasPrefix(name, prefix) {
				value, err := b.GetSecret(ctx, name)
				if err != nil {
					b.logger.Warn("Failed to get secret", zap.String("name", name), zap.Error(err))
					continue
				}
				result[name] = value
			}
		}
	}

	return result, nil
}

// SetSecret stores a secret
func (b *AWSSecretsManagerBackend) SetSecret(ctx context.Context, key, value string) error {
	// Try to update first
	_, err := b.client.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:     aws.String(key),
		SecretString: aws.String(value),
	})
	if err != nil {
		// If not found, create it
		if isNotFoundError(err) {
			_, err = b.client.CreateSecret(ctx, &secretsmanager.CreateSecretInput{
				Name:         aws.String(key),
				SecretString: aws.String(value),
			})
			if err != nil {
				return fmt.Errorf("failed to create secret: %w", err)
			}
		} else {
			return fmt.Errorf("failed to put secret value: %w", err)
		}
	}

	// Invalidate cache
	b.cacheMu.Lock()
	delete(b.cache, key)
	b.cacheMu.Unlock()

	return nil
}

// DeleteSecret deletes a secret
func (b *AWSSecretsManagerBackend) DeleteSecret(ctx context.Context, key string) error {
	_, err := b.client.DeleteSecret(ctx, &secretsmanager.DeleteSecretInput{
		SecretId:                   aws.String(key),
		ForceDeleteWithoutRecovery: aws.Bool(true),
	})
	if err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}

	// Invalidate cache
	b.cacheMu.Lock()
	delete(b.cache, key)
	b.cacheMu.Unlock()

	return nil
}

// ListSecrets lists secret keys with a prefix
func (b *AWSSecretsManagerBackend) ListSecrets(ctx context.Context, prefix string) ([]string, error) {
	var names []string

	paginator := secretsmanager.NewListSecretsPaginator(b.client, &secretsmanager.ListSecretsInput{
		Filters: []types.Filter{
			{
				Key:    types.FilterNameStringType("name"),
				Values: []string{prefix},
			},
		},
	})

	for paginator.HasMorePages() {
		output, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list secrets: %w", err)
		}

		for _, secret := range output.SecretList {
			name := aws.ToString(secret.Name)
			if strings.HasPrefix(name, prefix) {
				names = append(names, name)
			}
		}
	}

	return names, nil
}

// Close closes the backend
func (b *AWSSecretsManagerBackend) Close() error {
	b.cacheMu.Lock()
	b.cache = nil
	b.cacheMu.Unlock()
	return nil
}

func isNotFoundError(err error) bool {
	// Check for AWS Secrets Manager ResourceNotFoundException
	return strings.Contains(err.Error(), "ResourceNotFoundException") ||
		strings.Contains(err.Error(), "not found")
}

// VaultConfig holds Vault configuration
type VaultConfig struct {
	Address    string
	Token      string
	RoleID     string
	SecretID   string
	AuthMethod string // "token", "approle", "kubernetes", "aws"
	AuthPath   string
	MountPath  string
	Namespace  string
	CacheTTL   time.Duration
	Logger     *zap.Logger
}

// VaultBackend implements SecretsBackend using HashiCorp Vault
type VaultBackend struct {
	client      *api.Client
	mountPath   string
	cache       map[string]*cachedSecret
	cacheTTL    time.Duration
	cacheMu     sync.RWMutex
	authMethod  string
	roleID      string
	secretID    string
	logger      *zap.Logger
	authMu      sync.Mutex
	token       string
	tokenExpiry time.Time
}

// NewVaultBackend creates a new Vault backend
func NewVaultBackend(ctx context.Context, cfg VaultConfig) (*VaultBackend, error) {
	if cfg.Logger == nil {
		cfg.Logger = zap.L().Named("secrets.vault")
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 5 * time.Minute
	}
	if cfg.MountPath == "" {
		cfg.MountPath = "secret"
	}
	if cfg.AuthMethod == "" {
		cfg.AuthMethod = "token"
	}

	apiConfig := api.DefaultConfig()
	apiConfig.Address = cfg.Address

	client, err := api.NewClient(apiConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create Vault client: %w", err)
	}

	b := &VaultBackend{
		client:     client,
		mountPath:  cfg.MountPath,
		cache:      make(map[string]*cachedSecret),
		cacheTTL:   cfg.CacheTTL,
		authMethod: cfg.AuthMethod,
		roleID:     cfg.RoleID,
		secretID:   cfg.SecretID,
		logger:     cfg.Logger,
		token:      cfg.Token,
	}

	// Authenticate if needed
	if cfg.Token == "" {
		if err := b.authenticate(ctx); err != nil {
			return nil, fmt.Errorf("failed to authenticate: %w", err)
		}
	} else {
		client.SetToken(cfg.Token)
	}

	return b, nil
}

func (b *VaultBackend) authenticate(ctx context.Context) error {
	b.authMu.Lock()
	defer b.authMu.Unlock()

	// Check if token is still valid
	if b.token != "" && time.Now().Before(b.tokenExpiry) {
		return nil
	}

	var secret *api.Secret
	var err error

	switch b.authMethod {
	case "token":
		// Static token auth: (re)apply the configured token. Expiry is
		// refreshed locally; server-side token TTL is enforced by Vault.
		if b.token == "" {
			return fmt.Errorf("vault token auth requires a configured token")
		}
		b.client.SetToken(b.token)
		b.tokenExpiry = time.Now().Add(55 * time.Minute)
		return nil
	case "approle":
		secret, err = b.client.Logical().Write("auth/approle/login", map[string]interface{}{
			"role_id":   b.roleID,
			"secret_id": b.secretID,
		})
	case "kubernetes":
		role := b.roleID
		if role == "" {
			role = os.Getenv("VAULT_K8S_ROLE")
		}
		if role == "" {
			role = "default"
		}
		tokenPath := os.Getenv("VAULT_K8S_TOKEN_PATH")
		if tokenPath == "" {
			tokenPath = "/var/run/secrets/kubernetes.io/serviceaccount/token"
		}
		jwtBytes, err := os.ReadFile(tokenPath)
		if err != nil {
			return fmt.Errorf("read kubernetes service account token: %w", err)
		}
		secret, err = b.client.Logical().Write("auth/kubernetes/login", map[string]interface{}{
			"role": role,
			"jwt":  strings.TrimSpace(string(jwtBytes)),
		})
	case "aws":
		role := b.roleID
		if role == "" {
			role = os.Getenv("VAULT_AWS_ROLE")
		}
		if role == "" {
			role = "default"
		}
		awsCfg, err := config.LoadDefaultConfig(ctx)
		if err != nil {
			return fmt.Errorf("load AWS config: %w", err)
		}
		region := awsCfg.Region
		if region == "" {
			region = os.Getenv("AWS_REGION")
		}
		if region == "" {
			region = "us-east-1"
		}
		stsURL := fmt.Sprintf("https://sts.%s.amazonaws.com/?Action=GetCallerIdentity&Version=2011-06-15", region)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, stsURL, nil)
		if err != nil {
			return err
		}
		creds, err := awsCfg.Credentials.Retrieve(ctx)
		if err != nil {
			return fmt.Errorf("retrieve AWS credentials: %w", err)
		}
		emptyHash := sha256.Sum256(nil)
		if err := v4.NewSigner().SignHTTP(ctx, creds, req, hex.EncodeToString(emptyHash[:]), "sts", region, time.Now()); err != nil {
			return fmt.Errorf("sign STS request: %w", err)
		}
		headers := make(map[string]string, len(req.Header))
		for name, values := range req.Header {
			headers[name] = strings.Join(values, ",")
		}
		headersJSON, err := json.Marshal(headers)
		if err != nil {
			return err
		}
		secret, err = b.client.Logical().Write("auth/aws/login", map[string]interface{}{
			"auth_type":               "iam",
			"role":                    role,
			"iam_http_request_method": http.MethodGet,
			"iam_request_url":         stsURL,
			"iam_request_headers":     base64.StdEncoding.EncodeToString(headersJSON),
			"iam_request_body":        "",
		})
	default:
		return fmt.Errorf("unsupported auth method: %s", b.authMethod)
	}

	if err != nil {
		return fmt.Errorf("vault authentication failed: %w", err)
	}

	if secret == nil || secret.Auth == nil {
		return fmt.Errorf("no auth response from Vault")
	}

	b.token = secret.Auth.ClientToken
	b.tokenExpiry = time.Now().Add(time.Duration(secret.Auth.LeaseDuration) * time.Second)
	b.client.SetToken(b.token)

	b.logger.Info("Vault authentication successful", zap.String("method", b.authMethod))
	return nil
}

// BackendType returns the backend type
func (b *VaultBackend) BackendType() string {
	return "vault"
}

// GetSecret retrieves a secret by key
func (b *VaultBackend) GetSecret(ctx context.Context, key string) (string, error) {
	// Check cache first
	b.cacheMu.RLock()
	if cached, ok := b.cache[key]; ok && time.Now().Before(cached.expiresAt) {
		b.cacheMu.RUnlock()
		return cached.value, nil
	}
	b.cacheMu.RUnlock()

	// Re-authenticate if needed
	if err := b.authenticate(ctx); err != nil {
		return "", fmt.Errorf("authentication failed: %w", err)
	}

	// Read secret from Vault KV v2
	fullPath := fmt.Sprintf("%s/data/%s", strings.TrimSuffix(b.mountPath, "/"), strings.TrimPrefix(key, "/"))
	secret, err := b.client.Logical().Read(fullPath)
	if err != nil {
		return "", fmt.Errorf("failed to read secret: %w", err)
	}

	if secret == nil || secret.Data == nil {
		return "", fmt.Errorf("secret not found: %s", key)
	}

	// KV v2 stores data in "data" field
	data, ok := secret.Data["data"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid secret format")
	}

	// Try to get value field, or use the first value
	var value string
	if v, ok := data["value"].(string); ok {
		value = v
	} else {
		// Use first value
		for _, v := range data {
			if s, ok := v.(string); ok {
				value = s
				break
			}
		}
	}

	if value == "" {
		return "", fmt.Errorf("secret value is empty: %s", key)
	}

	// Update cache
	b.cacheMu.Lock()
	b.cache[key] = &cachedSecret{
		value:     value,
		expiresAt: time.Now().Add(b.cacheTTL),
	}
	b.cacheMu.Unlock()

	return value, nil
}

// GetSecretMap retrieves multiple secrets as a map
func (b *VaultBackend) GetSecretMap(ctx context.Context, prefix string) (map[string]string, error) {
	// Vault KV v2 doesn't have a direct list with prefix
	// We need to list keys and then fetch each one
	keys, err := b.ListSecrets(ctx, prefix)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string)
	for _, key := range keys {
		value, err := b.GetSecret(ctx, key)
		if err != nil {
			b.logger.Warn("Failed to get secret", zap.String("key", key), zap.Error(err))
			continue
		}
		result[key] = value
	}

	return result, nil
}

// SetSecret stores a secret
func (b *VaultBackend) SetSecret(ctx context.Context, key, value string) error {
	if err := b.authenticate(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	fullPath := fmt.Sprintf("%s/data/%s", strings.TrimSuffix(b.mountPath, "/"), strings.TrimPrefix(key, "/"))
	_, err := b.client.Logical().Write(fullPath, map[string]interface{}{
		"data": map[string]interface{}{
			"value": value,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to write secret: %w", err)
	}

	// Invalidate cache
	b.cacheMu.Lock()
	delete(b.cache, key)
	b.cacheMu.Unlock()

	return nil
}

// DeleteSecret deletes a secret
func (b *VaultBackend) DeleteSecret(ctx context.Context, key string) error {
	if err := b.authenticate(ctx); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	fullPath := fmt.Sprintf("%s/data/%s", strings.TrimSuffix(b.mountPath, "/"), strings.TrimPrefix(key, "/"))
	_, err := b.client.Logical().Delete(fullPath)
	if err != nil {
		return fmt.Errorf("failed to delete secret: %w", err)
	}

	// Invalidate cache
	b.cacheMu.Lock()
	delete(b.cache, key)
	b.cacheMu.Unlock()

	return nil
}

// ListSecrets lists secret keys with a prefix
func (b *VaultBackend) ListSecrets(ctx context.Context, prefix string) ([]string, error) {
	if err := b.authenticate(ctx); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	fullPath := fmt.Sprintf("%s/metadata/%s", strings.TrimSuffix(b.mountPath, "/"), strings.TrimPrefix(prefix, "/"))
	secret, err := b.client.Logical().List(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to list secrets: %w", err)
	}

	if secret == nil || secret.Data == nil {
		return []string{}, nil
	}

	keys, ok := secret.Data["keys"].([]interface{})
	if !ok {
		return []string{}, nil
	}

	var names []string
	for _, k := range keys {
		if s, ok := k.(string); ok {
			names = append(names, prefix+"/"+s)
		}
	}

	return names, nil
}

// Close closes the backend
func (b *VaultBackend) Close() error {
	b.cacheMu.Lock()
	b.cache = nil
	b.cacheMu.Unlock()
	return nil
}

// EnvSecretsBackend implements SecretsBackend using environment variables
type EnvSecretsBackend struct {
	prefix string
	logger *zap.Logger
}

// NewEnvSecretsBackend creates a new environment variables backend
func NewEnvSecretsBackend(prefix string, logger *zap.Logger) *EnvSecretsBackend {
	if logger == nil {
		logger = zap.L().Named("secrets.env")
	}
	return &EnvSecretsBackend{
		prefix: prefix,
		logger: logger,
	}
}

// BackendType returns the backend type
func (b *EnvSecretsBackend) BackendType() string {
	return "env"
}

// GetSecret retrieves a secret by key
func (b *EnvSecretsBackend) GetSecret(ctx context.Context, key string) (string, error) {
	envKey := b.prefix + strings.ToUpper(strings.ReplaceAll(key, "/", "_"))
	value := os.Getenv(envKey)
	if value == "" {
		return "", fmt.Errorf("secret not found in environment: %s", envKey)
	}
	return value, nil
}

// GetSecretMap retrieves multiple secrets as a map
func (b *EnvSecretsBackend) GetSecretMap(ctx context.Context, prefix string) (map[string]string, error) {
	result := make(map[string]string)
	envPrefix := b.prefix + strings.ToUpper(strings.ReplaceAll(prefix, "/", "_"))
	if envPrefix != "" && !strings.HasSuffix(envPrefix, "_") {
		envPrefix += "_"
	}

	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		if strings.HasPrefix(parts[0], envPrefix) {
			key := strings.TrimPrefix(parts[0], b.prefix)
			key = strings.ToLower(strings.ReplaceAll(key, "_", "/"))
			result[key] = parts[1]
		}
	}

	return result, nil
}

// SetSecret stores a secret (not supported for env)
func (b *EnvSecretsBackend) SetSecret(ctx context.Context, key, value string) error {
	return fmt.Errorf("environment backend is read-only")
}

// DeleteSecret deletes a secret (not supported for env)
func (b *EnvSecretsBackend) DeleteSecret(ctx context.Context, key string) error {
	return fmt.Errorf("environment backend is read-only")
}

// ListSecrets lists secret keys with a prefix
func (b *EnvSecretsBackend) ListSecrets(ctx context.Context, prefix string) ([]string, error) {
	secrets, err := b.GetSecretMap(ctx, prefix)
	if err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(secrets))
	for k := range secrets {
		keys = append(keys, k)
	}
	return keys, nil
}

// Close closes the backend
func (b *EnvSecretsBackend) Close() error {
	return nil
}

// FileSecretsBackend implements SecretsBackend using a file
type FileSecretsBackend struct {
	filePath string
	cache    map[string]string
	cacheMu  sync.RWMutex
	logger   *zap.Logger
}

// NewFileSecretsBackend creates a new file-based secrets backend
func NewFileSecretsBackend(filePath string, logger *zap.Logger) (*FileSecretsBackend, error) {
	if logger == nil {
		logger = zap.L().Named("secrets.file")
	}
	return &FileSecretsBackend{
		filePath: filePath,
		cache:    make(map[string]string),
		logger:   logger,
	}, nil
}

// BackendType returns the backend type
func (b *FileSecretsBackend) BackendType() string {
	return "file"
}

// GetSecret retrieves a secret by key
func (b *FileSecretsBackend) GetSecret(ctx context.Context, key string) (string, error) {
	b.cacheMu.RLock()
	value, ok := b.cache[key]
	b.cacheMu.RUnlock()

	if ok {
		return value, nil
	}

	// Load from file
	if err := b.loadFile(); err != nil {
		return "", err
	}

	b.cacheMu.RLock()
	value, ok = b.cache[key]
	b.cacheMu.RUnlock()

	if !ok {
		return "", fmt.Errorf("secret not found in file: %s", key)
	}

	return value, nil
}

// GetSecretMap retrieves multiple secrets as a map
func (b *FileSecretsBackend) GetSecretMap(ctx context.Context, prefix string) (map[string]string, error) {
	if err := b.loadFile(); err != nil {
		return nil, err
	}

	b.cacheMu.RLock()
	defer b.cacheMu.RUnlock()

	result := make(map[string]string)
	for k, v := range b.cache {
		if strings.HasPrefix(k, prefix) {
			result[k] = v
		}
	}
	return result, nil
}

// SetSecret stores a secret
func (b *FileSecretsBackend) SetSecret(ctx context.Context, key, value string) error {
	b.cacheMu.Lock()
	b.cache[key] = value
	b.cacheMu.Unlock()

	return b.saveFile()
}

// DeleteSecret deletes a secret
func (b *FileSecretsBackend) DeleteSecret(ctx context.Context, key string) error {
	b.cacheMu.Lock()
	delete(b.cache, key)
	b.cacheMu.Unlock()

	return b.saveFile()
}

// ListSecrets lists secret keys with a prefix
func (b *FileSecretsBackend) ListSecrets(ctx context.Context, prefix string) ([]string, error) {
	if err := b.loadFile(); err != nil {
		return nil, err
	}

	b.cacheMu.RLock()
	defer b.cacheMu.RUnlock()

	var keys []string
	for k := range b.cache {
		if strings.HasPrefix(k, prefix) {
			keys = append(keys, k)
		}
	}
	return keys, nil
}

// Close closes the backend
func (b *FileSecretsBackend) Close() error {
	return nil
}

func (b *FileSecretsBackend) loadFile() error {
	// Simple implementation - in production use a proper format like JSON/YAML
	data, err := os.ReadFile(b.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // Empty file is OK
		}
		return fmt.Errorf("failed to read secrets file: %w", err)
	}

	// Parse as simple KEY=VALUE lines
	lines := strings.Split(string(data), "\n")
	b.cacheMu.Lock()
	defer b.cacheMu.Unlock()

	b.cache = make(map[string]string)
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			b.cache[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}

	return nil
}

func (b *FileSecretsBackend) saveFile() error {
	b.cacheMu.RLock()
	defer b.cacheMu.RUnlock()

	var lines []string
	for k, v := range b.cache {
		lines = append(lines, fmt.Sprintf("%s=%s", k, v))
	}

	return os.WriteFile(b.filePath, []byte(strings.Join(lines, "\n")), 0600)
}

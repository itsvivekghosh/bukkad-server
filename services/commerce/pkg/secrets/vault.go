// Package secrets provides a HashiCorp Vault client with environment-variable
// fallback. No credentials are hardcoded; values are fetched from Vault at
// runtime, falling back to environment variables when Vault is unavailable.
package secrets

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/platform/client"
	"github.com/bhukkad/platform/middleware"
)

// Client retrieves secrets from HashiCorp Vault with an environment-variable
// fallback.
type Client interface {
	// GetSecret returns the secret data stored at path.
	GetSecret(ctx context.Context, path string) (map[string]interface{}, error)
	// GetSecretString returns a single key from the secret at path.
	GetSecretString(ctx context.Context, path, key string) (string, error)
	// IsVaultAvailable reports whether the last Vault reachability attempt succeeded.
	IsVaultAvailable() bool
}

// Config holds Vault connection settings. All values are expected to come from
// environment variables or configuration; nothing is hardcoded.
type Config struct {
	Address  string        // e.g. http://vault:8200 (from VAULT_ADDR)
	Token    string        // Vault token (from VAULT_TOKEN)
	Mount    string        // KV mount path (default "secret")
	Timeout  time.Duration // HTTP client timeout
}

type vaultClient struct {
	cfg          Config
	client       *http.Client
	available    bool
	availableMu  sync.RWMutex
}

// New creates a Vault client. Calls fall back to environment variables when
// Vault is unreachable.
func New(cfg Config) Client {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Second
	}
	if cfg.Mount == "" {
		cfg.Mount = "secret"
	}

	cbConfig := middleware.CreateCircuitBreakerConfigFromEnv("vault")
	factory := client.NewHTTPClientFactory()
	httpClient := factory.CreateClient(client.ClientOptions{
		ServiceName: "vault",
		Timeout:     cfg.Timeout,
		CircuitBreaker: &cbConfig,
	})

	return &vaultClient{cfg: cfg, client: httpClient}
}

func (c *vaultClient) setAvailable(v bool) {
	c.availableMu.Lock()
	c.available = v
	c.availableMu.Unlock()
}

func (c *vaultClient) IsVaultAvailable() bool {
	c.availableMu.RLock()
	defer c.availableMu.RUnlock()
	return c.available
}

// GetSecret returns the secret data stored at path. On Vault failure it falls
// back to environment variables derived from the path.
func (c *vaultClient) GetSecret(ctx context.Context, path string) (map[string]interface{}, error) {
	if data, ok, err := c.getFromVault(ctx, path); err == nil && ok {
		c.setAvailable(true)
		if data == nil {
			data = map[string]interface{}{}
		}
		return data, nil
	}
	c.setAvailable(false)
	if data := c.envFallback(path); data != nil {
		return data, nil
	}
	return nil, fmt.Errorf("secret not found: %s (vault unavailable)", path)
}

// GetSecretString returns a single key from the secret at path.
func (c *vaultClient) GetSecretString(ctx context.Context, path, key string) (string, error) {
	data, err := c.GetSecret(ctx, path)
	if err != nil {
		return "", err
	}
	if v, ok := data[key]; ok {
		if s, ok := v.(string); ok {
			return s, nil
		}
		return "", fmt.Errorf("secret key %q is not a string", key)
	}
	// Direct environment fallback for the key itself.
	if v := os.Getenv(strings.ToUpper(key)); v != "" {
		return v, nil
	}
	return "", fmt.Errorf("secret key %q not found at %s", key, path)
}

type vaultResponse struct {
	Data struct {
		Data map[string]interface{} `json:"data"`
	} `json:"data"`
}

func (c *vaultClient) getFromVault(ctx context.Context, path string) (map[string]interface{}, bool, error) {
	addr := strings.TrimRight(c.cfg.Address, "/")
	if addr == "" || c.cfg.Token == "" {
		return nil, false, fmt.Errorf("vault not configured")
	}
	url := fmt.Sprintf("%s/v1/%s/data/%s", addr, c.cfg.Mount, path)
	data, ok, err := c.vaultGet(ctx, url)
	if err == nil && ok {
		return data, true, nil
	}
	if err != nil && !strings.Contains(err.Error(), "secret not found") {
		return nil, false, err
	}
	// Fall back to KV v1 layout.
	urlV1 := fmt.Sprintf("%s/v1/%s/%s", addr, c.cfg.Mount, path)
	return c.vaultGet(ctx, urlV1)
}

func (c *vaultClient) vaultGet(ctx context.Context, url string) (map[string]interface{}, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("X-Vault-Token", c.cfg.Token)
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, false, fmt.Errorf("secret not found")
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, false, fmt.Errorf("vault error: %s: %s", resp.Status, string(body))
	}
	var parsed vaultResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, false, err
	}
	return parsed.Data.Data, true, nil
}

func (c *vaultClient) envFallback(path string) map[string]interface{} {
	candidates := []string{
		"SECRETS_" + envName(path),
		envName(path),
	}
	for _, cand := range candidates {
		if v := os.Getenv(cand); v != "" {
			return map[string]interface{}{path: v}
		}
	}
	return nil
}

func envName(s string) string {
	s = strings.ToUpper(s)
	s = strings.ReplaceAll(s, "/", "_")
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, ".", "_")
	s = strings.ReplaceAll(s, " ", "_")
	return s
}
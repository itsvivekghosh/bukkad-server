#!/bin/bash
# Vault Client Library for Go Services

# This script creates a Vault client library that services can use
# to fetch secrets from Vault at startup

cat > /tmp/vault_client.go << 'EOF'
package vault

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/hashicorp/vault/api"
)

type Client struct {
	client *api.Client
}

func NewClient() (*Client, error) {
	addr := os.Getenv("VAULT_ADDR")
	if addr == "" {
		addr = "http://vault:8200"
	}

	token := os.Getenv("VAULT_TOKEN")
	if token == "" {
		// Try to read from file
		if data, err := os.ReadFile("/vault/token"); err == nil {
			token = string(data)
		}
	}

	config := api.DefaultConfig()
	config.Address = addr

	client, err := api.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Vault client: %w", err)
	}

	if token != "" {
		client.SetToken(token)
	}

	return &Client{client: client}, nil
}

// GetSecret retrieves a secret from Vault KV v2
func (c *Client) GetSecret(ctx context.Context, path string) (map[string]interface{}, error) {
	secret, err := c.client.KVv2("secret").Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to read secret %s: %w", path, err)
	}
	return secret.Data, nil
}

// GetDatabaseCredentials retrieves dynamic database credentials
func (c *Client) GetDatabaseCredentials(ctx context.Context, role string) (map[string]interface{}, error) {
	secret, err := c.client.Logical().Read(fmt.Sprintf("database/creds/%s", role))
	if err != nil {
		return nil, fmt.Errorf("failed to get database credentials: %w", err)
	}
	if secret == nil {
		return nil, fmt.Errorf("no credentials found for role %s", role)
	}
	return secret.Data, nil
}

// GetSecretWithRetry retrieves a secret with retry logic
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
			// Exponential backoff
		}
	}
	return nil, fmt.Errorf("failed after %d retries: %w", maxRetries, lastErr)
}

// WatchSecret watches a secret for changes
func (c *Client) WatchSecret(ctx context.Context, path string, callback func(map[string]interface{})) error {
	// Simple polling-based watch (for production, use Vault's watch API)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	var lastData map[string]interface{}
	for {
		select {
		case <-ctx.Done():
			return ctx.Done()
		case <-ticker.C:
			data, err := c.GetSecret(ctx, path)
			if err != nil {
				continue
			}
			if lastData == nil || !mapsEqual(lastData, data) {
				lastData = data
				callback(data)
			}
		}
	}
}

func mapsEqual(a, b map[string]interface{}) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
EOF

echo "Vault client library created at /tmp/vault_client.go"
echo "Copy to your service's internal/vault/ directory"
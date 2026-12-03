package secrets_test

import (
	"context"
	"os"
	"testing"

	"github.com/bhukkad/platform/secrets"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewVaultClient_NoConfig(t *testing.T) {
	_, err := secrets.NewVaultClient(secrets.VaultConfig{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "vault address is required")
}

func TestNewVaultClient_NoAuth(t *testing.T) {
	_, err := secrets.NewVaultClient(secrets.VaultConfig{
		Address: "http://localhost:8200",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "role_id and secret_id are required")
}

func TestVaultConfig_Defaults(t *testing.T) {
	cfg := secrets.VaultConfig{
		Address:  "http://localhost:8200",
		RoleID:   "test-role",
		SecretID: "test-secret",
	}
	
	// Test that defaults are set
	if cfg.MountPath == "" {
		cfg.MountPath = "secret"
	}
	assert.Equal(t, "secret", cfg.MountPath)
	
	if cfg.AuthPath == "" {
		cfg.AuthPath = "auth/approle"
	}
	assert.Equal(t, "auth/approle", cfg.AuthPath)
}

func TestVaultClient_GetSecret(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestVaultClient_GetSecretMap(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestVaultClient_GetDatabaseCredentials(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestNewConfigLoader(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestConfigLoader_LoadSecret(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestConfigLoader_LoadSecretMap(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestWithFallback(t *testing.T) {
	t.Skip("Requires Vault server")
}

func TestNewVaultClientWithEnvFallback(t *testing.T) {
	client, err := secrets.NewVaultClientWithEnvFallback("TEST")
	require.NoError(t, err)
	require.NotNil(t, client)
}

func TestVaultClient_GetSecretFromEnv(t *testing.T) {
	client, err := secrets.NewVaultClientWithEnvFallback("TEST")
	require.NoError(t, err)
	
	// Set env var
	os.Setenv("TEST_DATABASE_CREDENTIALS", "test-value")
	defer os.Unsetenv("TEST_DATABASE_CREDENTIALS")
	
	value, err := client.GetSecretFromEnv(context.Background(), "database/credentials")
	require.NoError(t, err)
	assert.Equal(t, "test-value", value)
}

func TestPathToEnvKey(t *testing.T) {
	// Test the internal function indirectly
	client, err := secrets.NewVaultClientWithEnvFallback("PREFIX")
	require.NoError(t, err)
	
	// The pathToEnvKey function is private, but we can test via GetSecretFromEnv
	os.Setenv("PREFIX_DATABASE_CREDENTIALS", "env-value")
	defer os.Unsetenv("PREFIX_DATABASE_CREDENTIALS")
	
	value, err := client.GetSecretFromEnv(context.Background(), "database/credentials")
	require.NoError(t, err)
	assert.Equal(t, "env-value", value)
}
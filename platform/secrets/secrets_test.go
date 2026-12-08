package secrets

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestEnvSecretsBackend(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	backend := NewEnvSecretsBackend("TEST_", logger)

	// Set test env vars
	os.Setenv("TEST_SECRET_KEY", "secret-value")
	os.Setenv("TEST_ANOTHER_KEY", "another-value")
	defer os.Unsetenv("TEST_SECRET_KEY")
	defer os.Unsetenv("TEST_ANOTHER_KEY")

	// Test GetSecret - uses the key as-is (with underscore)
	value, err := backend.GetSecret(context.Background(), "secret_key")
	require.NoError(t, err)
	assert.Equal(t, "secret-value", value)

	// Test GetSecretMap - keys are converted from env format (underscores become slashes)
	secrets, err := backend.GetSecretMap(context.Background(), "")
	require.NoError(t, err)
	// Keys are converted: TEST_SECRET_KEY -> secret/key
	assert.Contains(t, secrets, "secret/key")
	assert.Contains(t, secrets, "another/key")

	// Test ListSecrets
	keys, err := backend.ListSecrets(context.Background(), "")
	require.NoError(t, err)
	assert.Contains(t, keys, "secret/key")

	// Test SetSecret (should fail)
	err = backend.SetSecret(context.Background(), "new_key", "new_value")
	assert.Error(t, err)

	// Test DeleteSecret (should fail)
	err = backend.DeleteSecret(context.Background(), "secret_key")
	assert.Error(t, err)
}

func TestFileSecretsBackend(t *testing.T) {
	logger, _ := zap.NewDevelopment()

	// Create temp file
	tmpFile := t.TempDir() + "/secrets.txt"
	content := "KEY1=value1\nKEY2=value2\n# Comment\nKEY3=value3\n"
	err := os.WriteFile(tmpFile, []byte(content), 0600)
	require.NoError(t, err)

	backend, err := NewFileSecretsBackend(tmpFile, logger)
	require.NoError(t, err)

	// Test GetSecret
	value, err := backend.GetSecret(context.Background(), "KEY1")
	require.NoError(t, err)
	assert.Equal(t, "value1", value)

	// Test GetSecretMap
	secrets, err := backend.GetSecretMap(context.Background(), "")
	require.NoError(t, err)
	assert.Len(t, secrets, 3)

	// Test SetSecret
	err = backend.SetSecret(context.Background(), "NEW_KEY", "new_value")
	require.NoError(t, err)

	value, err = backend.GetSecret(context.Background(), "NEW_KEY")
	require.NoError(t, err)
	assert.Equal(t, "new_value", value)

	// Test DeleteSecret
	err = backend.DeleteSecret(context.Background(), "KEY1")
	require.NoError(t, err)

	_, err = backend.GetSecret(context.Background(), "KEY1")
	assert.Error(t, err)

	// Test ListSecrets
	keys, err := backend.ListSecrets(context.Background(), "")
	require.NoError(t, err)
	assert.Contains(t, keys, "NEW_KEY")
	assert.NotContains(t, keys, "KEY1")
}

func TestSecretsManager(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	manager := NewSecretsManager(logger)

	// Register backends
	envBackend := NewEnvSecretsBackend("MGR_TEST_", logger)
	fileBackend := &mockBackend{name: "file"}

	manager.RegisterBackend("env", envBackend)
	manager.RegisterBackend("file", fileBackend)

	// Set default
	err := manager.SetDefaultBackend("env")
	require.NoError(t, err)

	// Test GetSecret
	os.Setenv("MGR_TEST_KEY", "manager-value")
	defer os.Unsetenv("MGR_TEST_KEY")

	value, err := manager.GetSecret(context.Background(), "key")
	require.NoError(t, err)
	assert.Equal(t, "manager-value", value)

	// Test GetSecretFromBackend
	value, err = manager.GetSecretFromBackend(context.Background(), "file", "key")
	require.NoError(t, err)
	assert.Equal(t, "mock-value", value)

	// Test GetSecretMap
	secrets, err := manager.GetSecretMap(context.Background(), "")
	require.NoError(t, err)
	assert.NotEmpty(t, secrets)

	// Test SetSecret - use file backend since env is read-only
	require.NoError(t, manager.SetDefaultBackend("file"))
	err = manager.SetSecret(context.Background(), "new_key", "new_value")
	require.NoError(t, err)

	// Test DeleteSecret
	err = manager.DeleteSecret(context.Background(), "key")
	require.NoError(t, err)

	// Test Close
	err = manager.Close()
	require.NoError(t, err)
}

func TestCachedSecret(t *testing.T) {
	cached := &cachedSecret{
		value:     "test",
		expiresAt: time.Now().Add(time.Minute),
	}

	assert.True(t, time.Now().Before(cached.expiresAt))
	assert.Equal(t, "test", cached.value)

	expired := &cachedSecret{
		value:     "expired",
		expiresAt: time.Now().Add(-time.Minute),
	}

	assert.False(t, time.Now().Before(expired.expiresAt))
}

type mockBackend struct {
	name string
}

func (m *mockBackend) BackendType() string {
	return "mock"
}

func (m *mockBackend) GetSecret(ctx context.Context, key string) (string, error) {
	return "mock-value", nil
}

func (m *mockBackend) GetSecretMap(ctx context.Context, prefix string) (map[string]string, error) {
	return map[string]string{"mock_key": "mock-value"}, nil
}

func (m *mockBackend) SetSecret(ctx context.Context, key, value string) error {
	return nil
}

func (m *mockBackend) DeleteSecret(ctx context.Context, key string) error {
	return nil
}

func (m *mockBackend) ListSecrets(ctx context.Context, prefix string) ([]string, error) {
	return []string{"mock_key"}, nil
}

func (m *mockBackend) Close() error {
	return nil
}

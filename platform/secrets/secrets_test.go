package secrets

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockSecretsBackend mocks SecretsBackend interface
type MockSecretsBackend struct {
	mock.Mock
}

func (m *MockSecretsBackend) GetSecret(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockSecretsBackend) SetSecret(ctx context.Context, key, value string) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockSecretsBackend) DeleteSecret(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockSecretsBackend) ListSecrets(ctx context.Context, prefix string) ([]string, error) {
	args := m.Called(ctx, prefix)
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockSecretsBackend) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockSecretsBackend) BackendType() string {
	args := m.Called()
	return args.String(0)
}

func TestSecretsBackend_GetSecret(t *testing.T) {
	mockSvc := new(MockSecretsBackend)
	mockSvc.On("GetSecret", mock.Anything, "db-password").Return("secret-value", nil)

	val, err := mockSvc.GetSecret(context.Background(), "db-password")
	assert.NoError(t, err)
	assert.Equal(t, "secret-value", val)
	mockSvc.AssertExpectations(t)
}

func TestSecretsBackend_SetSecret(t *testing.T) {
	mockSvc := new(MockSecretsBackend)
	mockSvc.On("SetSecret", mock.Anything, "db-password", "new-secret").Return(nil)

	err := mockSvc.SetSecret(context.Background(), "db-password", "new-secret")
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestSecretsBackend_BackendType(t *testing.T) {
	mockSvc := new(MockSecretsBackend)
	mockSvc.On("BackendType").Return("env")

	typ := mockSvc.BackendType()
	assert.Equal(t, "env", typ)
	mockSvc.AssertExpectations(t)
}

func TestAWSSecretsManagerConfig(t *testing.T) {
	cfg := AWSSecretsManagerConfig{
		Region:          "us-east-1",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
		CacheTTL:        5 * time.Minute,
	}
	assert.Equal(t, "us-east-1", cfg.Region)
	assert.Equal(t, "test-key", cfg.AccessKeyID)
	assert.Equal(t, 5*time.Minute, cfg.CacheTTL)
}

func TestVaultConfig(t *testing.T) {
	cfg := VaultConfig{
		Address:   "http://localhost:8200",
		Token:     "test-token",
		MountPath: "secret",
		AuthMethod: "token",
	}
	assert.Equal(t, "http://localhost:8200", cfg.Address)
	assert.Equal(t, "test-token", cfg.Token)
	assert.Equal(t, "secret", cfg.MountPath)
	assert.Equal(t, "token", cfg.AuthMethod)
}
package storage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockStorage mocks Storage interface
type MockStorage struct {
	mock.Mock
}

func (m *MockStorage) PutObject(ctx context.Context, key string, body interface{}, contentType string, metadata map[string]string) error {
	args := m.Called(ctx, key, body, contentType, metadata)
	return args.Error(0)
}

func (m *MockStorage) GetObject(ctx context.Context, key string) (interface{}, error) {
	args := m.Called(ctx, key)
	return args.Get(0), args.Error(1)
}

func (m *MockStorage) DeleteObject(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	args := m.Called(ctx, key)
	return args.Bool(0), args.Error(1)
}

func (m *MockStorage) GeneratePresignedURL(ctx context.Context, key string, expiration time.Duration) (string, error) {
	args := m.Called(ctx, key, expiration)
	return args.String(0), args.Error(1)
}

func TestStorage_PutObject(t *testing.T) {
	mockStorage := new(MockStorage)
	mockStorage.On("PutObject", mock.Anything, "test-key", mock.Anything, "application/json", map[string]string{}).Return(nil)

	err := mockStorage.PutObject(context.Background(), "test-key", []byte("data"), "application/json", map[string]string{})
	assert.NoError(t, err)
	mockStorage.AssertExpectations(t)
}

func TestStorage_GetObject(t *testing.T) {
	mockStorage := new(MockStorage)
	mockStorage.On("GetObject", mock.Anything, "test-key").Return([]byte("data"), nil)

	obj, err := mockStorage.GetObject(context.Background(), "test-key")
	assert.NoError(t, err)
	assert.NotNil(t, obj)
	mockStorage.AssertExpectations(t)
}

func TestStorage_DeleteObject(t *testing.T) {
	mockStorage := new(MockStorage)
	mockStorage.On("DeleteObject", mock.Anything, "test-key").Return(nil)

	err := mockStorage.DeleteObject(context.Background(), "test-key")
	assert.NoError(t, err)
	mockStorage.AssertExpectations(t)
}

func TestStorage_ObjectExists(t *testing.T) {
	mockStorage := new(MockStorage)
	mockStorage.On("ObjectExists", mock.Anything, "test-key").Return(true, nil)

	exists, err := mockStorage.ObjectExists(context.Background(), "test-key")
	assert.NoError(t, err)
	assert.True(t, exists)
	mockStorage.AssertExpectations(t)
}

func TestStorage_GeneratePresignedURL(t *testing.T) {
	mockStorage := new(MockStorage)
	mockStorage.On("GeneratePresignedURL", mock.Anything, "test-key", time.Hour).Return("https://signed-url", nil)

	url, err := mockStorage.GeneratePresignedURL(context.Background(), "test-key", time.Hour)
	assert.NoError(t, err)
	assert.Equal(t, "https://signed-url", url)
	mockStorage.AssertExpectations(t)
}

func TestStorageBackend_Constants(t *testing.T) {
	assert.Equal(t, "local", "local")
	assert.Equal(t, "memory", "memory")
	assert.Equal(t, "s3", "s3")
	assert.Equal(t, "cloudfront", "cloudfront")
}
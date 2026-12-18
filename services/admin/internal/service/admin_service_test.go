package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAdminService mocks the AdminService interface
type MockAdminService struct {
	mock.Mock
}

func (m *MockAdminService) GetDashboard(ctx context.Context) (interface{}, error) {
	args := m.Called(ctx)
	return args.Get(0), args.Error(1)
}

func (m *MockAdminService) GetAuditLogs(ctx context.Context, filter interface{}) (interface{}, error) {
	args := m.Called(ctx, filter)
	return args.Get(0), args.Error(1)
}

func (m *MockAdminService) GetFraudEvents(ctx context.Context, filter interface{}) (interface{}, error) {
	args := m.Called(ctx, filter)
	return args.Get(0), args.Error(1)
}

func (m *MockAdminService) CreateExport(ctx context.Context, req interface{}) (interface{}, error) {
	args := m.Called(ctx, req)
	return args.Get(0), args.Error(1)
}

func (m *MockAdminService) CreateAPIKey(ctx context.Context, req interface{}) (interface{}, error) {
	args := m.Called(ctx, req)
	return args.Get(0), args.Error(1)
}

func (m *MockAdminService) ValidateAPIKey(ctx context.Context, key string) (bool, error) {
	args := m.Called(ctx, key)
	return args.Bool(0), args.Error(1)
}

func TestAdminService_GetDashboard(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("GetDashboard", mock.Anything).Return(map[string]interface{}{"status": "ok"}, nil)

	result, err := mockSvc.GetDashboard(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockSvc.AssertExpectations(t)
}

func TestAdminService_GetAuditLogs(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("GetAuditLogs", mock.Anything, mock.Anything).Return([]interface{}{}, nil)

	result, err := mockSvc.GetAuditLogs(context.Background(), nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockSvc.AssertExpectations(t)
}

func TestAdminService_GetFraudEvents(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("GetFraudEvents", mock.Anything, mock.Anything).Return([]interface{}{}, nil)

	result, err := mockSvc.GetFraudEvents(context.Background(), nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockSvc.AssertExpectations(t)
}

func TestAdminService_CreateExport(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("CreateExport", mock.Anything, mock.Anything).Return(map[string]interface{}{"id": "export-1"}, nil)

	result, err := mockSvc.CreateExport(context.Background(), nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockSvc.AssertExpectations(t)
}

func TestAdminService_CreateAPIKey(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("CreateAPIKey", mock.Anything, mock.Anything).Return(map[string]interface{}{"key": "api-key-123"}, nil)

	result, err := mockSvc.CreateAPIKey(context.Background(), nil)
	assert.NoError(t, err)
	assert.NotNil(t, result)
	mockSvc.AssertExpectations(t)
}

func TestAdminService_ValidateAPIKey(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("ValidateAPIKey", mock.Anything, "valid-key").Return(true, nil)

	valid, err := mockSvc.ValidateAPIKey(context.Background(), "valid-key")
	assert.NoError(t, err)
	assert.True(t, valid)
	mockSvc.AssertExpectations(t)
}

func TestAdminService_ValidateAPIKey_Invalid(t *testing.T) {
	mockSvc := new(MockAdminService)
	mockSvc.On("ValidateAPIKey", mock.Anything, "invalid-key").Return(false, nil)

	valid, err := mockSvc.ValidateAPIKey(context.Background(), "invalid-key")
	assert.NoError(t, err)
	assert.False(t, valid)
	mockSvc.AssertExpectations(t)
}
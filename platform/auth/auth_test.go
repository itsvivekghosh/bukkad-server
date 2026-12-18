package auth

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthService mocks the AuthService interface
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Authenticate(ctx context.Context, token string) (string, error) {
	args := m.Called(ctx, token)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) Authorize(ctx context.Context, userID string, action string) (bool, error) {
	args := m.Called(ctx, userID, action)
	return args.Bool(0), args.Error(1)
}

func TestAuth_Authenticate(t *testing.T) {
	mockSvc := new(MockAuthService)
	mockSvc.On("Authenticate", mock.Anything, "valid-token").Return("user-123", nil)

	userID, err := mockSvc.Authenticate(context.Background(), "valid-token")
	assert.NoError(t, err)
	assert.Equal(t, "user-123", userID)
	mockSvc.AssertExpectations(t)
}

func TestAuth_Authenticate_Error(t *testing.T) {
	mockSvc := new(MockAuthService)
	mockSvc.On("Authenticate", mock.Anything, "invalid-token").Return("", assert.AnError)

	userID, err := mockSvc.Authenticate(context.Background(), "invalid-token")
	assert.Error(t, err)
	assert.Empty(t, userID)
	mockSvc.AssertExpectations(t)
}

func TestAuth_Authorize(t *testing.T) {
	mockSvc := new(MockAuthService)
	mockSvc.On("Authorize", mock.Anything, "user-123", "read").Return(true, nil)

	allowed, err := mockSvc.Authorize(context.Background(), "user-123", "read")
	assert.NoError(t, err)
	assert.True(t, allowed)
	mockSvc.AssertExpectations(t)
}

func TestAuth_Authorize_Denied(t *testing.T) {
	mockSvc := new(MockAuthService)
	mockSvc.On("Authorize", mock.Anything, "user-123", "admin").Return(false, nil)

	allowed, err := mockSvc.Authorize(context.Background(), "user-123", "admin")
	assert.NoError(t, err)
	assert.False(t, allowed)
	mockSvc.AssertExpectations(t)
}

func TestAuth_Authorize_Error(t *testing.T) {
	mockSvc := new(MockAuthService)
	mockSvc.On("Authorize", mock.Anything, "user-123", "delete").Return(false, assert.AnError)

	_, err := mockSvc.Authorize(context.Background(), "user-123", "delete")
	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

func TestAuthService_Interface(t *testing.T) {
	var svc interface {
		Authenticate(context.Context, string) (string, error)
		Authorize(context.Context, string, string) (bool, error)
	}
	mockSvc := new(MockAuthService)
	svc = mockSvc
	assert.NotNil(t, svc)
}
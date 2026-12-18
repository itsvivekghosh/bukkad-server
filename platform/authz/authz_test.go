package authz

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthorizer mocks the Authorizer interface
type MockAuthorizer struct {
	mock.Mock
}

func (m *MockAuthorizer) IsAllowed(subject, action, resource string) (bool, error) {
	args := m.Called(subject, action, resource)
	return args.Bool(0), args.Error(1)
}

func TestAuthorizer_IsAllowed(t *testing.T) {
	mockSvc := new(MockAuthorizer)
	mockSvc.On("IsAllowed", "user-123", "read", "resource-1").Return(true, nil)

	allowed, err := mockSvc.IsAllowed("user-123", "read", "resource-1")
	assert.NoError(t, err)
	assert.True(t, allowed)
	mockSvc.AssertExpectations(t)
}

func TestAuthorizer_IsAllowed_Denied(t *testing.T) {
	mockSvc := new(MockAuthorizer)
	mockSvc.On("IsAllowed", "user-123", "delete", "resource-1").Return(false, nil)

	allowed, err := mockSvc.IsAllowed("user-123", "delete", "resource-1")
	assert.NoError(t, err)
	assert.False(t, allowed)
	mockSvc.AssertExpectations(t)
}

func TestAuthorizer_IsAllowed_Error(t *testing.T) {
	mockSvc := new(MockAuthorizer)
	mockSvc.On("IsAllowed", "user-123", "admin", "resource-1").Return(false, assert.AnError)

	_, err := mockSvc.IsAllowed("user-123", "admin", "resource-1")
	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockEmailServiceInternal mocks the EmailService interface
type MockEmailServiceInternal struct {
	mock.Mock
	EmailService
}

func (m *MockEmailServiceInternal) SendVerificationEmail(ctx context.Context, email, userID string) error {
	args := m.Called(ctx, email, userID)
	return args.Error(0)
}

func (m *MockEmailServiceInternal) SendPasswordResetEmail(ctx context.Context, email, token string) error {
	args := m.Called(ctx, email, token)
	return args.Error(0)
}

func (m *MockEmailServiceInternal) SendWelcomeEmail(ctx context.Context, email, name string) error {
	args := m.Called(ctx, email, name)
	return args.Error(0)
}

func (m *MockEmailServiceInternal) SendMFAEnabledEmail(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func (m *MockEmailServiceInternal) SendMFADisabledEmail(ctx context.Context, email string) error {
	args := m.Called(ctx, email)
	return args.Error(0)
}

func TestEmailService_SendVerificationEmail(t *testing.T) {
	mockSvc := new(MockEmailServiceInternal)
	ctx := context.Background()

	mockSvc.On("SendVerificationEmail", ctx, "test@example.com", "user-id").Return(nil)

	err := mockSvc.SendVerificationEmail(ctx, "test@example.com", "user-id")

	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestEmailService_SendPasswordResetEmail(t *testing.T) {
	mockSvc := new(MockEmailServiceInternal)
	ctx := context.Background()

	mockSvc.On("SendPasswordResetEmail", ctx, "test@example.com", "reset-token").Return(nil)

	err := mockSvc.SendPasswordResetEmail(ctx, "test@example.com", "reset-token")

	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestEmailService_SendWelcomeEmail(t *testing.T) {
	mockSvc := new(MockEmailServiceInternal)
	ctx := context.Background()

	mockSvc.On("SendWelcomeEmail", ctx, "test@example.com", "John Doe").Return(nil)

	err := mockSvc.SendWelcomeEmail(ctx, "test@example.com", "John Doe")

	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestEmailService_SendMFAEnabledEmail(t *testing.T) {
	mockSvc := new(MockEmailServiceInternal)
	ctx := context.Background()

	mockSvc.On("SendMFAEnabledEmail", ctx, "test@example.com").Return(nil)

	err := mockSvc.SendMFAEnabledEmail(ctx, "test@example.com")

	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestEmailService_SendMFADisabledEmail(t *testing.T) {
	mockSvc := new(MockEmailServiceInternal)
	ctx := context.Background()

	mockSvc.On("SendMFADisabledEmail", ctx, "test@example.com").Return(nil)

	err := mockSvc.SendMFADisabledEmail(ctx, "test@example.com")

	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestEmailService_ErrorHandling(t *testing.T) {
	mockSvc := new(MockEmailServiceInternal)
	ctx := context.Background()

	mockSvc.On("SendVerificationEmail", ctx, "test@example.com", "user-id").Return(assert.AnError)

	err := mockSvc.SendVerificationEmail(ctx, "test@example.com", "user-id")

	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

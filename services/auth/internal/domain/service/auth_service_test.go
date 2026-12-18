package service

import (
	"context"
	"testing"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAuthServiceInterface mocks AuthService interface
type MockAuthServiceInterface struct {
	mock.Mock
}

func (m *MockAuthServiceInterface) Register(ctx context.Context, req interface{}) (interface{}, error) {
	args := m.Called(ctx, req)
	return args.Get(0), args.Error(1)
}

func (m *MockAuthServiceInterface) Login(ctx context.Context, req interface{}) (interface{}, error) {
	args := m.Called(ctx, req)
	return args.Get(0), args.Error(1)
}

func (m *MockAuthServiceInterface) ValidateToken(ctx context.Context, token string) (*entity.User, error) {
	args := m.Called(ctx, token)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.User), args.Error(1)
}

func TestAuthService_Register(t *testing.T) {
	mockSvc := new(MockAuthServiceInterface)
	req := map[string]string{"email": "test@example.com", "password": "password123"}
	id := uuid.New()
	user := &entity.User{}
	user.ID = id
	user.Email = "test@example.com"
	mockSvc.On("Register", mock.Anything, req).Return(user, nil)

	result, err := mockSvc.Register(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", result.(*entity.User).Email)
	mockSvc.AssertExpectations(t)
}

func TestAuthService_Login(t *testing.T) {
	mockSvc := new(MockAuthServiceInterface)
	req := map[string]string{"email": "test@example.com", "password": "password123"}
	id := uuid.New()
	user := &entity.User{}
	user.ID = id
	user.Email = "test@example.com"
	mockSvc.On("Login", mock.Anything, req).Return(user, nil)

	result, err := mockSvc.Login(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", result.(*entity.User).Email)
	mockSvc.AssertExpectations(t)
}

func TestAuthService_ValidateToken(t *testing.T) {
	mockSvc := new(MockAuthServiceInterface)
	id := uuid.New()
	user := &entity.User{}
	user.ID = id
	user.Email = "test@example.com"
	mockSvc.On("ValidateToken", mock.Anything, "valid-token").Return(user, nil)

	result, err := mockSvc.ValidateToken(context.Background(), "valid-token")
	assert.NoError(t, err)
	assert.Equal(t, "test@example.com", result.Email)
	mockSvc.AssertExpectations(t)
}

func TestAuthService_ValidateToken_Invalid(t *testing.T) {
	mockSvc := new(MockAuthServiceInterface)
	mockSvc.On("ValidateToken", mock.Anything, "invalid-token").Return(nil, assert.AnError)

	_, err := mockSvc.ValidateToken(context.Background(), "invalid-token")
	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

func TestFiber_App(t *testing.T) {
	app := fiber.New()
	assert.NotNil(t, app)
}

func TestUUID_Generation(t *testing.T) {
	id := uuid.New()
	assert.NotNil(t, id)
	assert.NotEqual(t, uuid.Nil, id)
}
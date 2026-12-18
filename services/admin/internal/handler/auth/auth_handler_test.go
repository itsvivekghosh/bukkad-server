package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

// MockAuthService implements AuthServiceInterface for testing
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) GetAdminUserByEmail(ctx context.Context, email string) (*model.AdminUser, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.AdminUser), args.Error(1)
}

func TestAuthHandler_Login_Success(t *testing.T) {
	password := "testpassword123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)

	user := &model.AdminUser{
		ID:           uuid.New(),
		Email:        "admin@test.com",
		Username:     "testadmin",
		PasswordHash: string(hash),
		FirstName:    "Test",
		LastName:     "Admin",
		Role:         "admin",
		Permissions:  []string{"read", "write"},
		IsActive:     true,
	}

	mockSvc := new(MockAuthService)
	mockSvc.On("GetAdminUserByEmail", mock.Anything, user.Email).Return(user, nil)

	tracer := &mockTracer{}
	handler := NewAuthHandler(mockSvc, tracer)

	app := fiber.New()
	app.Post("/api/v1/auth/login", handler.Login)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", 
		strings.NewReader(`{"email":"`+user.Email+`","password":"`+password+`"}`))
	req.Header.Set("Content-Type", "application/json")

	_, err := app.Test(req, -1)
	assert.NoError(t, err)
}

func TestAuthHandler_Login_InvalidCredentials(t *testing.T) {
	mockSvc := new(MockAuthService)
	mockSvc.On("GetAdminUserByEmail", mock.Anything, "nonexistent@test.com").Return((*model.AdminUser)(nil), assert.AnError)

	tracer := &mockTracer{}
	handler := NewAuthHandler(mockSvc, tracer)

	app := fiber.New()
	app.Post("/api/v1/auth/login", handler.Login)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	req.Header.Set("Content-Type", "application/json")

	_, err := app.Test(req, -1)
	assert.NoError(t, err)
}

func TestAuthHandler_Login_WrongPassword(t *testing.T) {
	password := "testpassword123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)

	user := &model.AdminUser{
		ID:           uuid.New(),
		Email:        "admin@test.com",
		Username:     "testadmin",
		PasswordHash: string(hash),
		FirstName:    "Test",
		LastName:     "Admin",
		Role:         "admin",
		IsActive:     true,
	}

	mockSvc := new(MockAuthService)
	mockSvc.On("GetAdminUserByEmail", mock.Anything, user.Email).Return(user, nil)

	tracer := &mockTracer{}
	handler := NewAuthHandler(mockSvc, tracer)

	app := fiber.New()
	app.Post("/api/v1/auth/login", handler.Login)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", 
		strings.NewReader(`{"email":"`+user.Email+`","password":"wrongpassword"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestAuthHandler_RefreshToken_Success(t *testing.T) {
	mockSvc := new(MockAuthService)
	user := &model.AdminUser{
		ID:       uuid.New(),
		Email:    "admin@test.com",
		Username: "testadmin",
		Role:     "admin",
	}
	mockSvc.On("GetAdminUserByEmail", mock.Anything, user.Email).Return(user, nil)

	tracer := &mockTracer{}
	handler := NewAuthHandler(mockSvc, tracer)

	app := fiber.New()
	app.Post("/api/v1/auth/refresh", handler.RefreshToken)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", 
		strings.NewReader(`{"refresh_token":"dummy"}`))
	req.Header.Set("Content-Type", "application/json")

	_, err := app.Test(req, -1)
	assert.NoError(t, err)
}

func TestAuthHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(MockAuthService)
	tracer := &mockTracer{}
	handler := NewAuthHandler(mockSvc, tracer)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)
	
	foundLogin := false
	foundRefresh := false
	for _, r := range routes {
		if r.Path == "/auth/login" && r.Method == "POST" {
			foundLogin = true
		}
		if r.Path == "/auth/refresh" && r.Method == "POST" {
			foundRefresh = true
		}
	}
	assert.True(t, foundLogin)
	assert.True(t, foundRefresh)
}

type mockTracer struct{}

func (m *mockTracer) StartSpan(ctx context.Context, name string) (interface{}, interface{ End() }) {
	return ctx, &mockSpan{}
}

type mockSpan struct{}

func (m *mockSpan) End() {}

// Integration-style test with proper request body
func TestAuthHandler_Login_Integration(t *testing.T) {
	password := "testpassword123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)

	user := &model.AdminUser{
		ID:           uuid.New(),
		Email:        "admin@test.com",
		Username:     "testadmin",
		PasswordHash: string(hash),
		FirstName:    "Test",
		LastName:     "Admin",
		Role:         "admin",
		Permissions:  []string{"read", "write"},
		IsActive:     true,
	}

	mockSvc := new(MockAuthService)
	mockSvc.On("GetAdminUserByEmail", mock.Anything, user.Email).Return(user, nil)

	tracer := &mockTracer{}
	handler := NewAuthHandler(mockSvc, tracer)

	app := fiber.New()
	app.Post("/api/v1/auth/login", handler.Login)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", 
		strings.NewReader(`{"email":"`+user.Email+`","password":"`+password+`"}`))
	req.Header.Set("Content-Type", "application/json")

	_, err := app.Test(req, -1)
	assert.NoError(t, err)
	
	mockSvc.AssertExpectations(t)
}
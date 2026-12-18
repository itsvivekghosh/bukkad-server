package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/identity/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockJWTServiceForKeyRotationHandler struct {
	refreshJWTKeysFunc func(ctx context.Context) error
	getJWTKeyStatusFunc func(ctx context.Context) (*model.JWTKeyStatus, error)
}

func (m *mockJWTServiceForKeyRotationHandler) RefreshJWTKeys(ctx context.Context) error {
	if m.refreshJWTKeysFunc != nil {
		return m.refreshJWTKeysFunc(ctx)
	}
	return nil
}

func (m *mockJWTServiceForKeyRotationHandler) GetJWTKeyStatus(ctx context.Context) (*model.JWTKeyStatus, error) {
	if m.getJWTKeyStatusFunc != nil {
		return m.getJWTKeyStatusFunc(ctx)
	}
	return nil, nil
}

func (m *mockJWTServiceForKeyRotationHandler) GetPublicKey(ctx context.Context) (string, error) { return "", nil }
func (m *mockJWTServiceForKeyRotationHandler) RotateKeys(ctx context.Context) error { return nil }
func (m *mockJWTServiceForKeyRotationHandler) GetJWKS(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *mockJWTServiceForKeyRotationHandler) GenerateToken(ctx context.Context, claims jwt.Claims) (string, error) { return "", nil }
func (m *mockJWTServiceForKeyRotationHandler) ValidateToken(ctx context.Context, tokenString string) (*jwt.Token, error) { return nil, nil }

func setupKeyRotationHandlerTest(t *testing.T) (*KeyRotationHandler, *fiber.App, *mockJWTServiceForKeyRotationHandler) {
	mockJWT := &mockJWTServiceForKeyRotationHandler{}
	handler := NewKeyRotationHandler(mockJWT)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	admin := app.Group("/admin/jwt")
	admin.Post("/refresh", handler.RefreshKeys)
	admin.Get("/status", handler.GetKeyStatus)

	return handler, app, mockJWT
}

func TestKeyRotationHandler_RefreshKeys(t *testing.T) {
	_, app, mockJWT := setupKeyRotationHandlerTest(t)

	mockJWT.refreshJWTKeysFunc = func(ctx context.Context) error {
		return nil
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/jwt/refresh", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "JWT keys rotated", result["message"])
	assert.Equal(t, "bhukkad-identity-key-1", result["kid"])
}

func TestKeyRotationHandler_RefreshKeys_Error(t *testing.T) {
	_, app, mockJWT := setupKeyRotationHandlerTest(t)

	mockJWT.refreshJWTKeysFunc = func(ctx context.Context) error {
		return assert.AnError
	}

	req := httptest.NewRequest(http.MethodPost, "/admin/jwt/refresh", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
}

func TestKeyRotationHandler_GetKeyStatus(t *testing.T) {
	_, app, mockJWT := setupKeyRotationHandlerTest(t)

	mockJWT.getJWTKeyStatusFunc = func(ctx context.Context) (*model.JWTKeyStatus, error) {
		return &model.JWTKeyStatus{
			KID:      "bhukkad-identity-key-1",
			Alg:      "RS256",
			Active:   true,
			Rotation: "manual",
		}, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/jwt/status", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result model.JWTKeyStatus
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "bhukkad-identity-key-1", result.KID)
	assert.Equal(t, "RS256", result.Alg)
	assert.True(t, result.Active)
}

func TestKeyRotationHandler_GetKeyStatus_Error(t *testing.T) {
	_, app, mockJWT := setupKeyRotationHandlerTest(t)

	mockJWT.getJWTKeyStatusFunc = func(ctx context.Context) (*model.JWTKeyStatus, error) {
		return nil, assert.AnError
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/jwt/status", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
}

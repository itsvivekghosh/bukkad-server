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

type mockJWTServiceForJwksHandler struct {
	getJWKSFunc func(ctx context.Context) (map[string]interface{}, error)
}

func (m *mockJWTServiceForJwksHandler) GetJWKS(ctx context.Context) (map[string]interface{}, error) {
	if m.getJWKSFunc != nil {
		return m.getJWKSFunc(ctx)
	}
	return nil, nil
}

func (m *mockJWTServiceForJwksHandler) RefreshJWTKeys(ctx context.Context) error { return nil }
func (m *mockJWTServiceForJwksHandler) GetJWTKeyStatus(ctx context.Context) (*model.JWTKeyStatus, error) { return nil, nil }
func (m *mockJWTServiceForJwksHandler) GetPublicKey(ctx context.Context) (string, error) { return "", nil }
func (m *mockJWTServiceForJwksHandler) RotateKeys(ctx context.Context) error { return nil }
func (m *mockJWTServiceForJwksHandler) GenerateToken(ctx context.Context, claims jwt.Claims) (string, error) { return "", nil }
func (m *mockJWTServiceForJwksHandler) ValidateToken(ctx context.Context, tokenString string) (*jwt.Token, error) { return nil, nil }

func setupJwksHandlerTest(t *testing.T) (*JwksHandler, *fiber.App, *mockJWTServiceForJwksHandler) {
	mockJWT := &mockJWTServiceForJwksHandler{}
	handler := NewJwksHandler(mockJWT)

	app := fiber.New()
	app.Get("/.well-known/jwks.json", handler.GetJWKS)
	app.Get("/well-known/jwks.json", handler.GetJWKS)
	app.Get("/api/v1/.well-known/jwks.json", handler.GetJWKS)

	return handler, app, mockJWT
}

func TestJwksHandler_GetJWKS(t *testing.T) {
	_, app, mockJWT := setupJwksHandlerTest(t)

	jwks := map[string]interface{}{
		"keys": []map[string]interface{}{
			{"kty": "RSA", "kid": "bhukkad-identity-key-1", "alg": "RS256"},
		},
	}

	mockJWT.getJWKSFunc = func(ctx context.Context) (map[string]interface{}, error) {
		return jwks, nil
	}

	for _, path := range []string{"/.well-known/jwks.json", "/well-known/jwks.json", "/api/v1/.well-known/jwks.json"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		res, err := app.Test(req, -1)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, res.StatusCode)
		assert.Equal(t, "application/json", res.Header.Get("Content-Type"))
		assert.Equal(t, "public, max-age=3600", res.Header.Get("Cache-Control"))

		var result map[string]interface{}
		err = json.NewDecoder(res.Body).Decode(&result)
		require.NoError(t, err)
		// Compare the keys array content (JSON decoding converts []map to []interface{})
		expectedKeys := jwks["keys"].([]map[string]interface{})
		actualKeys := result["keys"].([]interface{})
		require.Len(t, actualKeys, len(expectedKeys))
		for i, expectedKey := range expectedKeys {
			actualKey := actualKeys[i].(map[string]interface{})
			assert.Equal(t, expectedKey["kty"], actualKey["kty"])
			assert.Equal(t, expectedKey["kid"], actualKey["kid"])
			assert.Equal(t, expectedKey["alg"], actualKey["alg"])
		}
	}
}

func TestJwksHandler_GetJWKS_Error(t *testing.T) {
	_, app, mockJWT := setupJwksHandlerTest(t)

	mockJWT.getJWKSFunc = func(ctx context.Context) (map[string]interface{}, error) {
		return nil, assert.AnError
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
}

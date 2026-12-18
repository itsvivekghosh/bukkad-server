package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	gjwt "github.com/golang-jwt/jwt/v5"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustSignedToken(t *testing.T, key *rsa.PrivateKey, roles []string) string {
	t.Helper()
	now := time.Now()
	tok := gjwt.NewWithClaims(gjwt.SigningMethodRS256, gjwt.MapClaims{
		"sub": "11111111-2222-3333-4444-555555555555", "roles": roles,
		"iss": "bhukkad-auth", "aud": "bhukkad-api",
		"exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
	})
	tok.Header["kid"] = "role-test-1"
	signed, err := tok.SignedString(key)
	require.NoError(t, err)
	return signed
}

func TestRequireAnyRoleMiddleware(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]string{{"kty": "RSA", "kid": "role-test-1", "n": n, "e": e}},
		})
	}))
	defer srv.Close()

	orig := JWKSManagerInstance
	defer func() { JWKSManagerInstance = orig }()
	t.Setenv("JWKS_URL", srv.URL)
	JWKSManagerInstance = nil
	require.NotNil(t, ensureJWKSManager())

	app := fiber.New()
	app.Use(AuthMiddleware())
	app.Use(RequireAnyRoleMiddleware("admin"))
	app.Get("/admin-only", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	// customer role -> 403
	req := httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	req.Header.Set("Authorization", "Bearer "+mustSignedToken(t, key, []string{"customer"}))
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	// admin role -> 200
	req = httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	req.Header.Set("Authorization", "Bearer "+mustSignedToken(t, key, []string{"customer", "admin"}))
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// no token -> 401
	req = httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// expired token -> 401
	now := time.Now()
	tok := gjwt.NewWithClaims(gjwt.SigningMethodRS256, gjwt.MapClaims{
		"sub": "11111111-2222-3333-4444-555555555555", "roles": []string{"admin"},
		"iss": "bhukkad-auth", "aud": "bhukkad-api",
		"exp": now.Add(-time.Hour).Unix(), "iat": now.Add(-2 * time.Hour).Unix(),
	})
	tok.Header["kid"] = "role-test-1"
	expired, err := tok.SignedString(key)
	require.NoError(t, err)
	req = httptest.NewRequest(http.MethodGet, "/admin-only", nil)
	req.Header.Set("Authorization", "Bearer "+expired)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	_ = context.Background()
}

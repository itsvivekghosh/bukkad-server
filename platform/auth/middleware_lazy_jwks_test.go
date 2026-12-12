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

	"github.com/gofiber/fiber/v2"
	gjwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: when JWKS is unavailable at startup (issuer not yet listening),
// AuthMiddleware must lazily retry initialization and eventually validate
// tokens instead of returning 500 forever.
func TestAuthMiddleware_LazyJWKSInit(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]string{{"kty": "RSA", "kid": "lazy-1", "n": n, "e": e}},
		})
	}))
	defer srv.Close()

	// Simulate startup race: manager not initialized at boot.
	orig := JWKSManagerInstance
	JWKSManagerInstance = nil
	defer func() { JWKSManagerInstance = orig }()
	t.Setenv("JWKS_URL", srv.URL)

	now := time.Now()
	tok := gjwt.NewWithClaims(gjwt.SigningMethodRS256, gjwt.MapClaims{
		"sub": "11111111-2222-3333-4444-555555555555", "iss": "bhukkad-auth",
		"aud": "bhukkad-api", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
	})
	tok.Header["kid"] = "lazy-1"
	signed, err := tok.SignedString(key)
	require.NoError(t, err)

	app := fiber.New()
	app.Use(AuthMiddleware())
	app.Get("/protected", func(c *fiber.Ctx) error { return c.SendStatus(200) })

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+signed)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode, "lazy JWKS init should validate the token")

	// No token still rejected.
	req2 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	resp2, err := app.Test(req2, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp2.StatusCode)
}

func TestEnsureJWKSManager_NoEnvReturnsNil(t *testing.T) {
	orig := JWKSManagerInstance
	JWKSManagerInstance = nil
	defer func() { JWKSManagerInstance = orig }()
	t.Setenv("JWKS_URL", "")
	t.Setenv("JWT_JWKS_URL", "")
	assert.Nil(t, ensureJWKSManager())
	_ = context.Background()
}

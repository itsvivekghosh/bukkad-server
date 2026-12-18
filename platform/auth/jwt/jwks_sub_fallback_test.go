package jwt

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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestValidateToken_SubjectFallbackUserID is a regression test: identity
// service tokens carry the user id only in `sub`; the platform validator
// must mirror it into Claims.UserID or every downstream handler sees "".
func TestValidateToken_SubjectFallbackUserID(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	jwksHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
		eBytes := big.NewInt(int64(key.PublicKey.E)).Bytes()
		e := base64.RawURLEncoding.EncodeToString(eBytes)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]string{
				{"kty": "RSA", "kid": "test-key-1", "n": n, "e": e},
			},
		})
	})
	srv := httptest.NewServer(jwksHandler)
	defer srv.Close()

	mgr := NewJWKSManager(srv.URL, "bhukkad-auth", "bhukkad-api")
	require.NoError(t, mgr.Start(context.Background()))

	userID := "11111111-2222-3333-4444-555555555555"
	now := time.Now()
	tok := gjwt.NewWithClaims(gjwt.SigningMethodRS256, Claims{
		Roles: []string{"customer"},
		RegisteredClaims: gjwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    "bhukkad-auth",
			Audience:  gjwt.ClaimStrings{"bhukkad-api"},
			ExpiresAt: gjwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  gjwt.NewNumericDate(now),
		},
	})
	tok.Header["kid"] = "test-key-1"
	signed, err := tok.SignedString(key)
	require.NoError(t, err)

	claims, err := mgr.ValidateToken(signed)
	require.NoError(t, err)
	assert.Equal(t, userID, claims.Subject)
	assert.Equal(t, userID, claims.UserID, "UserID must fall back to sub")
}

func TestValidateToken_ExplicitUserIDWins(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	jwksHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
		e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"keys": []map[string]string{{"kty": "RSA", "kid": "k1", "n": n, "e": e}},
		})
	})
	srv := httptest.NewServer(jwksHandler)
	defer srv.Close()

	mgr := NewJWKSManager(srv.URL, "bhukkad-auth", "bhukkad-api")
	require.NoError(t, mgr.Start(context.Background()))

	now := time.Now()
	tok := gjwt.NewWithClaims(gjwt.SigningMethodRS256, Claims{
		UserID: "explicit-user-id",
		RegisteredClaims: gjwt.RegisteredClaims{
			Subject:   "subject-id",
			Issuer:    "bhukkad-auth",
			Audience:  gjwt.ClaimStrings{"bhukkad-api"},
			ExpiresAt: gjwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  gjwt.NewNumericDate(now),
		},
	})
	tok.Header["kid"] = "k1"
	signed, err := tok.SignedString(key)
	require.NoError(t, err)

	claims, err := mgr.ValidateToken(signed)
	require.NoError(t, err)
	assert.Equal(t, "explicit-user-id", claims.UserID)
}

func TestNewJWKSManagerLocal(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	mgr := NewJWKSManagerLocal("key-1", key, "test-issuer", "test-audience")
	require.NotNil(t, mgr)
	assert.Equal(t, "test-issuer", mgr.issuer)
	assert.Equal(t, "test-audience", mgr.audience)

	// Verify the key is in the cache
	mgr.cacheMux.RLock()
	pubKey, ok := mgr.cache["key-1"]
	mgr.cacheMux.RUnlock()
	assert.True(t, ok)
	assert.Equal(t, &key.PublicKey, pubKey)
}

func TestGetJWKS(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	mgr := NewJWKSManagerLocal("key-1", key, "test-issuer", "test-audience")
	jwks := mgr.GetJWKS()
	require.NotNil(t, jwks)

	keys, ok := jwks["keys"].([]map[string]interface{})
	require.True(t, ok)
	require.Len(t, keys, 1)

	keyMap := keys[0]
	assert.Equal(t, "RSA", keyMap["kty"])
	assert.Equal(t, "key-1", keyMap["kid"])
	assert.Equal(t, "RS256", keyMap["alg"])
	assert.Equal(t, "sig", keyMap["use"])
	assert.NotEmpty(t, keyMap["n"])
	assert.NotEmpty(t, keyMap["e"])
}

func TestSetJWKSManager(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	mgr := NewJWKSManagerLocal("key-1", key, "test-issuer", "test-audience")
	SetJWKSManager(mgr)

	assert.Equal(t, mgr, GetJWKSManager())
}

func TestParseRSAPublicKey(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	nB64 := base64.RawURLEncoding.EncodeToString(key.PublicKey.N.Bytes())
	eB64 := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.PublicKey.E)).Bytes())

	pubKey, err := parseRSAPublicKey(nB64, eB64)
	require.NoError(t, err)
	require.NotNil(t, pubKey)
	assert.Equal(t, key.PublicKey.N, pubKey.N)
	assert.Equal(t, key.PublicKey.E, pubKey.E)
}

func TestParseRSAPublicKey_InvalidInput(t *testing.T) {
	_, err := parseRSAPublicKey("invalid-base64!!!", "invalid")
	require.Error(t, err)
}

func TestBase64URLDecode(t *testing.T) {
	// Test with padding
	data, err := base64URLDecode("dGhpcyBpcyBhIHRlc3Q")
	require.NoError(t, err)
	assert.Equal(t, "this is a test", string(data))

	// Test without padding (should add padding)
	data, err = base64URLDecode("dGhpcyBpcyBhIHRlc3Q=")
	require.NoError(t, err)
	assert.Equal(t, "this is a test", string(data))
}

func TestGetJWKSManager_Nil(t *testing.T) {
	// Reset the global instance
	SetJWKSManager(nil)
	assert.Nil(t, GetJWKSManager())
}

func TestGetPublicKey_NotFound(t *testing.T) {
	mgr := NewJWKSManager("http://localhost:9999/jwks", "test-issuer", "test-audience")
	_, err := mgr.GetPublicKey("nonexistent-key")
	require.Error(t, err)
}

func TestValidateToken_WrongSigningMethod(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	mgr := NewJWKSManagerLocal("key-1", key, "test-issuer", "test-audience")

	// Create an HS256 token
	hs256Token := gjwt.NewWithClaims(gjwt.SigningMethodHS256, &Claims{
		UserID: "user-123",
		RegisteredClaims: gjwt.RegisteredClaims{
			Issuer: "test-issuer",
		},
	})
	hs256TokenString, _ := hs256Token.SignedString([]byte("secret"))

	// Validate HS256 token with RS256 manager -> should error
	_, err = mgr.ValidateToken(hs256TokenString)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected signing method")
}

func TestValidateToken_NoKeysAvailable(t *testing.T) {
	mgr := NewJWKSManager("http://localhost:9999/jwks", "test-issuer", "test-audience")

	// Create an RS256 token with no kid
	tokenKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	token := gjwt.NewWithClaims(gjwt.SigningMethodRS256, &Claims{
		UserID: "user-123",
		RegisteredClaims: gjwt.RegisteredClaims{
			Issuer: "test-issuer",
		},
	})
	tokenString, _ := token.SignedString(tokenKey)

	// Validate token with no keys available -> should error
	_, err = mgr.ValidateToken(tokenString)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no keys available")
}

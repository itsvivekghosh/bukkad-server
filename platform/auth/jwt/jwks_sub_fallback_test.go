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

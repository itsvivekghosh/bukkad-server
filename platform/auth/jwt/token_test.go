package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClaims_Struct(t *testing.T) {
	claims := &Claims{
		UserID:      "user-123",
		TenantID:    "tenant-456",
		Email:       "test@example.com",
		Role:        "admin",
		Roles:       []string{"admin", "user"},
		Permissions: []string{"read", "write"},
		Metadata:    map[string]string{"key": "value"},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "user-123",
		},
	}

	assert.Equal(t, "user-123", claims.UserID)
	assert.Equal(t, "tenant-456", claims.TenantID)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Equal(t, "admin", claims.Role)
	assert.Equal(t, []string{"admin", "user"}, claims.Roles)
	assert.Equal(t, []string{"read", "write"}, claims.Permissions)
	assert.Equal(t, map[string]string{"key": "value"}, claims.Metadata)
}

func TestErrorConstants(t *testing.T) {
	assert.Equal(t, "unexpected signing method", ErrInvalidSigningMethod.Error())
	assert.Equal(t, "invalid token", ErrInvalidToken.Error())
	assert.Equal(t, "invalid issuer", ErrInvalidIssuer.Error())
	assert.Equal(t, "invalid audience", ErrInvalidAudience.Error())
	assert.Equal(t, "token expired", ErrTokenExpired.Error())
}

func TestResolveSigningKey_DevMode(t *testing.T) {
	// Test in test environment (isTest will be true)
	key := resolveSigningKey()
	assert.NotEmpty(t, key)
}

func TestClaims_Copy(t *testing.T) {
	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "user-123",
		},
	}

	accessClaims := Claims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Metadata:    claims.Metadata,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.UserID,
			Issuer:    "test-issuer",
			Audience:  jwt.ClaimStrings{"test-audience"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	assert.Equal(t, "user-123", accessClaims.UserID)
	assert.Equal(t, "test@example.com", accessClaims.Email)
	assert.Equal(t, "user-123", accessClaims.Subject)
}

// Test tokenService methods with mock RSA keys
func TestTokenService_GenerateTokenPair(t *testing.T) {
	// Generate a test RSA key pair
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
		Role:   "admin",
		Roles:  []string{"admin", "user"},
	}

	accessToken, refreshToken, err := service.GenerateTokenPair(context.Background(), claims)
	require.NoError(t, err)
	assert.NotEmpty(t, accessToken)
	assert.NotEmpty(t, refreshToken)
	assert.NotEqual(t, accessToken, refreshToken)

	// Verify tokens can be parsed
	token, err := jwt.ParseWithClaims(accessToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return &privateKey.PublicKey, nil
	})
	require.NoError(t, err)
	assert.True(t, token.Valid)

	claimsParsed, ok := token.Claims.(*Claims)
	require.True(t, ok)
	assert.Equal(t, "user-123", claimsParsed.UserID)
	assert.Equal(t, "test@example.com", claimsParsed.Email)
}

func TestTokenService_ValidateAccessToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	}

	accessToken, _, err := service.GenerateTokenPair(context.Background(), claims)
	require.NoError(t, err)

	// Validate the token
	validatedClaims, err := service.ValidateAccessToken(context.Background(), accessToken)
	require.NoError(t, err)
	assert.Equal(t, "user-123", validatedClaims.UserID)
}

func TestTokenService_ValidateRefreshToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	}

	_, refreshToken, err := service.GenerateTokenPair(context.Background(), claims)
	require.NoError(t, err)

	validatedClaims, err := service.ValidateRefreshToken(context.Background(), refreshToken)
	require.NoError(t, err)
	assert.Equal(t, "user-123", validatedClaims.UserID)
}

func TestTokenService_GenerateAccessToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	}

	accessToken, err := service.GenerateAccessToken(context.Background(), claims)
	require.NoError(t, err)
	assert.NotEmpty(t, accessToken)
}

func TestTokenService_GenerateRefreshToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	}

	refreshToken, err := service.GenerateRefreshToken(context.Background(), claims)
	require.NoError(t, err)
	assert.NotEmpty(t, refreshToken)
}

func TestTokenService_InvalidToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

		// Test invalid token
		_, err = service.ValidateAccessToken(context.Background(), "invalid.token.string")
		require.Error(t, err)
		// The jwt-go library returns "malformed" for invalid tokens
		assert.Contains(t, err.Error(), "malformed")
	}

func TestTokenService_ExpiredToken(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	// Create service with very short expiry
	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		1*time.Nanosecond, // Immediate expiry
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	}

	accessToken, _, err := service.GenerateTokenPair(context.Background(), claims)
	require.NoError(t, err)

	// Wait for token to expire
	time.Sleep(10 * time.Millisecond)

	_, err = service.ValidateAccessToken(context.Background(), accessToken)
	require.Error(t, err)
	// The JWT library wraps expiration errors; check for "expired" in the message
	assert.Contains(t, err.Error(), "expired")
}

func TestTokenService_WrongSigningMethod(t *testing.T) {
	// Create a token with HS256 and try to validate with RS256 service
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	}

	accessToken, _, err := service.GenerateTokenPair(context.Background(), claims)
	require.NoError(t, err)

	// Try to validate with HS256 service (different signing method)
	hs256Service := &tokenService{
		signingMethod: jwt.SigningMethodHS256,
		signingKey:    []byte("secret"),
		verifyingKey:  nil,
		issuer:        "test-issuer",
		audience:      "test-audience",
		accessExpiry:  15 * time.Minute,
		refreshExpiry: 24 * time.Hour,
	}

	_, err = hs256Service.ValidateAccessToken(context.Background(), accessToken)
	require.Error(t, err)
	// The JWT library wraps signing method errors; check for "unexpected signing method" in the message
	assert.Contains(t, err.Error(), "unexpected signing method")
}

func TestNewTokenService_WithPKCS1Key(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	assert.NotNil(t, service)
}

func TestNewTokenService_WithPKCS8Key(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	assert.NotNil(t, service)
}

func TestNewTokenService_HS256Fallback(t *testing.T) {
	service := NewTokenService(
		"secret-key",
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	assert.NotNil(t, service)
	assert.Equal(t, jwt.SigningMethodHS256, service.(*tokenService).signingMethod)
}

func TestTokenService_ValidateToken_InvalidIssuer(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"wrong-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	claims := &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "test-issuer",
		},
	}

	accessToken, _, err := service.GenerateTokenPair(context.Background(), claims)
	require.NoError(t, err)

	// Try to validate with different issuer - implementation validates issuer claim
	wrongIssuerService := NewTokenService(
		string(privateKeyPEM),
		"correct-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	_, err = wrongIssuerService.ValidateAccessToken(context.Background(), accessToken)
	// Current implementation validates issuer claim, so error expected
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid issuer")
}

func TestClaims_WithRolesAndPermissions(t *testing.T) {
	claims := &Claims{
		UserID:      "user-123",
		Email:       "test@example.com",
		Role:        "admin",
		Roles:       []string{"admin", "user", "manager"},
		Permissions: []string{"read", "write", "delete", "admin"},
		Metadata: map[string]string{
			"department": "engineering",
			"level":      "senior",
		},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "user-123",
		},
	}

	assert.Equal(t, []string{"admin", "user", "manager"}, claims.Roles)
	assert.Equal(t, []string{"read", "write", "delete", "admin"}, claims.Permissions)
	assert.Equal(t, "engineering", claims.Metadata["department"])
}

func TestTokenService_WithDifferentExpiryTimes(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	expiryConfigs := []struct {
		accessExpiry  time.Duration
		refreshExpiry time.Duration
	}{
		{5 * time.Minute, 1 * time.Hour},
		{15 * time.Minute, 24 * time.Hour},
		{30 * time.Minute, 7 * 24 * time.Hour},
		{1 * time.Hour, 30 * 24 * time.Hour},
	}

	for _, config := range expiryConfigs {
		service := NewTokenService(
			string(privateKeyPEM),
			"test-issuer",
			"test-audience",
			config.accessExpiry,
			config.refreshExpiry,
		)

		accessToken, refreshToken, err := service.GenerateTokenPair(context.Background(), &Claims{
			UserID: "user-123",
			Email:  "test@example.com",
		})
		require.NoError(t, err)
		assert.NotEmpty(t, accessToken)
		assert.NotEmpty(t, refreshToken)

		// Verify access token expiry
		token, err := jwt.ParseWithClaims(accessToken, &Claims{}, func(token *jwt.Token) (interface{}, error) {
			return &privateKey.PublicKey, nil
		})
		require.NoError(t, err)
		assert.True(t, token.Valid)
	}
}

func TestTokenService_ConcurrentGeneration(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	var wg sync.WaitGroup
	errors := make(chan error, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			claims := &Claims{
				UserID: "user-" + string(rune(i+'0')),
				Email:  "test" + string(rune(i+'0')) + "@example.com",
			}
			_, _, err := service.GenerateTokenPair(context.Background(), claims)
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	for err := range errors {
		require.NoError(t, err)
	}
}

func TestGetTokenService(t *testing.T) {
	svc := GetTokenService()
	assert.NotNil(t, svc)
}

func TestNewTokenService_EmptyKeyUsesEnv(t *testing.T) {
	t.Setenv("JWT_PRIVATE_KEY", "test-env-key")
	service := NewTokenService("", "test-issuer", "test-audience", 15*time.Minute, 24*time.Hour)
	assert.NotNil(t, service)
	ts := service.(*tokenService)
	assert.Equal(t, jwt.SigningMethodHS256, ts.signingMethod)
	assert.Equal(t, []byte("test-env-key"), ts.signingKey)
}

func TestNewTokenService_ZeroAndNegativeExpiry(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	// Negative access expiry should default to 15 minutes
	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		-1,
		24*time.Hour,
	)
	assert.NotNil(t, service)
	ts := service.(*tokenService)
	assert.Equal(t, 15*time.Minute, ts.accessExpiry)

	// Zero/negative refresh expiry should default to 24 hours
	service2 := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		0,
	)
	assert.NotNil(t, service2)
	ts2 := service2.(*tokenService)
	assert.Equal(t, 24*time.Hour, ts2.refreshExpiry)
}

func TestTokenService_ValidateToken_WrongSigningMethod(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	rs256Service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	// Create an HS256 token
	hs256Token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID: "user-123",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "test-issuer",
		},
	})
	hs256TokenString, _ := hs256Token.SignedString([]byte("secret"))

	// Validate HS256 token with RS256 service -> should error
	_, err = rs256Service.ValidateAccessToken(context.Background(), hs256TokenString)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected signing method")
}

func TestTokenService_ValidateToken_InvalidClaims(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	// Create a token with missing required claims (iss, aud)
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"sub": "user-123",
	})
	tokenString, err := token.SignedString(privateKey)
	require.NoError(t, err)

	// Validate -> should error because required claims are missing
	_, err = service.ValidateAccessToken(context.Background(), tokenString)
	require.Error(t, err)
	// The error should be from jwt.ParseWithClaims about missing claims
	assert.Contains(t, err.Error(), "claim")
}

func TestTokenService_GenerateAccessToken_WithClaims(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	token, err := service.GenerateAccessToken(context.Background(), &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestTokenService_GenerateRefreshToken_WithClaims(t *testing.T) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	})

	service := NewTokenService(
		string(privateKeyPEM),
		"test-issuer",
		"test-audience",
		15*time.Minute,
		24*time.Hour,
	)

	token, err := service.GenerateRefreshToken(context.Background(), &Claims{
		UserID: "user-123",
		Email:  "test@example.com",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}
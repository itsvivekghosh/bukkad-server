package jwt

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID      string            `json:"user_id,omitempty"`
	TenantID    string            `json:"tenant_id,omitempty"`
	Email       string            `json:"email,omitempty"`
	Role        string            `json:"role,omitempty"`
	Roles       []string          `json:"roles,omitempty"`
	Permissions []string          `json:"permissions,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	jwt.RegisteredClaims
}

var (
	ErrInvalidSigningMethod = errors.New("unexpected signing method")
	ErrInvalidToken         = errors.New("invalid token")
	ErrInvalidIssuer        = errors.New("invalid issuer")
	ErrInvalidAudience      = errors.New("invalid audience")
	ErrTokenExpired         = errors.New("token expired")
)

type TokenService interface {
	GenerateTokenPair(ctx context.Context, claims *Claims) (accessToken, refreshToken string, err error)
	ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error)
	ValidateRefreshToken(ctx context.Context, tokenString string) (*Claims, error)
	GenerateAccessToken(ctx context.Context, claims *Claims) (string, error)
	GenerateRefreshToken(ctx context.Context, claims *Claims) (string, error)
}

var defaultTokenService TokenService

// resolveSigningKey returns the configured signing key. In production
// (APP_ENV unset or prod-like) a missing key is fatal; in dev/test an
// ephemeral random key is generated (tokens won't survive restarts or
// validate across instances — dev/test only).
func resolveSigningKey() string {
	if k := os.Getenv("JWT_PRIVATE_KEY"); k != "" {
		return k
	}
	if k := os.Getenv("JWT_SIGNING_KEY"); k != "" {
		return k
	}
	env := strings.ToLower(os.Getenv("APP_ENV"))
	isTest := strings.HasSuffix(os.Args[0], ".test")
	if env == "dev" || env == "development" || env == "test" || isTest {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err == nil {
			log.Printf("WARN: JWT signing key not set; using ephemeral dev/test key (APP_ENV=%q)", env)
			return hex.EncodeToString(b)
		}
	}
	log.Fatal("JWT_PRIVATE_KEY or JWT_SIGNING_KEY environment variable is required in production")
	return ""
}

func init() {
	key := resolveSigningKey()
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "bhukkad-api"
	}
	defaultTokenService = NewTokenService(key, issuer, audience, 15*time.Minute, 24*time.Hour)
}

func GetTokenService() TokenService {
	return defaultTokenService
}

type tokenService struct {
	signingKey    interface{}
	verifyingKey  *rsa.PublicKey
	signingMethod jwt.SigningMethod
	issuer        string
	audience      string
	accessExpiry  time.Duration
	refreshExpiry time.Duration
}

func NewTokenService(signingKeyPEM, issuer, audience string, accessExpiry, refreshExpiry time.Duration) TokenService {
	if strings.TrimSpace(signingKeyPEM) == "" {
		signingKeyPEM = resolveSigningKey()
	}
	var signingKey *rsa.PrivateKey
	block, _ := pem.Decode([]byte(signingKeyPEM))
	if block != nil {
		// Keys are generated as PKCS#8 ("BEGIN PRIVATE KEY"); PKCS#1
		// parsing alone silently fell back to HS256 with a nil key.
		if parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
			signingKey, _ = parsed.(*rsa.PrivateKey)
		}
		if signingKey == nil {
			signingKey, _ = x509.ParsePKCS1PrivateKey(block.Bytes)
		}
	}
	if signingKey == nil {
		// Fallback to HS256 if no RSA key. The HMAC secret MUST be set:
		// signing with a nil key fails with
		// "key is of invalid type: HMAC sign expects []byte".
		if issuer == "" {
			issuer = "bhukkad-auth"
		}
		if audience == "" {
			audience = "bhukkad-api"
		}
		if accessExpiry <= 0 {
			accessExpiry = 15 * time.Minute
		}
		if refreshExpiry <= 0 {
			refreshExpiry = 24 * time.Hour
		}
		return &tokenService{
			signingKey:    []byte(signingKeyPEM),
			signingMethod: jwt.SigningMethodHS256,
			issuer:        issuer,
			audience:      audience,
			accessExpiry:  accessExpiry,
			refreshExpiry: refreshExpiry,
		}
	}
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	if audience == "" {
		audience = "bhukkad-api"
	}
	if accessExpiry <= 0 {
		accessExpiry = 15 * time.Minute
	}
	if refreshExpiry <= 0 {
		refreshExpiry = 24 * time.Hour
	}
	return &tokenService{
		signingKey:    signingKey,
		verifyingKey:  &signingKey.PublicKey,
		signingMethod: jwt.SigningMethodRS256,
		issuer:        issuer,
		audience:      audience,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

func (s *tokenService) sign(claims Claims) (string, error) {
	tok := jwt.NewWithClaims(s.signingMethod, claims)
	return tok.SignedString(s.signingKey)
}

func (s *tokenService) GenerateTokenPair(ctx context.Context, claims *Claims) (string, string, error) {
	now := time.Now()
	accessClaims := Claims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Metadata:    claims.Metadata,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.UserID,
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{s.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	accessTokenString, err := s.sign(accessClaims)
	if err != nil {
		return "", "", err
	}

	refreshClaims := Claims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Metadata:    claims.Metadata,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.UserID,
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{s.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	refreshTokenString, err := s.sign(refreshClaims)
	if err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}

func (s *tokenService) ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error) {
	return s.validateToken(ctx, tokenString, s.accessExpiry)
}

func (s *tokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*Claims, error) {
	return s.validateToken(ctx, tokenString, s.refreshExpiry)
}

func (s *tokenService) GenerateAccessToken(ctx context.Context, claims *Claims) (string, error) {
	now := time.Now()
	accessClaims := Claims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Metadata:    claims.Metadata,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.UserID,
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{s.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	return s.sign(accessClaims)
}

func (s *tokenService) GenerateRefreshToken(ctx context.Context, claims *Claims) (string, error) {
	now := time.Now()
	refreshClaims := Claims{
		UserID:      claims.UserID,
		Email:       claims.Email,
		Role:        claims.Role,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Metadata:    claims.Metadata,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.UserID,
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{s.audience},
			ExpiresAt: jwt.NewNumericDate(now.Add(s.refreshExpiry)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	return s.sign(refreshClaims)
}

func (s *tokenService) validateToken(ctx context.Context, tokenString string, expectedExpiry time.Duration) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if token.Method != s.signingMethod {
			return nil, ErrInvalidSigningMethod
		}
		if s.signingMethod == jwt.SigningMethodRS256 {
			return s.verifyingKey, nil
		}
		return []byte(os.Getenv("JWT_SIGNING_KEY")), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		if claims.UserID == "" {
			claims.UserID = claims.Subject
		}
		return claims, nil
	}
	return nil, ErrInvalidToken
}

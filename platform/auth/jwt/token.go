package jwt

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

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

func init() {
	defaultTokenService = NewTokenService("default-secret", "bhukkad-auth", "bhukkad-api", 15*time.Minute, 7*24*time.Hour)
}

func GenerateTokenPair(ctx context.Context, claims *Claims) (string, string, error) {
	return defaultTokenService.GenerateTokenPair(ctx, claims)
}

func ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error) {
	return defaultTokenService.ValidateAccessToken(ctx, tokenString)
}

func ValidateRefreshToken(ctx context.Context, tokenString string) (*Claims, error) {
	return defaultTokenService.ValidateRefreshToken(ctx, tokenString)
}

func GenerateAccessToken(ctx context.Context, claims *Claims) (string, error) {
	return defaultTokenService.GenerateAccessToken(ctx, claims)
}

func GenerateRefreshToken(ctx context.Context, claims *Claims) (string, error) {
	return defaultTokenService.GenerateRefreshToken(ctx, claims)
}

type tokenService struct {
	signingKey []byte
	issuer     string
	audience   string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewTokenService(signingKey, issuer, audience string, accessTTL, refreshTTL time.Duration) TokenService {
	return &tokenService{
		signingKey: []byte(signingKey),
		issuer:     issuer,
		audience:   audience,
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (s *tokenService) GenerateTokenPair(ctx context.Context, claims *Claims) (string, string, error) {
	// Generate access token
	accessClaims := Claims{
		UserID:       claims.UserID,
		TenantID:     claims.TenantID,
		Email:        claims.Email,
		Roles:        claims.Roles,
		Permissions:  claims.Permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.issuer,
			Subject:   claims.UserID,
			Audience:  jwt.ClaimStrings{s.audience},
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(s.signingKey)
	if err != nil {
		return "", "", err
	}

	// Generate refresh token
	refreshClaims := Claims{
		UserID:       claims.UserID,
		TenantID:     claims.TenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.issuer,
			Subject:   claims.UserID,
			Audience:  jwt.ClaimStrings{s.audience},
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(s.signingKey)
	if err != nil {
		return "", "", err
	}

	return accessTokenString, refreshTokenString, nil
}

func (s *tokenService) ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, ErrInvalidSigningMethod
		}
		return s.signingKey, nil
	}, jwt.WithValidMethods([]string{"RS256", "RS384", "RS512"}))

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Validate standard claims
	if claims.Issuer != s.issuer {
		return nil, ErrInvalidIssuer
	}
	found := false
	for _, aud := range claims.Audience {
		if aud == s.audience {
			found = true
			break
		}
	}
	if !found {
		return nil, ErrInvalidAudience
	}

	return claims, nil
}

func (s *tokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, ErrInvalidSigningMethod
		}
		return s.signingKey, nil
	}, jwt.WithValidMethods([]string{"RS256", "RS384", "RS512"}))

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

func (s *tokenService) GenerateAccessToken(ctx context.Context, claims *Claims) (string, error) {
	accessClaims := Claims{
		UserID:       claims.UserID,
		TenantID:     claims.TenantID,
		Email:        claims.Email,
		Roles:        claims.Roles,
		Permissions:  claims.Permissions,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.issuer,
			Subject:   claims.UserID,
			Audience:  jwt.ClaimStrings{s.audience},
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	return accessToken.SignedString(s.signingKey)
}

func (s *tokenService) GenerateRefreshToken(ctx context.Context, claims *Claims) (string, error) {
	refreshClaims := Claims{
		UserID:       claims.UserID,
		TenantID:     claims.TenantID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.refreshTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    s.issuer,
			Subject:   claims.UserID,
			Audience:  jwt.ClaimStrings{s.audience},
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	return refreshToken.SignedString(s.signingKey)
}
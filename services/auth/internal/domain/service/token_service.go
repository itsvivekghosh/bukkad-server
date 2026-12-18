package service

import (
	"context"
	"os"

	"github.com/bhukkad/platform/auth/jwt"
)

type TokenService interface {
	jwt.TokenService
}

type tokenService struct {
	config *Config
	svc    jwt.TokenService
}

func NewTokenService(config *Config) TokenService {
	key := config.SigningKey
	if key == "" {
		key = os.Getenv("JWT_PRIVATE_KEY")
	}
	if key == "" {
		key = os.Getenv("JWT_SIGNING_KEY")
	}
	issuer := config.Issuer
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := config.Audience
	if audience == "" {
		audience = "bhukkad-api"
	}
	return &tokenService{
		config: config,
		svc:    jwt.NewTokenService(key, issuer, audience, config.AccessTokenTTL, config.RefreshTokenTTL),
	}
}

func (s *tokenService) GenerateTokenPair(ctx context.Context, claims *jwt.Claims) (string, string, error) {
	return s.svc.GenerateTokenPair(ctx, claims)
}

func (s *tokenService) ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	return s.svc.ValidateAccessToken(ctx, tokenString)
}

func (s *tokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	return s.svc.ValidateRefreshToken(ctx, tokenString)
}

func (s *tokenService) GenerateAccessToken(ctx context.Context, claims *jwt.Claims) (string, error) {
	return s.svc.GenerateAccessToken(ctx, claims)
}

func (s *tokenService) GenerateRefreshToken(ctx context.Context, claims *jwt.Claims) (string, error) {
	return s.svc.GenerateRefreshToken(ctx, claims)
}

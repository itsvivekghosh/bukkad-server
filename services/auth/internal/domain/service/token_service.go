package service

import (
	"context"

	"github.com/bhukkad/platform/auth/jwt"
)

type TokenService interface {
	jwt.TokenService
}

type tokenService struct {
	config *Config
}

func NewTokenService(config *Config) TokenService {
	return &tokenService{config: config}
}

func (s *tokenService) GenerateTokenPair(ctx context.Context, claims *jwt.Claims) (string, string, error) {
	accessToken, refreshToken, err := jwt.GenerateTokenPair(ctx, claims)
	return accessToken, refreshToken, err
}

func (s *tokenService) ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	return jwt.ValidateAccessToken(ctx, tokenString)
}

func (s *tokenService) ValidateRefreshToken(ctx context.Context, tokenString string) (*jwt.Claims, error) {
	return jwt.ValidateRefreshToken(ctx, tokenString)
}

func (s *tokenService) GenerateAccessToken(ctx context.Context, claims *jwt.Claims) (string, error) {
	return jwt.GenerateAccessToken(ctx, claims)
}

func (s *tokenService) GenerateRefreshToken(ctx context.Context, claims *jwt.Claims) (string, error) {
	return jwt.GenerateRefreshToken(ctx, claims)
}
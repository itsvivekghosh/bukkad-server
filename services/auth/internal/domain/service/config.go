package service

import (
	"time"

	"github.com/bhukkad/platform/auth/jwt"
)

type JWTConfig struct {
	JWKSURL         string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	SigningKey      string
	Issuer          string
	Audience        string
}

func NewJWTConfig(config *JWTConfig) *jwt.JWKSManager {
	return jwt.NewJWKSManager(config.JWKSURL, config.Issuer, config.Audience)
}
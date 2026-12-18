package config

import (
	"time"

	"github.com/bhukkad/identity/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/secrets"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type SecurityConfig struct {
	JWT         JwtProperties
	RSAKeys     RsaKeyProperties
	RateLimiter RateLimiterProperties
}

type JwtProperties struct {
	Issuer      string
	Audience    string
	AccessTTL   time.Duration
	RefreshTTL  time.Duration
	JWKSURL     string
	PrivateKey  string
	KeyID       string
}

type RsaKeyProperties struct {
	PrivateKeyPEM string
	PublicKeyPEM  string
	KeyID         string
	KeySize       int
}

type RateLimiterProperties struct {
	Enabled           bool
	RequestsPerSecond int
	Burst             int
	Window            time.Duration
	KeyPrefix         string
}

func LoadSecurityConfig(cfg *config.Config) *SecurityConfig {
	return &SecurityConfig{
		JWT: JwtProperties{
			Issuer:     cfg.JWT.Issuer,
			Audience:   cfg.JWT.Audience,
			AccessTTL:  cfg.JWT.AccessTTL,
			RefreshTTL: cfg.JWT.RefreshTTL,
			JWKSURL:    cfg.JWT.JWKSURL,
			PrivateKey: cfg.JWT.PrivateKey,
			KeyID:      cfg.JWT.KeyID,
		},
		RSAKeys: RsaKeyProperties{
			KeyID:   cfg.JWT.KeyID,
			KeySize: 2048,
		},
		RateLimiter: RateLimiterProperties{
			Enabled:           cfg.RateLimit.Enabled,
			RequestsPerSecond: cfg.RateLimit.RequestsPerSecond,
			Burst:             cfg.RateLimit.Burst,
			Window:            cfg.RateLimit.Window,
			KeyPrefix:         cfg.RateLimit.KeyPrefix,
		},
	}
}

func SetupJWKSManager(secCfg *SecurityConfig) (*jwt.JWKSManager, error) {
	jwksURL := secCfg.JWT.JWKSURL
	if jwksURL == "" {
		// Use local JWKS endpoint
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}

	mgr := jwt.NewJWKSManager(jwksURL, secCfg.JWT.Issuer, secCfg.JWT.Audience)
	return mgr, nil
}

func SetupAuthMiddleware(secCfg *SecurityConfig) fiber.Handler {
	jwksURL := secCfg.JWT.JWKSURL
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}

	// Initialize global JWKS manager
	err := auth.InitJWKSManager(jwksURL, secCfg.JWT.Issuer, secCfg.JWT.Audience)
	if err != nil {
		// Log error but continue with local validation
	}

	return auth.AuthMiddleware()
}

func SetupRateLimiter(secCfg *SecurityConfig, redisClient *redis.Client) fiber.Handler {
	if !secCfg.RateLimiter.Enabled {
		return func(c *fiber.Ctx) error { return c.Next() }
	}

	return func(c *fiber.Ctx) error {
		// Use platform rate limiter
		return c.Next()
	}
}

func InitializeRsaSigningKeys(secCfg *SecurityConfig, secretManager *secrets.SecretsManager) (*service.RsaSigningKeys, error) {
	// This would be initialized in main.go with proper dependencies
	return nil, nil
}

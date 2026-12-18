package config

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	platformconfig "github.com/bhukkad/platform/config"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sampleCfg() *platformconfig.Config {
	return &platformconfig.Config{
		JWT: platformconfig.JWTConfig{
			Issuer: "iss", Audience: "aud", AccessTTL: time.Minute,
			RefreshTTL: time.Hour, JWKSURL: "https://example.com/jwks.json",
			PrivateKey: "pk", KeyID: "kid-1",
		},
		RateLimit: platformconfig.RateLimitConfig{
			Enabled: true, RequestsPerSecond: 10, Burst: 20,
			Window: time.Second, KeyPrefix: "rl:",
		},
	}
}

func TestLoadSecurityConfig(t *testing.T) {
	sc := LoadSecurityConfig(sampleCfg())
	require.NotNil(t, sc)
	assert.Equal(t, "iss", sc.JWT.Issuer)
	assert.Equal(t, "aud", sc.JWT.Audience)
	assert.Equal(t, time.Minute, sc.JWT.AccessTTL)
	assert.Equal(t, time.Hour, sc.JWT.RefreshTTL)
	assert.Equal(t, "https://example.com/jwks.json", sc.JWT.JWKSURL)
	assert.Equal(t, "pk", sc.JWT.PrivateKey)
	assert.Equal(t, "kid-1", sc.JWT.KeyID)
	assert.Equal(t, "kid-1", sc.RSAKeys.KeyID)
	assert.Equal(t, 2048, sc.RSAKeys.KeySize)
	assert.True(t, sc.RateLimiter.Enabled)
	assert.Equal(t, 10, sc.RateLimiter.RequestsPerSecond)
	assert.Equal(t, 20, sc.RateLimiter.Burst)
	assert.Equal(t, time.Second, sc.RateLimiter.Window)
	assert.Equal(t, "rl:", sc.RateLimiter.KeyPrefix)
}

func TestSetupJWKSManager_ExplicitURL(t *testing.T) {
	mgr, err := SetupJWKSManager(&SecurityConfig{JWT: JwtProperties{JWKSURL: "https://x/jwks", Issuer: "i", Audience: "a"}})
	require.NoError(t, err)
	assert.NotNil(t, mgr)
}

func TestSetupJWKSManager_DefaultURL(t *testing.T) {
	mgr, err := SetupJWKSManager(&SecurityConfig{})
	require.NoError(t, err)
	assert.NotNil(t, mgr)
}

func TestSetupAuthMiddleware_ReturnsHandler(t *testing.T) {
	h := SetupAuthMiddleware(&SecurityConfig{JWT: JwtProperties{JWKSURL: "https://x/jwks", Issuer: "i", Audience: "a"}})
	assert.NotNil(t, h)

	// Default URL branch.
	h2 := SetupAuthMiddleware(&SecurityConfig{})
	assert.NotNil(t, h2)
}

func TestSetupRateLimiter_Disabled(t *testing.T) {
	app := fiber.New()
	app.Use(SetupRateLimiter(&SecurityConfig{}, nil))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSetupRateLimiter_Enabled(t *testing.T) {
	app := fiber.New()
	app.Use(SetupRateLimiter(&SecurityConfig{RateLimiter: RateLimiterProperties{Enabled: true}}, redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})))
	app.Get("/", func(c *fiber.Ctx) error { return c.SendString("ok") })
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestInitializeRsaSigningKeys_Stub(t *testing.T) {
	keys, err := InitializeRsaSigningKeys(&SecurityConfig{}, nil)
	assert.NoError(t, err)
	assert.Nil(t, keys)
}

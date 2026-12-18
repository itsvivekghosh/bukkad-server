package security

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestVerifyHMAC(t *testing.T) {
	// Generate valid signature
	mac := hmac.New(sha256.New, []byte("test-secret"))
	mac.Write([]byte(`{"event":"order.created","order_id":123}`))
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	
	// Test valid signature
	require.True(t, VerifyHMAC([]byte(`{"event":"order.created","order_id":123}`), signature, "test-secret"))
	
	// Test invalid signature
	require.False(t, VerifyHMAC([]byte(`{"event":"order.created","order_id":123}`), "sha256=invalidsignature", "test-secret"))
	
	// Test wrong payload
	require.False(t, VerifyHMAC([]byte(`{"event":"order.cancelled","order_id":123}`), signature, "test-secret"))
	
	// Test empty signature
	require.False(t, VerifyHMAC([]byte(`{}`), "", "test-secret"))
	
	// Test wrong algorithm prefix
	require.False(t, VerifyHMAC([]byte(`{}`), "sha1=abc", "test-secret"))
}

func TestVerifyHMACSHA1(t *testing.T) {
	secret := "test-secret"
	payload := []byte(`{"event":"test"}`)
	
	mac := hmac.New(sha1.New, []byte(secret))
	mac.Write(payload)
	signature := "sha1=" + hex.EncodeToString(mac.Sum(nil))
	
	require.True(t, VerifyHMACSHA1(payload, signature, secret))
	require.False(t, VerifyHMACSHA1(payload, "sha1=invalid", secret))
}

func TestVerifyWebhookMiddleware(t *testing.T) {
	secret := "test-webhook-secret"
	payload := []byte(`{"event":"test"}`)
	
	// Generate valid signature
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	
	app := fiber.New()
	
	config := DefaultWebhookConfig(secret)
	app.Post("/webhook", VerifyWebhookMiddleware(config), func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	
	// Test valid signature
	req := httptest.NewRequest(fiber.MethodPost, "/webhook", strings.NewReader(`{"event":"test"}`))
	req.Header.Set("X-Signature", signature)
	req.Header.Set("Content-Type", "application/json")
	
	resp, _ := app.Test(req, -1)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	
	// Test missing signature
	req2 := httptest.NewRequest(fiber.MethodPost, "/webhook", strings.NewReader(`{"event":"test"}`))
	req2.Header.Set("Content-Type", "application/json")
	
	resp2, _ := app.Test(req2, -1)
	require.Equal(t, fiber.StatusUnauthorized, resp2.StatusCode)
	
	// Test invalid signature
	req3 := httptest.NewRequest(fiber.MethodPost, "/webhook", strings.NewReader(`{"event":"test"}`))
	req3.Header.Set("X-Signature", "sha256=invalid")
	req3.Header.Set("Content-Type", "application/json")
	
	resp3, _ := app.Test(req3, -1)
	require.Equal(t, fiber.StatusUnauthorized, resp3.StatusCode)
}

func TestWebhookHandler(t *testing.T) {
	secret := "test-webhook-secret"
	payload := []byte(`{"event":"order.created","order_id":123}`)
	
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	signature := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	
	app := fiber.New()
	
	handler := NewWebhookHandler(
		DefaultWebhookConfig(secret),
		func(c *fiber.Ctx, payload []byte) error {
			return c.JSON(fiber.Map{"received": true})
		},
		true,
	)
	
	app.Post("/webhook", handler.Middleware())
	
	req := httptest.NewRequest(fiber.MethodPost, "/webhook", strings.NewReader(`{"event":"order.created","order_id":123}`))
	req.Header.Set("X-Signature", signature)
	req.Header.Set("Content-Type", "application/json")
	
	resp, _ := app.Test(req, -1)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
}
package order

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doReqExt(t *testing.T, app *fiber.App, method, path string, body interface{}) (int, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rdr = strings.NewReader(b)
		case []byte:
			rdr = bytes.NewReader(b)
		default:
			raw, _ := json.Marshal(body)
			rdr = bytes.NewReader(raw)
		}
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, 5000)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestExtendedHandler_Validation(t *testing.T) {
	app := fiber.New()
	h := &ExtendedHandler{svc: nil}
	h.RegisterRoutes(app)

	// CreateCoupon - missing code (validated in handler)
	code, _ := doReqExt(t, app, "POST", "/coupons", map[string]interface{}{"discount_type": "FIXED"})
	assert.Equal(t, 400, code)

	// CreateCoupon - missing discount_type (validated in handler)
	code, _ = doReqExt(t, app, "POST", "/coupons", map[string]interface{}{"code": "TEST"})
	assert.Equal(t, 400, code)

	// UpdateCoupon - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "PUT", "/coupons/abc", map[string]interface{}{})
	assert.Equal(t, 400, code)

	// DeleteCoupon - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "DELETE", "/coupons/abc", nil)
	assert.Equal(t, 400, code)

	// UpdateCartItem - invalid itemId in path (validated in handler)
	code, _ = doReqExt(t, app, "PUT", "/cart/items/abc", map[string]interface{}{"quantity": 1})
	assert.Equal(t, 400, code)

	// RemoveFromCart - invalid itemId in path (validated in handler)
	code, _ = doReqExt(t, app, "DELETE", "/carts/items/abc", nil)
	assert.Equal(t, 400, code)

	// UpdateOrder - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "PUT", "/orders/abc", map[string]interface{}{})
	assert.Equal(t, 400, code)

	// CancelOrder - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "POST", "/orders/abc/cancel", map[string]interface{}{})
	assert.Equal(t, 400, code)

	// ConfirmOrder - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "POST", "/orders/abc/confirm", nil)
	assert.Equal(t, 400, code)

	// GetInvoice - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "GET", "/orders/abc/invoice", nil)
	assert.Equal(t, 400, code)

	// GenerateInvoice - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "POST", "/orders/abc/invoice", nil)
	assert.Equal(t, 400, code)

	// GetOrderETA - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "GET", "/orders/abc/eta", nil)
	assert.Equal(t, 400, code)

	// CalculateETA - invalid id (validated in handler)
	code, _ = doReqExt(t, app, "POST", "/orders/abc/eta/calculate", nil)
	assert.Equal(t, 400, code)
}

func TestExtendedHandler_RoutesRegistered(t *testing.T) {
	app := fiber.New()
	h := &ExtendedHandler{svc: nil}
	h.RegisterRoutes(app)

	// Only test paths that validate before calling service (return 400 for invalid JSON or invalid params)
	validationPaths := []struct {
		method string
		path   string
		body   interface{}
	}{
		{"POST", "/coupons", "{bad"},
		{"PUT", "/coupons/1", "{bad"},
		{"POST", "/coupons/apply", "{bad"},
		{"PUT", "/carts/items", "{bad"},
		{"PUT", "/cart/items/1", "{bad"},
		{"PUT", "/orders/1", "{bad"},
	}

	for _, tc := range validationPaths {
		code, _ := doReqExt(t, app, tc.method, tc.path, tc.body)
		assert.NotEqual(t, 404, code, "Path %s %s should be registered", tc.method, tc.path)
	}
}

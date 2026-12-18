package order

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockOrderService is a mock implementation of the service methods used by the controller
type MockOrderService struct {
	mock.Mock
}

func (m *MockOrderService) CreateOrder(ctx interface{}, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*order_domain.OrderResponse), args.Error(1)
}

func (m *MockOrderService) GetOrder(ctx interface{}, id int64) (*order_domain.OrderResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.OrderResponse), args.Error(1)
}

func (m *MockOrderService) ListOrders(ctx interface{}, filter order_domain.OrderFilter) ([]*order_domain.OrderResponse, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*order_domain.OrderResponse), args.Error(1)
}

func (m *MockOrderService) UpdateOrderStatus(ctx interface{}, id int64, status order_domain.OrderStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockOrderService) CancelOrder(ctx interface{}, id int64, reason, cancelledBy string) error {
	args := m.Called(ctx, id, reason, cancelledBy)
	return args.Error(0)
}

func (m *MockOrderService) ConfirmOrder(ctx interface{}, id int64) (*order_domain.OrderResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.OrderResponse), args.Error(1)
}

func (m *MockOrderService) CreateCart(ctx interface{}, c *order_domain.Cart) (*order_domain.Cart, error) {
	args := m.Called(ctx, c)
	return args.Get(0).(*order_domain.Cart), args.Error(1)
}

func (m *MockOrderService) GetCart(ctx interface{}, customerID int64) (*order_domain.Cart, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).(*order_domain.Cart), args.Error(1)
}

func (m *MockOrderService) AddToCart(ctx interface{}, customerID int64, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	args := m.Called(ctx, customerID, item)
	return args.Get(0).(*order_domain.CartItem), args.Error(1)
}

func (m *MockOrderService) UpdateCartItem(ctx interface{}, customerID, itemID int64, quantity int) error {
	args := m.Called(ctx, customerID, itemID, quantity)
	return args.Error(0)
}

func (m *MockOrderService) RemoveFromCart(ctx interface{}, customerID, itemID int64) error {
	args := m.Called(ctx, customerID, itemID)
	return args.Error(0)
}

func (m *MockOrderService) ClearCart(ctx interface{}, customerID int64) error {
	args := m.Called(ctx, customerID)
	return args.Error(0)
}

func (m *MockOrderService) ApplyCoupon(ctx interface{}, couponCode string, customerID int64, orderID *int64) error {
	args := m.Called(ctx, couponCode, customerID, orderID)
	return args.Error(0)
}

func (m *MockOrderService) CreateCoupon(ctx interface{}, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	args := m.Called(ctx, c)
	return args.Get(0).(*order_domain.Coupon), args.Error(1)
}

func (m *MockOrderService) ListCoupons(ctx interface{}, filter order_domain.CouponFilter) ([]*order_domain.Coupon, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*order_domain.Coupon), args.Error(1)
}

func (m *MockOrderService) GetCoupon(ctx interface{}, code string) (*order_domain.Coupon, error) {
	args := m.Called(ctx, code)
	return args.Get(0).(*order_domain.Coupon), args.Error(1)
}

func (m *MockOrderService) UpdateCoupon(ctx interface{}, c *order_domain.Coupon) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockOrderService) DeleteCoupon(ctx interface{}, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockOrderService) CreateGiftCard(ctx interface{}, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	args := m.Called(ctx, g)
	return args.Get(0).(*order_domain.GiftCard), args.Error(1)
}

func (m *MockOrderService) CreateGroupOrder(ctx interface{}, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	args := m.Called(ctx, g)
	return args.Get(0).(*order_domain.GroupOrder), args.Error(1)
}

func (m *MockOrderService) GetGroupOrder(ctx interface{}, id int64) (*order_domain.GroupOrder, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.GroupOrder), args.Error(1)
}

func (m *MockOrderService) PlaceGroupOrder(ctx interface{}, groupOrderID int64) error {
	args := m.Called(ctx, groupOrderID)
	return args.Error(0)
}

func doReq(t *testing.T, app *fiber.App, method, path string, body interface{}) (int, []byte) {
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

func TestOrderController_InvalidJSON(t *testing.T) {
	app := fiber.New()
	h := &Controller{svc: nil}
	h.RegisterRoutes(app)

	// Invalid JSON body on POST endpoints that parse body before service call
	testPaths := []string{
		"/orders/",
		"/carts/",
		"/carts/items",
		"/coupons/",
		"/gift-cards/",
		"/gift-cards/purchase",
		"/group-orders/",
	}

	for _, path := range testPaths {
		code, _ := doReq(t, app, "POST", path, "{bad")
		assert.Equal(t, 400, code, "Path %s should return 400 for invalid JSON", path)
	}
}

func TestOrderController_ValidationBeforeService(t *testing.T) {
	app := fiber.New()
	h := &Controller{svc: nil}
	h.RegisterRoutes(app)

	// Get order - invalid ID (handler validates)
	code, _ := doReq(t, app, "GET", "/orders/abc", nil)
	assert.Equal(t, 400, code)

	// Get group order - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/group-orders/abc", nil)
	assert.Equal(t, 400, code)

	// Update order status - invalid ID (handler validates)
	code, _ = doReq(t, app, "PATCH", "/orders/abc", map[string]interface{}{"status": "CONFIRMED"})
	assert.Equal(t, 400, code)

	// Cancel order - invalid ID (handler validates)
	code, _ = doReq(t, app, "POST", "/orders/abc/cancel", map[string]interface{}{})
	assert.Equal(t, 400, code)

	// Confirm order - invalid ID (handler validates)
	code, _ = doReq(t, app, "POST", "/orders/abc/confirm", nil)
	assert.Equal(t, 400, code)

	// Cart - missing customer_id (handler validates)
	code, _ = doReq(t, app, "GET", "/carts/", nil)
	assert.Equal(t, 400, code)

	// Cart items - hits service
	// Full integration tests cover this path (build tag: integration)

	// Coupon - missing code hits service
	// Full integration tests cover this path (build tag: integration)

	// Gift card - hits service
	// Full integration tests cover this path (build tag: integration)

	// Group order routes are handled by separate GroupOrderHandler
	// Tested in handler tests
}

func TestOrderController_RoutesRegistered(t *testing.T) {
	app := fiber.New()
	h := &Controller{svc: nil}
	h.RegisterRoutes(app)

	// Test validation-only paths that don't require service calls
	testPaths := []struct {
		method string
		path   string
		body   interface{}
	}{
		{"POST", "/orders/", "{bad"},
		{"GET", "/orders/abc", nil},
		{"PATCH", "/orders/abc", map[string]interface{}{"status": "CONFIRMED"}},
		{"POST", "/orders/abc/cancel", map[string]interface{}{}},
		{"POST", "/orders/abc/confirm", nil},
		{"POST", "/carts/", "{bad"},
		{"POST", "/carts/items", "{bad"},
		{"GET", "/carts/", nil},
		{"POST", "/coupons/", "{bad"},
		{"POST", "/gift-cards/", "{bad"},
		{"POST", "/gift-cards/purchase", "{bad"},
		// Group order routes handled by separate GroupOrderHandler
	}

	for _, tc := range testPaths {
		code, _ := doReq(t, app, tc.method, tc.path, tc.body)
		// Should not be 404 (route not found) - will be 400 (validation) or 500 (nil service)
		assert.NotEqual(t, 404, code, "Path %s %s should be registered", tc.method, tc.path)
	}
}

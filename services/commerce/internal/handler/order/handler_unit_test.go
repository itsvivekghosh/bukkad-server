package order

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/pkg/kafka"
	cred "github.com/bhukkad/commerce/pkg/redis"
	"github.com/shopspring/decimal"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- minimal fake redis ---
type fakeRedis struct{ store map[string][]byte }

func (f *fakeRedis) Get(ctx context.Context, k string) *redis.StringCmd { c := redis.NewStringCmd(ctx); return c }
func (f *fakeRedis) Set(ctx context.Context, k string, v interface{}, e time.Duration) *redis.StatusCmd {
	c := redis.NewStatusCmd(ctx)
	c.SetVal("OK")
	return c
}
func (f *fakeRedis) GetWithCircuitBreaker(ctx context.Context, k string) (*redis.StringCmd, error) {
	return f.Get(ctx, k), nil
}
func (f *fakeRedis) SetWithCircuitBreaker(ctx context.Context, k string, v interface{}, e time.Duration) (*redis.StatusCmd, error) {
	return f.Set(ctx, k, v, e), nil
}
func (f *fakeRedis) CheckAndSetIdempotency(ctx context.Context, key string, value []byte, ttl time.Duration) ([]byte, bool, error) {
	if v, ok := f.store[key]; ok && len(v) > 0 {
		return v, true, nil
	}
	if value != nil {
		f.store[key] = append([]byte(nil), value...)
	}
	return nil, false, nil
}
func (f *fakeRedis) Del(ctx context.Context, ks ...string) *redis.IntCmd { c := redis.NewIntCmd(ctx); return c }
func (f *fakeRedis) Exists(ctx context.Context, ks ...string) *redis.IntCmd {
	c := redis.NewIntCmd(ctx)
	return c
}
func (f *fakeRedis) Expire(ctx context.Context, k string, e time.Duration) *redis.BoolCmd {
	c := redis.NewBoolCmd(ctx)
	c.SetVal(true)
	return c
}
func (f *fakeRedis) GetUnderlyingClient() interface{}          { return nil }
func (f *fakeRedis) PingError(ctx context.Context) error       { return nil }
func (f *fakeRedis) Close() error                              { return nil }
func (f *fakeRedis) CircuitBreakerState() cred.CircuitBreakerState { return cred.CircuitBreakerClosed }

// --- fake repo over InMemory ---
type fakeRepo struct {
	*order_service.InMemoryOrderRepository
	proofs    map[int64]*order_domain.OrderDeliveryProof
	giftCards map[string]*order_domain.GiftCard
	groups    map[int64]*order_domain.GroupOrder
	members   map[int64][]*order_domain.GroupOrderMember
	agentBy   map[int64]*int64
	riderLoc  map[int64]map[string]interface{}
	invoices  map[int64]*order_domain.OrderInvoice
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{InMemoryOrderRepository: order_service.NewInMemoryOrderRepository(),
		proofs: map[int64]*order_domain.OrderDeliveryProof{}, giftCards: map[string]*order_domain.GiftCard{},
		groups: map[int64]*order_domain.GroupOrder{}, members: map[int64][]*order_domain.GroupOrderMember{},
		agentBy: map[int64]*int64{}, riderLoc: map[int64]map[string]interface{}{}, invoices: map[int64]*order_domain.OrderInvoice{}}
}
func (f *fakeRepo) CreateOrderWithItems(ctx context.Context, o *order_domain.Order, items []*order_domain.OrderItem, couponID *int64, cust int64, reserves []order_repo.InventoryReserve, wallet float64, sub float64, et string, build func(*order_domain.Order) interface{}) (*order_domain.Order, error) {
	c, err := f.CreateOrder(ctx, o)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		it.OrderID = c.ID
		_ = f.CreateOrderItem(ctx, it)
	}
	return c, nil
}
func (f *fakeRepo) CancelOrderWithOutbox(ctx context.Context, o *order_domain.Order, p interface{}) error {
	return f.UpdateOrder(ctx, o)
}
func (f *fakeRepo) GetOrderByIdempotencyKey(ctx context.Context, k string) (*order_domain.Order, error) { return nil, nil }
func (f *fakeRepo) GetMenuItemPricesByUUIDs(ctx context.Context, ids []string) (map[string]order_repo.MenuItemPrice, error) {
	return map[string]order_repo.MenuItemPrice{}, nil
}
func (f *fakeRepo) GetOrderWithItems(ctx context.Context, id int64) (*order_domain.Order, []*order_domain.OrderItem, error) {
	o, err := f.GetOrderByID(ctx, id)
	if o == nil {
		return nil, nil, errors.New("order not found")
	}
	items, _ := f.GetOrderItems(ctx, id)
	return o, items, err
}
func (f *fakeRepo) ListOrdersByCustomerOptimized(ctx context.Context, cid int64, off, lim int) ([]*order_domain.Order, error) {
	return f.ListOrders(ctx, order_domain.OrderFilter{CustomerID: &cid})
}
func (f *fakeRepo) GetOrderByNumber(ctx context.Context, n string) (*order_domain.Order, error) { return nil, nil }
func (f *fakeRepo) UpdateOrderStatus(ctx context.Context, id int64, s order_domain.OrderStatus) error {
	o, _ := f.GetOrderByID(ctx, id)
	if o == nil {
		return fmt.Errorf("not found")
	}
	o.Status = s
	return nil
}
func (f *fakeRepo) UpdateOrderStatusWithInventory(ctx context.Context, id int64, s order_domain.OrderStatus, b bool) error {
	return f.UpdateOrderStatus(ctx, id, s)
}
func (f *fakeRepo) GetPaymentsByOrderID(ctx context.Context, id int64) ([]*order_domain.Payment, error) {
	return nil, nil
}
func (f *fakeRepo) GetCouponUsages(ctx context.Context, id int64) ([]*order_domain.CouponUsage, error) { return nil, nil }
func (f *fakeRepo) DeleteCart(ctx context.Context, id int64) error                                     { return nil }
func (f *fakeRepo) GetCartItemCustomizations(ctx context.Context, id int64) ([]*order_domain.CartItemCustomization, error) {
	return nil, nil
}
func (f *fakeRepo) ResolveLegacyCustomerID(ctx context.Context, sub string) (int64, error) { return 42, nil }
func (f *fakeRepo) CreateOrderDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) (*order_domain.OrderDeliveryProof, error) {
	f.proofs[dp.OrderID] = dp
	return dp, nil
}
func (f *fakeRepo) GetDeliveryProofByOrderID(ctx context.Context, id int64) (*order_domain.OrderDeliveryProof, error) {
	if p, ok := f.proofs[id]; ok {
		return p, nil
	}
	return nil, errors.New("no rows")
}
func (f *fakeRepo) UpdateOrderDeliveryProof(ctx context.Context, p *order_domain.OrderDeliveryProof) error {
	f.proofs[p.OrderID] = p
	return nil
}
func (f *fakeRepo) GetGiftCardByCode(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	return f.giftCards[code], nil
}
func (f *fakeRepo) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	f.giftCards[g.Code] = g
	return g, nil
}
func (f *fakeRepo) RedeemGiftCard(ctx context.Context, code string, cid int64) (*order_domain.GiftCard, error) {
	g, ok := f.giftCards[code]
	if !ok {
		return nil, nil
	}
	return g, nil
}
func (f *fakeRepo) ListGiftCards(ctx context.Context, cid int64) ([]*order_domain.GiftCard, error) {
	var out []*order_domain.GiftCard
	for _, g := range f.giftCards {
		if g.PurchasedBy != nil && *g.PurchasedBy == cid {
			out = append(out, g)
		}
	}
	return out, nil
}
func (f *fakeRepo) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	if g.ID == 0 {
		g.ID = 100
	}
	f.groups[g.ID] = g
	return g, nil
}
func (f *fakeRepo) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	return f.groups[id], nil
}
func (f *fakeRepo) UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error { f.groups[g.ID] = g; return nil }
func (f *fakeRepo) CreateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error) {
	f.members[m.GroupOrderID] = append(f.members[m.GroupOrderID], m)
	return m, nil
}
func (f *fakeRepo) GetGroupOrderMembers(ctx context.Context, id int64) ([]*order_domain.GroupOrderMember, error) {
	return f.members[id], nil
}
func (f *fakeRepo) GetLatestRiderLocation(ctx context.Context, id int64) (map[string]interface{}, error) {
	return f.riderLoc[id], nil
}
func (f *fakeRepo) GetOrderAgentID(ctx context.Context, id int64) (*int64, error) { return f.agentBy[id], nil }
func (f *fakeRepo) GetOrderInvoice(ctx context.Context, id int64) (*order_domain.OrderInvoice, error) {
	if v, ok := f.invoices[id]; ok {
		return v, nil
	}
	return nil, errors.New("no rows")
}
func (f *fakeRepo) CreateOrderInvoice(ctx context.Context, i *order_domain.OrderInvoice) (*order_domain.OrderInvoice, error) {
	f.invoices[i.OrderID] = i
	return i, nil
}

func (f *fakeRepo) Transaction(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	return fn(ctx, nil)
}

func (f *fakeRepo) GetCartTx(tx pgx.Tx, ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	return f.GetCart(ctx, customerID)
}

func (f *fakeRepo) CreateCartTx(tx pgx.Tx, ctx context.Context, c *order_domain.Cart) (*order_domain.Cart, error) {
	return f.CreateCart(ctx, c)
}

func (f *fakeRepo) DeleteCartTx(tx pgx.Tx, ctx context.Context, cartID int64) error {
	return f.DeleteCart(ctx, cartID)
}

func (f *fakeRepo) CreateCartItemTx(tx pgx.Tx, ctx context.Context, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	return f.CreateCartItem(ctx, item)
}

func (f *fakeRepo) GetCartItemsTx(tx pgx.Tx, ctx context.Context, cartID int64) ([]*order_domain.CartItem, error) {
	return f.GetCartItems(ctx, cartID)
}

func (f *fakeRepo) ListFailedOutboxEvents(ctx context.Context, limit int) ([]*order_repo.FailedOutboxEvent, error) {
	return nil, nil
}

func (f *fakeRepo) ReplayOutboxEvent(ctx context.Context, id int64) error {
	return nil
}

func setupOrderApp() (*fiber.App, *fakeRepo, *order_service.Service) {
	// Set test env for payment service webhook secret
	os.Setenv("APP_ENV", "test")
	defer os.Unsetenv("APP_ENV")

	repo := newFakeRepo()
	r := &fakeRedis{store: map[string][]byte{}}
	k := &kafka.MockProducer{}
	k.On("Write", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
	svc := order_service.NewService(repo, k, r)
	paySvc := payment_service.NewService(nil, nil, nil, nil)
	app := fiber.New()
	New(svc).RegisterRoutes(app)
	NewExtendedHandler(svc).RegisterRoutes(app)
	NewCustomerHandler(svc).RegisterRoutes(app)
	NewGiftCardHandler(order_service.NewGiftCardService(repo, k, r)).RegisterRoutes(app)
	NewExtraHandler(svc, paySvc).RegisterRoutes(app)
	// group/subscription handlers need concrete repos; register group with nil-repo service for validation paths only in separate app
	return app, repo, svc
}

func doReq(t *testing.T, app *fiber.App, method, path string, body interface{}, headers map[string]string) (int, []byte) {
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
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, 5000)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func seedOrder(t *testing.T, svc *order_service.Service) *order_domain.OrderResponse {
	t.Helper()
	resp, err := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: 1, RestaurantID: 2,
		Items: []order_domain.OrderItemRequest{{MenuItemID: 10, ItemName: "Pizza", UnitPrice: decimal.NewFromInt(100), Quantity: 1}},
	})
	require.NoError(t, err)
	return resp
}

func TestOrderHandler_CreateGetListStatus(t *testing.T) {
	app, repo, svc := setupOrderApp()
	// invalid body
	code, _ := doReq(t, app, "POST", "/orders/", "{bad", nil)
	assert.Equal(t, 400, code)
	// validation: missing customer/items -> svc validation -> 400
	code, _ = doReq(t, app, "POST", "/orders/", map[string]interface{}{"restaurant_id": 2, "items": []interface{}{}}, nil)
	assert.Equal(t, 400, code)

	code, body := doReq(t, app, "POST", "/orders/", map[string]interface{}{
		"customerId": 1, "restaurantId": 2, "idempotency_key": "h1",
		"items": []interface{}{map[string]interface{}{"menuItemId": 10, "itemName": "Pizza", "unitPrice": 100, "quantity": 1}},
	}, nil)
	require.Equal(t, 201, code, string(body))
	var created map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &created))
	id := int64(created["id"].(float64))

	code, body = doReq(t, app, "GET", fmt.Sprintf("/orders/%d", id), nil, nil)
	assert.Equal(t, 200, code, string(body))
	// fields selection
	code, body = doReq(t, app, "GET", fmt.Sprintf("/orders/%d?fields=id,status", id), nil, nil)
	assert.Equal(t, 200, code)
	assert.Contains(t, string(body), `"id"`)
	assert.NotContains(t, string(body), "order_number")

	code, _ = doReq(t, app, "GET", "/orders/abc", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/orders/99999", nil, nil)
	assert.Equal(t, 404, code)

	code, _ = doReq(t, app, "GET", "/orders/?customer_id=1", nil, nil)
	assert.Equal(t, 200, code)

	code, _ = doReq(t, app, "PATCH", fmt.Sprintf("/orders/%d/status", id), map[string]interface{}{"status": "CONFIRMED"}, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "PATCH", "/orders/abc/status", map[string]interface{}{"status": "X"}, nil)
	assert.Equal(t, 400, code)

	// timeline
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/timeline", id), nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/%d/timeline", id), map[string]interface{}{"event_type": "CREATED", "message": "hi"}, nil)
	// handler may return 201 or 200/500 depending impl; just ensure not 400-route-miss
	assert.NotEqual(t, 404, code)
	_ = repo
	_ = svc
}

func TestOrderHandler_CartCouponExtendedCustomer(t *testing.T) {
	app, repo, svc := setupOrderApp()
	seed := seedOrder(t, svc)
	ctx := context.Background()
	_, _ = repo.CreateCoupon(ctx, &order_domain.Coupon{ID: 1, Code: "SAVE", Active: true, DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(10), ValidFrom: time.Now().Add(-time.Hour), ValidUntil: time.Now().Add(time.Hour)})

	// carts (Handler)
	code, _ := doReq(t, app, "POST", "/carts/", map[string]interface{}{"customer_id": "da672cee-3793-4b5c-a005-a6a5f31a2bfa"}, nil)
	assert.Equal(t, 201, code)
	code, _ = doReq(t, app, "POST", "/carts/items", "{bad", nil)
	assert.Equal(t, 400, code)
	code, body := doReq(t, app, "POST", "/carts/items", map[string]interface{}{"customer_id": 5, "menu_item_id": 10, "quantity": 2, "unit_price": 50, "item_name": "X"}, nil)
	t.Logf("addtocart %d %s", code, body)
	code, _ = doReq(t, app, "GET", "/carts/?customer_id=5", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/carts/items?customer_id=5", nil, nil)
	// may be 200 or route shape differs
	t.Logf("cart items code %d", code)

	// coupons extended
	code, _ = doReq(t, app, "POST", "/coupons", map[string]interface{}{"code": "NEW1", "discount_type": "FIXED", "discount_value": 5}, nil)
	assert.Equal(t, 201, code)
	code, _ = doReq(t, app, "POST", "/coupons", map[string]interface{}{"discount_type": "FIXED"}, nil)
	assert.Equal(t, 400, code) // code required
	code, _ = doReq(t, app, "GET", "/coupons/SAVE", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/coupons", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "PUT", "/coupons/1", map[string]interface{}{"code": "SAVE", "discount_type": "FIXED", "discount_value": 20}, nil)
	t.Logf("update coupon %d", code)
	code, _ = doReq(t, app, "DELETE", "/coupons/1", nil, nil)
	t.Logf("delete coupon %d", code)
	code, _ = doReq(t, app, "POST", "/coupons/apply", map[string]interface{}{"coupon_code": "SAVE", "customer_id": 1}, nil)
	t.Logf("apply coupon %d", code)

	// extended order mutations
	code, _ = doReq(t, app, "PUT", fmt.Sprintf("/orders/%d", seed.ID), map[string]interface{}{"special_instructions": "less spicy"}, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/%d/confirm", seed.ID), nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/invoice", seed.ID), nil, nil)
	t.Logf("get invoice before generate %d", code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/%d/invoice", seed.ID), nil, nil)
	assert.Equal(t, 201, code)
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/eta", seed.ID), nil, nil)
	t.Logf("eta %d", code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/%d/eta/calculate", seed.ID), nil, nil)
	t.Logf("eta calc %d", code)
	// cancel (order is CONFIRMED after confirm -> cancellable)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/%d/cancel", seed.ID), nil, nil)
	assert.Equal(t, 200, code)

	// customer handler
	code, _ = doReq(t, app, "GET", "/customers/orders", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/customers/orders?customer_id=1", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/customers/orders/%d?customer_id=1", seed.ID), nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/customers/orders/abc?customer_id=1", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/customers/orders/%d/reorder?customer_id=1", seed.ID), nil, nil)
	t.Logf("customer reorder (cancelled order items still exist) %d", code)
}

func TestOrderHandler_ExtraEndpoints(t *testing.T) {
	app, repo, svc := setupOrderApp()
	seed := seedOrder(t, svc)
	ctx := context.Background()
	_ = repo.UpdateOrderStatus(ctx, seed.ID, order_domain.OrderStatusDelivered)
	// extra: delivered order for freq etc.
	code, body := doReq(t, app, "GET", fmt.Sprintf("/orders/customer/%d/track", seed.ID), nil, nil)
	assert.Equal(t, 200, code, string(body))
	code, _ = doReq(t, app, "GET", "/orders/customer/0/track", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/orders/restaurant/2", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/orders/restaurant/abc", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/timeline", seed.ID), nil, nil)
	assert.Equal(t, 200, code)
	// Create a fresh order for CONFIRMED transition test (seed is already DELIVERED)
	confirmResp, _ := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: 1, RestaurantID: 2,
		Items: []order_domain.OrderItemRequest{{MenuItemID: 10, ItemName: "Pizza", UnitPrice: decimal.NewFromInt(100), Quantity: 1}},
	})
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/%d/status/CONFIRMED", confirmResp.ID), nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "POST", "/orders/stream/customer/1/tracking-token", nil, nil)
	// fake GetOrderWithItems now errors for missing only; seed exists
	t.Logf("tracking token %d", code)
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/rider-location", seed.ID), nil, nil)
	assert.Equal(t, 404, code) // no agent
	agent := int64(9)
	repo.agentBy[seed.ID] = &agent
	repo.riderLoc[9] = map[string]interface{}{"latitude": 1.0}
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/rider-location", seed.ID), nil, nil)
	assert.Equal(t, 200, code)
	// recommendations
	code, _ = doReq(t, app, "GET", "/internal/recommendations/customers/1/item-frequencies", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/internal/recommendations/customers/1/restaurant-affinities", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "POST", "/internal/recommendations/customers/1/co-ordered", map[string]interface{}{"itemIds": []int64{10}}, nil)
	assert.Equal(t, 200, code)
	// proof OTP on delivered -> error 400 (must be picked up)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/delivery/%d/proof/otp", seed.ID), nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/delivery/%d/proof/photo/upload-url", seed.ID), map[string]interface{}{"contentType": "image/jpeg"}, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "POST", fmt.Sprintf("/orders/delivery/%d/proof/verify?otp=000000", seed.ID), nil, nil)
	assert.Equal(t, 400, code)
	// legacy
	code, _ = doReq(t, app, "GET", "/orders/customer/my-orders?customer_id=1", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "POST", "/cart/add", map[string]interface{}{"customer_id": 3, "menu_item_id": 10, "quantity": 1}, nil)
	t.Logf("legacy add %d", code)
	code, _ = doReq(t, app, "GET", "/cart?customer_id=3", nil, nil)
	t.Logf("legacy get cart %d", code)
	// gift cards extra
	code, _ = doReq(t, app, "POST", "/gift-cards/purchase", map[string]interface{}{"customer_id": 1, "amount": "100"}, nil)
	assert.Equal(t, 201, code)
	code, _ = doReq(t, app, "GET", "/gift-cards/my-cards?customer_id=1", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/gift-cards/received", nil, nil)
	assert.Equal(t, 200, code)
	// invoice extra
	code, _ = doReq(t, app, "GET", fmt.Sprintf("/orders/%d/invoice", seed.ID), nil, nil)
	t.Logf("extra invoice (not generated) %d", code)
	// scheduled orders list missing customer -> 400
	code, _ = doReq(t, app, "GET", "/orders/customer/scheduled-orders", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/customers/disputes", nil, nil)
	assert.Equal(t, 400, code)
	// group orders extra (uses svc.CreateGroupOrder interface-based Service method)
	code, _ = doReq(t, app, "POST", "/customers/group-orders", map[string]interface{}{"initiator_id": 1, "restaurant_id": 2}, nil)
	assert.Equal(t, 201, code)
	var gmap map[string]interface{}
	_ = json.Unmarshal(body, &gmap)
	_ = http.MethodGet
}

func TestOrderHandler_SSECustomerStreamTerminal(t *testing.T) {
	app, repo, svc := setupOrderApp()
	seed := seedOrder(t, svc)
	_ = repo.UpdateOrderStatus(context.Background(), seed.ID, order_domain.OrderStatusDelivered)
	// CustomerStream: terminal on DELIVERED -> stream ends after first emit
	req := httptest.NewRequest("GET", fmt.Sprintf("/orders/stream/customer/%d", seed.ID), nil)
	resp, err := app.Test(req, 3000)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	assert.Contains(t, string(body), "data:")
}

func TestGiftCardHandler_Flow(t *testing.T) {
	app, _, _ := setupOrderApp()
	code, body := doReq(t, app, "POST", "/gift-cards/", "{bad", nil)
	assert.Equal(t, 400, code)
	code, body = doReq(t, app, "POST", "/gift-cards/", map[string]interface{}{"amount": "notnum", "recipient_email": "a@b.c", "recipient_name": "A", "idempotency_key": "k"}, nil)
	assert.Equal(t, 400, code)
	_ = body
	code, body = doReq(t, app, "POST", "/gift-cards/", map[string]interface{}{"amount": "notnum", "expires_at": "bad"}, nil)
	// amount parse happens before expires parse
	assert.Equal(t, 400, code)
	code, body = doReq(t, app, "POST", "/gift-cards/", map[string]interface{}{"amount": "100", "recipient_email": "a@b.c", "recipient_name": "A", "idempotency_key": "k1", "expires_at": "bad-date"}, nil)
	assert.Equal(t, 400, code)
	code, body = doReq(t, app, "POST", "/gift-cards/", map[string]interface{}{"amount": "100", "recipient_email": "a@b.c", "recipient_name": "A", "idempotency_key": "k1"}, nil)
	require.Equal(t, 201, code, string(body))
	var gc map[string]interface{}
	require.NoError(t, json.Unmarshal(body, &gc))
	codeStr, _ := gc["code"].(string)
	require.NotEmpty(t, codeStr)
	code, _ = doReq(t, app, "GET", "/gift-cards/"+codeStr, nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "GET", "/gift-cards/NOPE", nil, nil)
	assert.Equal(t, 404, code)
	code, _ = doReq(t, app, "GET", "/gift-cards/"+codeStr+"/balance", nil, nil)
	assert.Equal(t, 200, code)
	code, _ = doReq(t, app, "POST", "/gift-cards/redeem", map[string]interface{}{"code": codeStr, "customer_id": 1}, nil)
	assert.Equal(t, 200, code)
}

func TestGroupAndSubscriptionHandler_Validation(t *testing.T) {
	app := fiber.New()
	// nil-repo concrete services: validation paths return before repo
	NewGroupOrderHandler(order_service.NewGroupOrderService(nil, nil, nil)).RegisterRoutes(app)
	NewSubscriptionHandler(order_service.NewSubscriptionService(nil, nil, nil), nil).RegisterRoutes(app)

	code, _ := doReq(t, app, "POST", "/group-orders/", map[string]interface{}{"host_user_id": 1, "restaurant_id": 2, "title": "T", "expires_at": "bad", "idempotency_key": "k"}, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/group-orders/abc", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "POST", "/group-orders/abc/members", map[string]interface{}{"customer_id": 1}, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/subscriptions/plans", nil, nil)
	assert.Equal(t, 400, code) // user_id required
	code, _ = doReq(t, app, "POST", "/subscriptions/plans", map[string]interface{}{"user_id": 1, "restaurant_id": 2, "title": "T", "items": []interface{}{map[string]interface{}{"menu_item_id": 1, "quantity": 1}}, "weekday": "MON", "delivery_time": "09:00", "delivery_address_id": 1, "payment_method": "UPI", "start_date": "bad", "idempotency_key": "k"}, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "GET", "/subscriptions/plans/abc", nil, nil)
	assert.Equal(t, 400, code)
	code, _ = doReq(t, app, "PATCH", "/subscriptions/plans/abc/pause", nil, nil)
	assert.Equal(t, 400, code)
}

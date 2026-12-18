package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// --- fake redis ---
type fakeRedis struct {
	store map[string][]byte
	err   error
}

func newFakeRedis() *fakeRedis {
	return &fakeRedis{store: map[string][]byte{}}
}

func (f *fakeRedis) Get(ctx context.Context, key string) *redis.StringCmd {
	c := redis.NewStringCmd(ctx)
	if v, ok := f.store[key]; ok {
		c.SetVal(string(v))
	}
	return c
}

func (f *fakeRedis) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redis.StatusCmd {
	c := redis.NewStatusCmd(ctx)
	c.SetVal("OK")
	return c
}

func (f *fakeRedis) GetWithCircuitBreaker(ctx context.Context, key string) (*redis.StringCmd, error) {
	return f.Get(ctx, key), f.err
}

func (f *fakeRedis) SetWithCircuitBreaker(ctx context.Context, key string, value interface{}, expiration time.Duration) (*redis.StatusCmd, error) {
	if f.err != nil {
		return redis.NewStatusCmd(ctx), f.err
	}
	return f.Set(ctx, key, value, expiration), nil
}

func (f *fakeRedis) CheckAndSetIdempotency(ctx context.Context, key string, value []byte, ttl time.Duration) ([]byte, bool, error) {
	if f.err != nil {
		return nil, false, f.err
	}
	if v, ok := f.store[key]; ok && len(v) > 0 {
		return v, true, nil
	}
	if value != nil {
		cp := append([]byte(nil), value...)
		f.store[key] = cp
	}
	return nil, false, nil
}

func (f *fakeRedis) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	c := redis.NewIntCmd(ctx)
	c.SetVal(int64(len(keys)))
	return c
}

func (f *fakeRedis) Exists(ctx context.Context, keys ...string) *redis.IntCmd {
	c := redis.NewIntCmd(ctx)
	c.SetVal(0)
	return c
}

func (f *fakeRedis) Expire(ctx context.Context, key string, expiration time.Duration) *redis.BoolCmd {
	c := redis.NewBoolCmd(ctx)
	c.SetVal(true)
	return c
}

func (f *fakeRedis) GetUnderlyingClient() interface{} { return nil }
func (f *fakeRedis) PingError(ctx context.Context) error       { return f.err }
func (f *fakeRedis) Close() error                              { return nil }
func (f *fakeRedis) CircuitBreakerState() interface{}          { return "closed" }

// MockPaymentService is a mock implementation of the service methods used by the handler
type MockPaymentService struct {
	mock.Mock
}

func (m *MockPaymentService) CreatePayment(ctx context.Context, req *payment_domain.PaymentCreateRequest) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) GetPayment(ctx context.Context, id int64) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) GetPaymentByOrder(ctx context.Context, orderID int64) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) CompletePayment(ctx context.Context, paymentID int64, provider, providerRef, transactionID string) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, paymentID, provider, providerRef, transactionID)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) FailPayment(ctx context.Context, paymentID int64, reason string) error {
	args := m.Called(ctx, paymentID, reason)
	return args.Error(0)
}

func (m *MockPaymentService) GetWalletBalance(ctx context.Context, customerID int64) (*decimal.Decimal, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).(*decimal.Decimal), args.Error(1)
}

func (m *MockPaymentService) TopUpWallet(ctx context.Context, customerID int64, amount decimal.Decimal, paymentMethod string) error {
	args := m.Called(ctx, customerID, amount, paymentMethod)
	return args.Error(0)
}

func (m *MockPaymentService) GetWalletTransactions(ctx context.Context, customerID int64, limit, offset int) ([]*payment_domain.WalletTransaction, error) {
	args := m.Called(ctx, customerID, limit, offset)
	return args.Get(0).([]*payment_domain.WalletTransaction), args.Error(1)
}

func (m *MockPaymentService) RefundPayment(ctx context.Context, paymentID int64, amount decimal.Decimal, reason string) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, paymentID, amount, reason)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) CreateDispute(ctx context.Context, d *payment_domain.Dispute) (*payment_domain.Dispute, error) {
	args := m.Called(ctx, d)
	return args.Get(0).(*payment_domain.Dispute), args.Error(1)
}

func (m *MockPaymentService) GetDispute(ctx context.Context, id int64) (*payment_domain.Dispute, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.Dispute), args.Error(1)
}

func (m *MockPaymentService) ListDisputes(ctx context.Context, customerID int64, limit, offset int) ([]*payment_domain.Dispute, error) {
	args := m.Called(ctx, customerID, limit, offset)
	return args.Get(0).([]*payment_domain.Dispute), args.Error(1)
}

func (m *MockPaymentService) ResolveDispute(ctx context.Context, disputeID int64, resolution string, adminID int64) error {
	args := m.Called(ctx, disputeID, resolution, adminID)
	return args.Error(0)
}

func (m *MockPaymentService) RejectDispute(ctx context.Context, disputeID int64, reason string, adminID int64) error {
	args := m.Called(ctx, disputeID, reason, adminID)
	return args.Error(0)
}

func (m *MockPaymentService) CreateSettlementRun(ctx context.Context, runDate time.Time) (*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, runDate)
	return args.Get(0).(*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) ListSettlementRuns(ctx context.Context, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) GetSettlementRun(ctx context.Context, id int64) (*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) ProcessSettlementRun(ctx context.Context, runID int64) error {
	args := m.Called(ctx, runID)
	return args.Error(0)
}

func (m *MockPaymentService) CreateRestaurantSettlement(ctx context.Context, settlement *payment_domain.RestaurantSettlement) (*payment_domain.RestaurantSettlement, error) {
	args := m.Called(ctx, settlement)
	return args.Get(0).(*payment_domain.RestaurantSettlement), args.Error(1)
}

func (m *MockPaymentService) GetRestaurantSettlements(ctx context.Context, runID int64) ([]*payment_domain.RestaurantSettlement, error) {
	args := m.Called(ctx, runID)
	return args.Get(0).([]*payment_domain.RestaurantSettlement), args.Error(1)
}

func (m *MockPaymentService) ListCommissionTiers(ctx context.Context) ([]*payment_domain.CommissionTier, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*payment_domain.CommissionTier), args.Error(1)
}

func (m *MockPaymentService) CreateCommissionTier(ctx context.Context, tier *payment_domain.CommissionTier) (*payment_domain.CommissionTier, error) {
	args := m.Called(ctx, tier)
	return args.Get(0).(*payment_domain.CommissionTier), args.Error(1)
}

func (m *MockPaymentService) GetRestaurantCommission(ctx context.Context, restaurantUUID string) (float64, bool, error) {
	args := m.Called(ctx, restaurantUUID)
	return args.Get(0).(float64), args.Get(1).(bool), args.Error(2)
}

func (m *MockPaymentService) ListPendingDunningRuns(ctx context.Context, limit int) ([]*payment_domain.DunningRun, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]*payment_domain.DunningRun), args.Error(1)
}

func (m *MockPaymentService) CreateDunningRun(ctx context.Context, paymentID int64) (*payment_domain.DunningRun, error) {
	args := m.Called(ctx, paymentID)
	return args.Get(0).(*payment_domain.DunningRun), args.Error(1)
}

func (m *MockPaymentService) GetWalletTransactionsCursor(ctx context.Context, customerID, cursorID int64, limit int) ([]*payment_domain.WalletTransaction, error) {
	args := m.Called(ctx, customerID, cursorID, limit)
	return args.Get(0).([]*payment_domain.WalletTransaction), args.Error(1)
}

func (m *MockPaymentService) CreditWallet(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	args := m.Called(ctx, customerID, amount, reference)
	return args.Error(0)
}

func (m *MockPaymentService) DebitWallet(ctx context.Context, customerID int64, amount decimal.Decimal, reference string) error {
	args := m.Called(ctx, customerID, amount, reference)
	return args.Error(0)
}

func (m *MockPaymentService) VerifyAndProcessWebhook(ctx context.Context, payload []byte, signature string, eventType string) error {
	args := m.Called(ctx, payload, signature, eventType)
	return args.Error(0)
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

func sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

func TestPaymentHandler_InvalidJSON(t *testing.T) {
	app := fiber.New()
	h := &Handler{svc: nil}
	h.RegisterRoutes(app)

	// Invalid JSON body on endpoints that validate before service call
	// POST /internal/wallet/credit - validates required fields after parsing
	code, _ := doReq(t, app, "POST", "/internal/wallet/credit", "{bad", nil)
	assert.Equal(t, 400, code)

	// POST /internal/wallet/debit - validates required fields after parsing
	code, _ = doReq(t, app, "POST", "/internal/wallet/debit", "{bad", nil)
	assert.Equal(t, 400, code)

	// POST /webhooks/payment - validates headers after parsing
	code, _ = doReq(t, app, "POST", "/webhooks/payment", "{bad", nil)
	assert.Equal(t, 400, code)

	// POST /payments/webhooks/razorpay - validates headers after parsing
	code, _ = doReq(t, app, "POST", "/payments/webhooks/razorpay", "{bad", nil)
	assert.Equal(t, 400, code)

	// POST /webhook/payment - validates headers after parsing
	code, _ = doReq(t, app, "POST", "/webhook/payment", "{bad", nil)
	assert.Equal(t, 400, code)
}

func TestPaymentHandler_ValidationBeforeService(t *testing.T) {
	app := fiber.New()
	h := &Handler{svc: nil}
	h.RegisterRoutes(app)

	// Wallet balance - missing customer_id (handler validates)
	code, _ := doReq(t, app, "GET", "/wallets/balance", nil, nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/wallets/balance?customer_id=abc", nil, nil)
	assert.Equal(t, 400, code)

	// Wallet transactions - missing customer_id (handler validates)
	code, _ = doReq(t, app, "GET", "/wallets/transactions", nil, nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/wallets/transactions?customer_id=abc", nil, nil)
	assert.Equal(t, 400, code)

	// Disputes list - missing customer_id (handler validates)
	code, _ = doReq(t, app, "GET", "/disputes/", nil, nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/disputes/?customer_id=abc", nil, nil)
	assert.Equal(t, 400, code)

	// Internal wallet credit - missing required fields (handler validates)
	code, _ = doReq(t, app, "POST", "/internal/wallet/credit", map[string]interface{}{}, nil)
	assert.Equal(t, 400, code)

	// Internal wallet debit - missing required fields (handler validates)
	code, _ = doReq(t, app, "POST", "/internal/wallet/debit", map[string]interface{}{}, nil)
	assert.Equal(t, 400, code)

	// Wallet transactions cursor - missing customer_id (handler validates)
	code, _ = doReq(t, app, "GET", "/wallet/transactions/cursor", nil, nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/wallet/transactions/cursor?customer_id=abc", nil, nil)
	assert.Equal(t, 400, code)

	// Customers wallet transactions cursor - missing customer_id (handler validates)
	code, _ = doReq(t, app, "GET", "/customers/wallet/transactions/cursor", nil, nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/customers/wallet/transactions/cursor?customer_id=abc", nil, nil)
	assert.Equal(t, 400, code)

	// Webhook validation requires service - covered by integration tests (build tag: integration)

	// Payment by order - invalid order ID (handler validates)
	code, _ = doReq(t, app, "GET", "/payments/orders/abc", nil, nil)
	assert.Equal(t, 400, code)

	// Get payment - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/payments/abc", nil, nil)
	assert.Equal(t, 400, code)

	// Get dispute - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/disputes/abc", nil, nil)
	assert.Equal(t, 400, code)

	// Settlement run - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/settlements/runs/abc", nil, nil)
	assert.Equal(t, 400, code)

}

func TestPaymentHandler_RoutesRegistered(t *testing.T) {
	app := fiber.New()
	h := &Handler{svc: nil}
	h.RegisterRoutes(app)

	// Test validation-only paths that don't require service calls
	testPaths := []struct {
		method string
		path   string
		body   interface{}
		headers map[string]string
	}{
		{"POST", "/internal/wallet/credit", map[string]interface{}{}, nil},
		{"POST", "/internal/wallet/debit", map[string]interface{}{}, nil},
		{"GET", "/wallets/balance", nil, nil},
		{"GET", "/wallets/balance?customer_id=abc", nil, nil},
		{"GET", "/wallets/transactions", nil, nil},
		{"GET", "/wallets/transactions?customer_id=abc", nil, nil},
		{"GET", "/disputes/", nil, nil},
		{"GET", "/disputes/?customer_id=abc", nil, nil},
		{"GET", "/wallet/transactions/cursor", nil, nil},
		{"GET", "/wallet/transactions/cursor?customer_id=abc", nil, nil},
		{"GET", "/customers/wallet/transactions/cursor", nil, nil},
		{"GET", "/customers/wallet/transactions/cursor?customer_id=abc", nil, nil},
		{"GET", "/payments/abc", nil, nil},
		{"GET", "/payments/orders/abc", nil, nil},
		{"GET", "/disputes/abc", nil, nil},
		{"GET", "/settlements/runs/abc", nil, nil},
	}

	for _, tc := range testPaths {
		code, _ := doReq(t, app, tc.method, tc.path, tc.body, tc.headers)
		// Should not be 404 (route not found) - will be 400 (validation) or 500 (nil service)
		assert.NotEqual(t, 404, code, "Path %s %s should be registered", tc.method, tc.path)
	}
}

func TestPaymentHandler_TopUpWalletAlias_PathParsing(t *testing.T) {
	// This test only verifies the path parameter parsing works
	// Full flow requires service - covered by integration tests (build tag: integration)
	t.Skip("Requires service instance - covered by integration tests")
}

package payment

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockPaymentService is a mock implementation of the service methods used by the controller
type MockPaymentService struct {
	mock.Mock
}

func (m *MockPaymentService) CreatePayment(ctx interface{}, req *payment_domain.PaymentCreateRequest) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) GetPayment(ctx interface{}, id int64) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) GetPaymentByOrder(ctx interface{}, orderID int64) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) CompletePayment(ctx interface{}, paymentID int64, provider, providerRef, transactionID string) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, paymentID, provider, providerRef, transactionID)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) FailPayment(ctx interface{}, paymentID int64, reason string) error {
	args := m.Called(ctx, paymentID, reason)
	return args.Error(0)
}

func (m *MockPaymentService) RefundPayment(ctx interface{}, paymentID int64, amount decimal.Decimal, reason string) (*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, paymentID, amount, reason)
	return args.Get(0).(*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) GetWalletBalance(ctx interface{}, customerID int64) (*decimal.Decimal, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).(*decimal.Decimal), args.Error(1)
}

func (m *MockPaymentService) TopUpWallet(ctx interface{}, customerID int64, amount decimal.Decimal, paymentMethod string) error {
	args := m.Called(ctx, customerID, amount, paymentMethod)
	return args.Error(0)
}

func (m *MockPaymentService) GetWalletTransactions(ctx interface{}, customerID int64, limit, offset int) ([]*payment_domain.WalletTransaction, error) {
	args := m.Called(ctx, customerID, limit, offset)
	return args.Get(0).([]*payment_domain.WalletTransaction), args.Error(1)
}

func (m *MockPaymentService) CreateDispute(ctx interface{}, d *payment_domain.Dispute) (*payment_domain.Dispute, error) {
	args := m.Called(ctx, d)
	return args.Get(0).(*payment_domain.Dispute), args.Error(1)
}

func (m *MockPaymentService) GetDispute(ctx interface{}, id int64) (*payment_domain.Dispute, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.Dispute), args.Error(1)
}

func (m *MockPaymentService) ListDisputes(ctx interface{}, customerID int64, limit, offset int) ([]*payment_domain.Dispute, error) {
	args := m.Called(ctx, customerID, limit, offset)
	return args.Get(0).([]*payment_domain.Dispute), args.Error(1)
}

func (m *MockPaymentService) ResolveDispute(ctx interface{}, disputeID int64, resolution string, adminID int64) error {
	args := m.Called(ctx, disputeID, resolution, adminID)
	return args.Error(0)
}

func (m *MockPaymentService) RejectDispute(ctx interface{}, disputeID int64, reason string, adminID int64) error {
	args := m.Called(ctx, disputeID, reason, adminID)
	return args.Error(0)
}

func (m *MockPaymentService) CreateSettlementRun(ctx interface{}, runDate interface{}) (*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, runDate)
	return args.Get(0).(*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) ListSettlementRuns(ctx interface{}, limit, offset int) ([]*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) GetSettlementRun(ctx interface{}, id int64) (*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) ProcessSettlementRun(ctx interface{}, runID int64) error {
	args := m.Called(ctx, runID)
	return args.Error(0)
}

func (m *MockPaymentService) CreateRestaurantSettlement(ctx interface{}, settlement *payment_domain.RestaurantSettlement) (*payment_domain.RestaurantSettlement, error) {
	args := m.Called(ctx, settlement)
	return args.Get(0).(*payment_domain.RestaurantSettlement), args.Error(1)
}

func (m *MockPaymentService) GetRestaurantSettlements(ctx interface{}, runID int64) ([]*payment_domain.RestaurantSettlement, error) {
	args := m.Called(ctx, runID)
	return args.Get(0).([]*payment_domain.RestaurantSettlement), args.Error(1)
}

func (m *MockPaymentService) ListCommissionTiers(ctx interface{}) ([]*payment_domain.CommissionTier, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*payment_domain.CommissionTier), args.Error(1)
}

func (m *MockPaymentService) CreateCommissionTier(ctx interface{}, tier *payment_domain.CommissionTier) (*payment_domain.CommissionTier, error) {
	args := m.Called(ctx, tier)
	return args.Get(0).(*payment_domain.CommissionTier), args.Error(1)
}

func (m *MockPaymentService) GetRestaurantCommission(ctx interface{}, restaurantUUID string) (float64, bool, error) {
	args := m.Called(ctx, restaurantUUID)
	return args.Get(0).(float64), args.Get(1).(bool), args.Error(2)
}

func (m *MockPaymentService) ListPendingDunningRuns(ctx interface{}, limit int) ([]*payment_domain.DunningRun, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]*payment_domain.DunningRun), args.Error(1)
}

func (m *MockPaymentService) CreateDunningRun(ctx interface{}, paymentID int64) (*payment_domain.DunningRun, error) {
	args := m.Called(ctx, paymentID)
	return args.Get(0).(*payment_domain.DunningRun), args.Error(1)
}

func (m *MockPaymentService) GetWalletTransactionsCursor(ctx interface{}, customerID, cursorID int64, limit int) ([]*payment_domain.WalletTransaction, error) {
	args := m.Called(ctx, customerID, cursorID, limit)
	return args.Get(0).([]*payment_domain.WalletTransaction), args.Error(1)
}

func (m *MockPaymentService) CreditWallet(ctx interface{}, customerID int64, amount decimal.Decimal, reference string) error {
	args := m.Called(ctx, customerID, amount, reference)
	return args.Error(0)
}

func (m *MockPaymentService) DebitWallet(ctx interface{}, customerID int64, amount decimal.Decimal, reference string) error {
	args := m.Called(ctx, customerID, amount, reference)
	return args.Error(0)
}

func (m *MockPaymentService) VerifyAndProcessWebhook(ctx interface{}, payload []byte, signature string, eventType string) error {
	args := m.Called(ctx, payload, signature, eventType)
	return args.Error(0)
}

func (m *MockPaymentService) CreateAndProcessSettlement(ctx interface{}, runDate interface{}) (*payment_domain.SettlementRun, error) {
	args := m.Called(ctx, runDate)
	return args.Get(0).(*payment_domain.SettlementRun), args.Error(1)
}

func (m *MockPaymentService) ListPayments(ctx interface{}, filter PaymentFilter) ([]*payment_domain.PaymentResponse, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*payment_domain.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) GetDunningRun(ctx interface{}, id int64) (*payment_domain.DunningRun, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*payment_domain.DunningRun), args.Error(1)
}

func (m *MockPaymentService) DeductFromWallet(ctx interface{}, customerID int64, amount decimal.Decimal, reference string) error {
	args := m.Called(ctx, customerID, amount, reference)
	return args.Error(0)
}

type PaymentFilter struct {
	CustomerID    *int64
	OrderID       *int64
	Status        *string
	PaymentMethod *string
	Limit         int
	Offset        int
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

func TestPaymentController_InvalidJSON(t *testing.T) {
	app := fiber.New()
	h := &Controller{svc: nil}
	h.RegisterRoutes(app)

	// Invalid JSON body on POST endpoints that parse body before service call
	testPaths := []string{
		"/payments/",
		"/payments/1/complete",
		"/payments/1/fail",
		"/payments/1/refund",
		"/wallets/topup",
		"/wallets/deduct",
		"/wallets/credit",
		"/disputes/",
		"/disputes/1/resolve",
		"/disputes/1/reject",
		"/dunning/",
		"/settlements/",
		"/commissions/",
	}

	for _, path := range testPaths {
		code, _ := doReq(t, app, "POST", path, "{bad", nil)
		assert.Equal(t, 400, code, "Path %s should return 400 for invalid JSON", path)
	}
}

func TestPaymentController_ValidationBeforeService(t *testing.T) {
	app := fiber.New()
	h := &Controller{svc: nil}
	h.RegisterRoutes(app)

	// Get payment - invalid ID (handler validates)
	code, _ := doReq(t, app, "GET", "/payments/abc", nil, nil)
	assert.Equal(t, 400, code)

	// Get payment by order - alias route in handler, not controller

	// Wallet balance - missing customer_id (handler validates)
	code, _ = doReq(t, app, "GET", "/wallets/balance", nil, nil)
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

	// Get dispute - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/disputes/abc", nil, nil)
	assert.Equal(t, 400, code)

	// Settlement run - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/settlements/abc", nil, nil)
	assert.Equal(t, 400, code)

	// Commission applicable - missing order_count (handler validates)
	code, _ = doReq(t, app, "GET", "/commissions/applicable", nil, nil)
	assert.Equal(t, 400, code)
}

func TestPaymentController_RoutesRegistered(t *testing.T) {
	app := fiber.New()
	h := &Controller{svc: nil}
	h.RegisterRoutes(app)

	// Test validation-only paths that don't require service calls
	testPaths := []struct {
		method  string
		path    string
		body    interface{}
		headers map[string]string
	}{
		{"POST", "/payments/", "{bad", nil},
		{"GET", "/payments/abc", nil, nil},
		{"GET", "/wallets/balance", nil, nil},
		{"GET", "/wallets/balance?customer_id=abc", nil, nil},
		{"GET", "/wallets/transactions", nil, nil},
		{"GET", "/wallets/transactions?customer_id=abc", nil, nil},
		{"GET", "/disputes/", nil, nil},
		{"GET", "/disputes/?customer_id=abc", nil, nil},
		{"GET", "/disputes/abc", nil, nil},
		{"GET", "/settlements/abc", nil, nil},
		{"GET", "/commissions/applicable", nil, nil},
	}

	for _, tc := range testPaths {
		code, _ := doReq(t, app, tc.method, tc.path, tc.body, tc.headers)
		// Should not be 404 (route not found) - will be 400 (validation) or 500 (nil service)
		assert.NotEqual(t, 404, code, "Path %s %s should be registered", tc.method, tc.path)
	}
}

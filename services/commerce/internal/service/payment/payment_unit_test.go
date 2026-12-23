package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func sign(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// Validation paths that return before any repo access (repo is nil here).
func TestPaymentService_ValidationBeforeDB(t *testing.T) {
	// Set test env to allow test webhook secret
	os.Setenv("APP_ENV", "test")
	defer os.Unsetenv("APP_ENV")
	
	svc := NewService(nil, nil, nil, nil)
	ctx := context.Background()
	cases := []struct {
		name string
		req  *payment_domain.PaymentCreateRequest
		want string
	}{
		{"zero amount", &payment_domain.PaymentCreateRequest{OrderID: 1, CustomerID: 1, Amount: decimal.Zero, Currency: "INR", PaymentMethod: "UPI"}, "greater than zero"},
		{"negative amount", &payment_domain.PaymentCreateRequest{OrderID: 1, CustomerID: 1, Amount: decimal.NewFromInt(-5), Currency: "INR"}, "greater than zero"},
		{"bad currency", &payment_domain.PaymentCreateRequest{OrderID: 1, CustomerID: 1, Amount: decimal.NewFromInt(10), Currency: "XXX"}, "unsupported currency"},
		{"bad method", &payment_domain.PaymentCreateRequest{OrderID: 1, CustomerID: 1, Amount: decimal.NewFromInt(10), Currency: "INR", PaymentMethod: "BARTER"}, "unsupported payment method"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreatePayment(ctx, tc.req)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
	// currency defaulting: empty currency + valid amount would proceed to repo
	// (nil) and panic — only assert defaulting logic via a case that fails on method check order:
	// method check happens after currency default, so bad method still errors first.
	_, err := svc.CreatePayment(ctx, &payment_domain.PaymentCreateRequest{Amount: decimal.NewFromInt(10), PaymentMethod: "NOPE"})
	assert.Contains(t, err.Error(), "unsupported payment method")
}

func TestWalletService_TopUpValidation(t *testing.T) {
	ws := NewWalletService(nil, nil, nil)
	ctx := context.Background()
	assert.ErrorContains(t, ws.TopUp(ctx, 1, decimal.Zero, "UPI"), "positive")
	assert.ErrorContains(t, ws.TopUp(ctx, 1, decimal.NewFromInt(-1), "UPI"), "positive")
}

func TestWebhookService_HMAC(t *testing.T) {
	payload := []byte(`{"event":"payment.captured"}`)
	svc := NewWebhookService(nil, nil, nil, "secret123")
	sig := sign("secret123", payload)
	assert.True(t, svc.VerifySignature(payload, sig))
	assert.False(t, svc.VerifySignature(payload, "deadbeef"))
	assert.False(t, svc.VerifySignature(payload, ""))
	assert.False(t, svc.VerifySignature([]byte(`{"x":1}`), sig))
	empty := NewWebhookService(nil, nil, nil, "")
	assert.False(t, empty.VerifySignature(payload, sig))

	ctx := context.Background()
	// bad signature -> error before parsing/repo
	err := svc.VerifyAndProcess(ctx, payload, "bad", "payment.captured")
	assert.ErrorContains(t, err, "invalid webhook signature")
	err = svc.VerifyAndProcessWebhook(ctx, payload, sig, "payment.captured")
	// signature valid but repo nil -> findPayment panics? No: event has no payment entity ids,
	// findPayment returns "payment not found for webhook" without repo access when both ids empty.
	assert.ErrorContains(t, err, "payment not found")

	// unknown event -> nil (no repo access)
	unknown := []byte(`{"event":"something.else"}`)
	err = svc.VerifyAndProcess(ctx, unknown, sign("secret123", unknown), "")
	assert.NoError(t, err)
	// refund.failed -> nil
	rf := []byte(`{"event":"refund.failed"}`)
	assert.NoError(t, svc.VerifyAndProcess(ctx, rf, sign("secret123", rf), ""))

	// invalid JSON with valid sig
	bad := []byte(`{not json`)
	err = svc.VerifyAndProcess(ctx, bad, sign("secret123", bad), "payment.captured")
	assert.ErrorContains(t, err, "parse webhook payload")

	// empty event type (payload event empty + arg empty)
	emptyEv := []byte(`{}`)
	err = svc.ProcessRazorpayWebhook(ctx, emptyEv, "")
	assert.ErrorContains(t, err, "event type is required")

	// payment.captured without ids -> not found (no repo)
	pc := []byte(`{"event":"payment.captured","payload":{"payment":{"entity":{"id":"","order_id":""}}}}`)
	err = svc.ProcessRazorpayWebhook(ctx, pc, "")
	assert.ErrorContains(t, err, "payment not found for webhook")

	// refund.created without payment id -> not found
	rc := []byte(`{"event":"refund.created","payload":{"refund":{"entity":{"id":"rfnd_1","payment_id":"","amount":100}}}}`)
	err = svc.ProcessRazorpayWebhook(ctx, rc, "")
	assert.ErrorContains(t, err, "payment not found for webhook")
}

func TestCommissionPctForCount(t *testing.T) {
	max := 10
	tiers := []*payment_domain.CommissionTier{
		nil,
		{MinOrderCount: 0, MaxOrderCount: nil, CommissionPct: decimal.NewFromInt(5), Active: false},
		{MinOrderCount: 0, MaxOrderCount: &max, CommissionPct: decimal.NewFromInt(10), Active: true},
		{MinOrderCount: 11, MaxOrderCount: nil, CommissionPct: decimal.NewFromInt(15), Active: true},
	}
	assert.Equal(t, "10", commissionPctForCount(tiers, 5).String())
	assert.Equal(t, "15", commissionPctForCount(tiers, 50).String())
	assert.Equal(t, "0", commissionPctForCount(nil, 5).String())
	assert.Equal(t, "0", commissionPctForCount(tiers[:2], 5).String())
}

func TestPaymentService_NewServiceWiring(t *testing.T) {
	// Set test env first to allow test webhook secret
	t.Setenv("APP_ENV", "test")
	
	svc := NewService(nil, nil, nil, nil)
	assert.NotNil(t, svc.disputeService)
	assert.NotNil(t, svc.dunningService)
	assert.NotNil(t, svc.settlementService)
	assert.NotNil(t, svc.commissionService)
	assert.NotNil(t, svc.webhookService)
	assert.NotNil(t, svc.walletService)
	// test mode secret when APP_ENV=test
	assert.Equal(t, "test-webhook-secret", svc.webhookService.secretKey)
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "prod-secret")
	svc2 := NewService(nil, nil, nil, nil)
	assert.Equal(t, "prod-secret", svc2.webhookService.secretKey)
	t.Setenv("APP_ENV", "production")
	t.Setenv("PAYMENT_WEBHOOK_SECRET", "")
	// In production, missing secret should panic - can't test directly
	// svc3 := NewService(nil, nil, nil, nil) // would panic
	_ = time.Now
}

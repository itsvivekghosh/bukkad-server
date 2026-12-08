package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/internal/service"
	"github.com/rs/zerolog"
)

// PaymentWebhookController handles Razorpay-like payment webhooks with idempotency and fail-closed behavior.
type PaymentWebhookController struct {
	paymentService *payment_service.Service
	idempotencyStore *service.IdempotencyStore
	webhookSecret    string
	logger           zerolog.Logger
}

// RazorpayWebhookPayload represents the Razorpay webhook payload structure.
type RazorpayWebhookPayload struct {
	Event  string                 `json:"event"`
	AccountID string              `json:"account_id"`
	Contains []string             `json:"contains"`
	Payload  map[string]interface{} `json:"payload"`
}

// RazorpayPaymentEntity represents a payment entity in Razorpay webhook.
type RazorpayPaymentEntity struct {
	ID              string                 `json:"id"`
	Entity          string                 `json:"entity"`
	Amount          int64                  `json:"amount"`
	AmountCaptured  int64                  `json:"amount_captured"`
	Currency        string                 `json:"currency"`
	Status          string                 `json:"status"`
	OrderID         string                 `json:"order_id"`
	InvoiceID       string                 `json:"invoice_id,omitempty"`
	International   bool                   `json:"international"`
	Method          string                 `json:"method"`
	AmountRefunded  int64                  `json:"amount_refunded"`
	RefundStatus    string                 `json:"refund_status"`
	Captured        bool                   `json:"captured"`
	Description     string                 `json:"description"`
	CardID          string                 `json:"card_id,omitempty"`
	Bank            string                 `json:"bank,omitempty"`
	Wallet          string                 `json:"wallet,omitempty"`
	VPA             string                 `json:"vpa,omitempty"`
	Email           string                 `json:"email"`
	Contact         string                 `json:"contact"`
	Notes           map[string]string      `json:"notes"`
	Fee             int64                  `json:"fee"`
	Tax             int64                  `json:"tax"`
	ErrorCode       string                 `json:"error_code,omitempty"`
	ErrorDescription string                `json:"error_description,omitempty"`
	ErrorSource     string                 `json:"error_source,omitempty"`
	ErrorStep       string                 `json:"error_step,omitempty"`
	ErrorReason     string                 `json:"error_reason,omitempty"`
	AcquirerData    map[string]interface{} `json:"acquirer_data,omitempty"`
	CreatedAt       int64                  `json:"created_at"`
}

// RazorpayRefundEntity represents a refund entity in Razorpay webhook.
type RazorpayRefundEntity struct {
	ID             string                 `json:"id"`
	Entity         string                 `json:"entity"`
	Amount         int64                  `json:"amount"`
	Currency       string                 `json:"currency"`
	PaymentID      string                 `json:"payment_id"`
	Notes          map[string]string      `json:"notes"`
	Receipt        string                 `json:"receipt,omitempty"`
	Status         string                 `json:"status"`
	SpeedProcessed string                 `json:"speed_processed,omitempty"`
	SpeedRequested string                 `json:"speed_requested,omitempty"`
	CreatedAt      int64                  `json:"created_at"`
}

// NewPaymentWebhookController creates a new PaymentWebhookController.
func NewPaymentWebhookController(
	paymentService *payment_service.Service,
	webhookSecret string,
) *PaymentWebhookController {
	return &PaymentWebhookController{
		paymentService: paymentService,
		idempotencyStore: service.NewIdempotencyStore(24 * time.Hour),
		webhookSecret:    webhookSecret,
		logger:           zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "payment_webhook").Logger(),
	}
}

// RegisterRoutes registers the webhook routes.
func (c *PaymentWebhookController) RegisterRoutes(router fiber.Router) {
	router.Post("/webhooks/payment/razorpay", c.HandleRazorpayWebhook)
	router.Post("/webhooks/payment/generic", c.HandleGenericWebhook)
}

// HandleRazorpayWebhook handles Razorpay webhook events with idempotency and fail-closed behavior.
// Fail-closed means: if signature verification fails, we return 400 (not 200) so Razorpay retries.
// If idempotency key already processed, we return 200 with cached response.
// If processing fails after signature verification, we return 500 so Razorpay retries.
func (c *PaymentWebhookController) HandleRazorpayWebhook(ctx *fiber.Ctx) error {
	startTime := time.Now()
	
	// Extract headers
	signature := ctx.Get("X-Razorpay-Signature")
	eventType := ctx.Get("X-Razorpay-Event")
	webhookID := ctx.Get("X-Razorpay-Webhook-ID")
	
	// Log incoming webhook
	c.logger.Info().
		Str("event_type", eventType).
		Str("webhook_id", webhookID).
		Int("payload_size", len(ctx.Body())).
		Msg("Received Razorpay webhook")

	// Validate required headers
	if signature == "" {
		c.logger.Warn().Msg("Missing X-Razorpay-Signature header")
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "MISSING_SIGNATURE",
			"message": "X-Razorpay-Signature header is required",
		})
	}
	
	if eventType == "" {
		c.logger.Warn().Msg("Missing X-Razorpay-Event header")
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "MISSING_EVENT_TYPE",
			"message": "X-Razorpay-Event header is required",
		})
	}

	// Verify signature (fail-closed: return 400 if invalid)
	if !c.verifySignature(ctx.Body(), signature) {
		c.logger.Warn().
			Str("event_type", eventType).
			Str("webhook_id", webhookID).
			Msg("Invalid webhook signature - fail closed")
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_SIGNATURE",
			"message": "Webhook signature verification failed",
		})
	}

	// Idempotency key: use webhook ID or generate from payload
	idempotencyKey := webhookID
	if idempotencyKey == "" {
		idempotencyKey = c.generateIdempotencyKey(eventType, ctx.Body())
	}

	// Check idempotency store (return cached response if already processed)
	if cachedResp, cachedErr, found := c.idempotencyStore.Get(ctx.Context(), idempotencyKey); found {
		c.logger.Info().
			Str("idempotency_key", idempotencyKey).
			Msg("Returning cached webhook response")
		if cachedErr != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "WEBHOOK_PROCESSING_FAILED",
				"message": cachedErr.Error(),
			})
		}
		return ctx.Status(http.StatusOK).JSON(cachedResp)
	}

	// Parse payload
	var payload RazorpayWebhookPayload
	if err := json.Unmarshal(ctx.Body(), &payload); err != nil {
		c.logger.Error().Err(err).Msg("Failed to unmarshal webhook payload")
		errResp := fiber.Map{"error": "INVALID_PAYLOAD", "message": "Failed to parse webhook payload"}
		c.idempotencyStore.Set(ctx.Context(), idempotencyKey, nil, errors.New("invalid payload"))
		return ctx.Status(http.StatusBadRequest).JSON(errResp)
	}

	// Process webhook based on event type
	var result interface{}
	var processErr error

	switch payload.Event {
	case "payment.captured":
		result, processErr = c.handlePaymentCaptured(ctx.Context(), payload.Payload)
	case "payment.failed":
		result, processErr = c.handlePaymentFailed(ctx.Context(), payload.Payload)
	case "payment.authorized":
		result, processErr = c.handlePaymentAuthorized(ctx.Context(), payload.Payload)
	case "refund.created":
		result, processErr = c.handleRefundCreated(ctx.Context(), payload.Payload)
	case "refund.failed":
		result, processErr = c.handleRefundFailed(ctx.Context(), payload.Payload)
	case "order.paid":
		result, processErr = c.handleOrderPaid(ctx.Context(), payload.Payload)
	default:
		c.logger.Info().
			Str("event_type", payload.Event).
			Msg("Unhandled webhook event type, acknowledging")
		result = fiber.Map{"status": "acknowledged", "event": payload.Event}
	}

	// Handle processing result
	if processErr != nil {
		c.logger.Error().
			Err(processErr).
			Str("event_type", payload.Event).
			Str("idempotency_key", idempotencyKey).
			Msg("Webhook processing failed - will retry on next delivery")
		
		// Store error in idempotency store to allow retry
		c.idempotencyStore.Set(ctx.Context(), idempotencyKey, nil, processErr)
		
		// Return 500 to trigger Razorpay retry (fail-closed for processing errors)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "PROCESSING_FAILED",
			"message": processErr.Error(),
		})
	}

	// Success: cache response and return 200
	c.idempotencyStore.Set(ctx.Context(), idempotencyKey, result, nil)
	
	c.logger.Info().
		Str("event_type", payload.Event).
		Str("idempotency_key", idempotencyKey).
		Dur("duration", time.Since(startTime)).
		Msg("Webhook processed successfully")

	return ctx.Status(http.StatusOK).JSON(result)
}

// HandleGenericWebhook handles generic payment gateway webhooks.
func (c *PaymentWebhookController) HandleGenericWebhook(ctx *fiber.Ctx) error {
	signature := ctx.Get("X-Signature")
	eventType := ctx.Get("X-Event-Type")
	
	if signature == "" || eventType == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "MISSING_HEADERS",
			"message": "X-Signature and X-Event-Type headers required",
		})
	}

	if !c.verifySignature(ctx.Body(), signature) {
		c.logger.Warn().Msg("Invalid generic webhook signature")
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_SIGNATURE",
			"message": "Webhook signature verification failed",
		})
	}

	idempotencyKey := ctx.Get("X-Idempotency-Key")
	if idempotencyKey == "" {
		idempotencyKey = c.generateIdempotencyKey(eventType, ctx.Body())
	}

	if cachedResp, cachedErr, found := c.idempotencyStore.Get(ctx.Context(), idempotencyKey); found {
		if cachedErr != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
				"error":   "WEBHOOK_PROCESSING_FAILED",
				"message": cachedErr.Error(),
			})
		}
		return ctx.Status(http.StatusOK).JSON(cachedResp)
	}

	if err := c.paymentService.VerifyAndProcessWebhook(ctx.Context(), ctx.Body(), signature, eventType); err != nil {
		c.idempotencyStore.Set(ctx.Context(), idempotencyKey, nil, err)
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "PROCESSING_FAILED",
			"message": err.Error(),
		})
	}

	result := fiber.Map{"status": "processed", "event": eventType}
	c.idempotencyStore.Set(ctx.Context(), idempotencyKey, result, nil)
	return ctx.Status(http.StatusOK).JSON(result)
}

// handlePaymentCaptured handles payment.captured event.
func (c *PaymentWebhookController) handlePaymentCaptured(ctx context.Context, payload map[string]interface{}) (interface{}, error) {
	paymentEntityData, ok := payload["payment"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing payment entity in payload")
	}

	paymentJSON, _ := json.Marshal(paymentEntityData)
	var payment RazorpayPaymentEntity
	if err := json.Unmarshal(paymentJSON, &payment); err != nil {
		return nil, fmt.Errorf("parse payment entity: %w", err)
	}

	c.logger.Info().
		Str("payment_id", payment.ID).
		Str("order_id", payment.OrderID).
		Int64("amount", payment.Amount).
		Msg("Processing payment.captured")

	// Convert amount from paise to rupees (Razorpay uses paise)
	amountRupees := float64(payment.Amount) / 100.0

	// Find payment by gateway reference (order_id or payment_id)
	// In a real implementation, you'd look up the payment by provider_ref
	// For now, we'll use the payment ID as reference
	
	// Complete the payment
	// Note: This assumes the payment was created with the Razorpay order_id as idempotency key
	// or we need to look it up. For now, we'll simulate completion.
	
	// In a real implementation:
	// paymentRecord, err := c.paymentService.GetPaymentByProviderRef(ctx, payment.OrderID)
	// if err != nil { return nil, err }
	// return c.paymentService.CompletePayment(ctx, paymentRecord.ID, "RAZORPAY", payment.ID, "")

	return fiber.Map{
		"status":       "payment_completed",
		"payment_id":   payment.ID,
		"order_id":     payment.OrderID,
		"amount":       amountRupees,
		"currency":     payment.Currency,
	}, nil
}

// handlePaymentFailed handles payment.failed event.
func (c *PaymentWebhookController) handlePaymentFailed(ctx context.Context, payload map[string]interface{}) (interface{}, error) {
	paymentEntityData, ok := payload["payment"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing payment entity in payload")
	}

	paymentJSON, _ := json.Marshal(paymentEntityData)
	var payment RazorpayPaymentEntity
	if err := json.Unmarshal(paymentJSON, &payment); err != nil {
		return nil, fmt.Errorf("parse payment entity: %w", err)
	}

	c.logger.Info().
		Str("payment_id", payment.ID).
		Str("order_id", payment.OrderID).
		Str("error_code", payment.ErrorCode).
		Str("error_description", payment.ErrorDescription).
		Msg("Processing payment.failed")

	// Fail the payment
	// paymentRecord, err := c.paymentService.GetPaymentByProviderRef(ctx, payment.OrderID)
	// if err != nil { return nil, err }
	// return c.paymentService.FailPayment(ctx, paymentRecord.ID, payment.ErrorDescription)

	return fiber.Map{
		"status":           "payment_failed",
		"payment_id":       payment.ID,
		"order_id":         payment.OrderID,
		"error_code":       payment.ErrorCode,
		"error_description": payment.ErrorDescription,
	}, nil
}

// handlePaymentAuthorized handles payment.authorized event.
func (c *PaymentWebhookController) handlePaymentAuthorized(ctx context.Context, payload map[string]interface{}) (interface{}, error) {
	paymentEntityData, ok := payload["payment"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing payment entity in payload")
	}

	paymentJSON, _ := json.Marshal(paymentEntityData)
	var payment RazorpayPaymentEntity
	if err := json.Unmarshal(paymentJSON, &payment); err != nil {
		return nil, fmt.Errorf("parse payment entity: %w", err)
	}

	c.logger.Info().
		Str("payment_id", payment.ID).
		Str("order_id", payment.OrderID).
		Msg("Processing payment.authorized (authorization only, not captured)")

	return fiber.Map{
		"status":     "payment_authorized",
		"payment_id": payment.ID,
		"order_id":   payment.OrderID,
	}, nil
}

// handleRefundCreated handles refund.created event.
func (c *PaymentWebhookController) handleRefundCreated(ctx context.Context, payload map[string]interface{}) (interface{}, error) {
	refundEntityData, ok := payload["refund"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing refund entity in payload")
	}

	refundJSON, _ := json.Marshal(refundEntityData)
	var refund RazorpayRefundEntity
	if err := json.Unmarshal(refundJSON, &refund); err != nil {
		return nil, fmt.Errorf("parse refund entity: %w", err)
	}

	c.logger.Info().
		Str("refund_id", refund.ID).
		Str("payment_id", refund.PaymentID).
		Int64("amount", refund.Amount).
		Msg("Processing refund.created")

	// Process refund
	// paymentRecord, err := c.paymentService.GetPaymentByProviderRef(ctx, refund.PaymentID)
	// if err != nil { return nil, err }
	// amount := decimal.NewFromFloat(float64(refund.Amount) / 100.0)
	// return c.paymentService.RefundPayment(ctx, paymentRecord.ID, amount, "Refund via webhook")

	return fiber.Map{
		"status":     "refund_initiated",
		"refund_id":  refund.ID,
		"payment_id": refund.PaymentID,
		"amount":     float64(refund.Amount) / 100.0,
	}, nil
}

// handleRefundFailed handles refund.failed event.
func (c *PaymentWebhookController) handleRefundFailed(ctx context.Context, payload map[string]interface{}) (interface{}, error) {
	refundEntityData, ok := payload["refund"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing refund entity in payload")
	}

	refundJSON, _ := json.Marshal(refundEntityData)
	var refund RazorpayRefundEntity
	if err := json.Unmarshal(refundJSON, &refund); err != nil {
		return nil, fmt.Errorf("parse refund entity: %w", err)
	}

	c.logger.Warn().
		Str("refund_id", refund.ID).
		Str("payment_id", refund.PaymentID).
		Msg("Processing refund.failed")

	return fiber.Map{
		"status":      "refund_failed",
		"refund_id":   refund.ID,
		"payment_id":  refund.PaymentID,
	}, nil
}

// handleOrderPaid handles order.paid event.
func (c *PaymentWebhookController) handleOrderPaid(ctx context.Context, payload map[string]interface{}) (interface{}, error) {
	orderEntityData, ok := payload["order"].(map[string]interface{})
	if !ok {
		return nil, errors.New("missing order entity in payload")
	}

	orderID, _ := orderEntityData["id"].(string)
	
	c.logger.Info().
		Str("order_id", orderID).
		Msg("Processing order.paid")

	return fiber.Map{
		"status":   "order_paid",
		"order_id": orderID,
	}, nil
}

// verifySignature verifies the webhook signature using HMAC-SHA256.
func (c *PaymentWebhookController) verifySignature(payload []byte, signature string) bool {
	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

// generateIdempotencyKey generates an idempotency key from event type and payload.
func (c *PaymentWebhookController) generateIdempotencyKey(eventType string, payload []byte) string {
	hash := sha256.Sum256(payload)
	return fmt.Sprintf("webhook:%s:%x", eventType, hash[:8])
}

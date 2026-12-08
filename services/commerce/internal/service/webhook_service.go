package service

import (
	"context"
	"fmt"
)

// ---- Webhook Service ----

type WebhookService struct {
	paymentService         *PaymentService
	outboxEventService     *OutboxEventService
	webhookIdempotencySvc  *WebhookIdempotencyService
	transactFunc           func(ctx context.Context, fn func(context.Context) error) error
}

func NewWebhookService(
	paymentService *PaymentService,
	outboxEventService *OutboxEventService,
	webhookIdempotencySvc *WebhookIdempotencyService,
) *WebhookService {
	return &WebhookService{
		paymentService:         paymentService,
		outboxEventService:     outboxEventService,
		webhookIdempotencySvc:  webhookIdempotencySvc,
	}
}

type WebhookOutcome string

const (
	WebhookOutcomeProcessed WebhookOutcome = "PROCESSED"
	WebhookOutcomeDuplicate WebhookOutcome = "DUPLICATE"
)

type CompleteWebhookRequest struct {
	GatewayOrderID   string `json:"gateway_order_id"`
	GatewayPaymentID string `json:"gateway_payment_id"`
	EventID          string `json:"event_id"`
	TargetStatus     string `json:"target_status"` // SETTLED or REFUNDED
}

func (s *WebhookService) CompleteFromWebhook(ctx context.Context, req CompleteWebhookRequest) (WebhookOutcome, error) {
	var outcome WebhookOutcome
	err := s.transactFunc(ctx, func(ctx context.Context) error {
		s.webhookIdempotencySvc.Claim(ctx, req.EventID)
		payment, err := s.paymentService.CompleteWebhookPayment(ctx, req.GatewayOrderID, req.GatewayPaymentID, req.TargetStatus)
		if err != nil {
			return err
		}
		s.outboxEventService.Enqueue(ctx, "PAYMENT_WEBHOOK_RECEIVED", payment.OrderID, map[string]interface{}{
			"eventId":         req.EventID,
			"gatewayOrderId":  req.GatewayOrderID,
			"gatewayPaymentId": req.GatewayPaymentID,
			"paymentId":       payment.ID,
			"status":          payment.Status,
		})
		fmt.Printf("WEBHOOK_COMPLETED | eventId=%s | paymentId=%d | orderId=%d | status=%s\n",
			req.EventID, payment.ID, payment.OrderID, payment.Status)
		outcome = WebhookOutcomeProcessed
		return nil
	})
	if err != nil {
		return WebhookOutcomeDuplicate, err
	}
	return outcome, nil
}

func (s *WebhookService) IsKnownEvent(ctx context.Context, eventID string) (bool, error) {
	return s.webhookIdempotencySvc.IsAlreadyProcessed(ctx, eventID)
}

func (w WebhookOutcome) String() string { return string(w) }

// SetTransactionFunc for webhook service.
func (w *WebhookService) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	w.transactFunc = f
}
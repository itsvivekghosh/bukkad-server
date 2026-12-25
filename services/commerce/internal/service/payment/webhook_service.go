package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce/internal/repository/payment"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/shopspring/decimal"
)

const paymentWebhookTopic = "notifications"

type WebhookService struct {
	repo      *payment_repo.Repository
	kafka     *kafka.Producer
	redis     *redis.Client
	secretKey string
}

func NewWebhookService(repo *payment_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client, secretKey string) *WebhookService {
	return &WebhookService{repo: repo, kafka: kafkaProducer, redis: redisClient, secretKey: secretKey}
}

func (s *WebhookService) VerifySignature(payload []byte, signature string) bool {
	if s.secretKey == "" || signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(s.secretKey))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

type razorpayWebhookPayload struct {
	Event   string `json:"event"`
	Payload struct {
		Payment struct {
			Entity struct {
				ID              string `json:"id"`
				OrderID         string `json:"order_id"`
				Status          string `json:"status"`
				Amount          int64  `json:"amount"`
				ErrorDescription string `json:"error_description"`
			} `json:"entity"`
		} `json:"payment"`
		Refund struct {
			Entity struct {
				ID        string `json:"id"`
				PaymentID string `json:"payment_id"`
				Status    string `json:"status"`
				Amount    int64  `json:"amount"`
			} `json:"entity"`
		} `json:"refund"`
	} `json:"payload"`
}

func (s *WebhookService) findPayment(ctx context.Context, gatewayPaymentID, gatewayOrderID string) (*payment_domain.Payment, error) {
	if gatewayPaymentID != "" {
		if payment, err := s.repo.GetPaymentByGatewayPaymentID(ctx, gatewayPaymentID); err == nil && payment != nil {
			return payment, nil
		}
	}
	if gatewayOrderID != "" {
		return s.repo.GetPaymentByGatewayOrderID(ctx, gatewayOrderID)
	}
	return nil, fmt.Errorf("payment not found for webhook")
}

func (s *WebhookService) ProcessRazorpayWebhook(ctx context.Context, payload []byte, eventType string) error {
	var event razorpayWebhookPayload
	if err := json.Unmarshal(payload, &event); err != nil {
		return fmt.Errorf("parse webhook payload: %w", err)
	}
	if event.Event != "" {
		eventType = event.Event
	}
	if eventType == "" {
		return fmt.Errorf("webhook event type is required")
	}

	switch eventType {
	case "payment.captured":
		entity := event.Payload.Payment.Entity
		payment, err := s.findPayment(ctx, entity.ID, entity.OrderID)
		if err != nil {
			return err
		}
		now := time.Now()
		payment.Status = payment_domain.PaymentStatusCompleted
		payment.Provider = "RAZORPAY"
		payment.GatewayPaymentID = entity.ID
		payment.GatewayOrderID = entity.OrderID
		payment.TransactionID = entity.ID
		payment.CompletedAt = &now
		if entity.Amount > 0 {
			payment.GatewayAmount = decimal.NewFromInt(entity.Amount).Div(decimal.NewFromInt(100))
		}
		if err := s.repo.UpdatePayment(ctx, payment); err != nil {
			return err
		}
		s.publishWebhookEvent(ctx, eventType, payload)
		return nil
	case "payment.failed":
		entity := event.Payload.Payment.Entity
		payment, err := s.findPayment(ctx, entity.ID, entity.OrderID)
		if err != nil {
			return err
		}
		payment.Status = payment_domain.PaymentStatusFailed
		payment.Provider = "RAZORPAY"
		payment.GatewayPaymentID = entity.ID
		payment.GatewayOrderID = entity.OrderID
		payment.PaymentGatewayResponse = entity.ErrorDescription
		if err := s.repo.UpdatePayment(ctx, payment); err != nil {
			return err
		}
		s.publishWebhookEvent(ctx, eventType, payload)
		return nil
	case "refund.created":
		entity := event.Payload.Refund.Entity
		original, err := s.findPayment(ctx, entity.PaymentID, "")
		if err != nil {
			return err
		}
		now := time.Now()
		refund := &payment_domain.Payment{
			OrderID:        original.OrderID,
			CustomerID:     original.CustomerID,
			Amount:         decimal.NewFromInt(entity.Amount).Div(decimal.NewFromInt(100)),
			Currency:       original.Currency,
			Status:         payment_domain.PaymentStatusCompleted,
			Provider:       "RAZORPAY",
			ProviderRef:    entity.ID,
			Purpose:        payment_domain.PaymentPurposeRefund,
			PaymentMethod:  original.PaymentMethod,
			TransactionID:  entity.ID,
			GatewayPaymentID: entity.PaymentID,
			CompletedAt:    &now,
		}
		if _, err := s.repo.CreatePayment(ctx, refund); err != nil {
			return err
		}
		s.publishWebhookEvent(ctx, eventType, payload)
		return nil
	case "refund.failed":
		s.publishWebhookEvent(ctx, eventType, payload)
		return nil
	default:
		s.publishWebhookEvent(ctx, eventType, payload)
		return nil
	}
}

// publishWebhookEvent publishes the processed webhook event to Kafka for
// downstream consumers (notifications, order status updates, etc.). A failure
// to publish is logged but does not block the webhook response.
func (s *WebhookService) publishWebhookEvent(ctx context.Context, eventType string, payload []byte) {
	if s.kafka == nil {
		return
	}
	msg := map[string]interface{}{
		"event_type": eventType,
		"payload":    json.RawMessage(payload),
		"processed_at": time.Now().UTC(),
	}
	value, _ := json.Marshal(msg)
	_ = s.kafka.Write(ctx, []byte(eventType), value)
}

func (s *WebhookService) VerifyAndProcess(ctx context.Context, payload []byte, signature string, eventType string) error {
	if !s.VerifySignature(payload, signature) {
		return fmt.Errorf("invalid webhook signature")
	}
	return s.ProcessRazorpayWebhook(ctx, payload, eventType)
}

func (s *WebhookService) VerifyAndProcessWebhook(ctx context.Context, payload []byte, signature string, eventType string) error {
	return s.VerifyAndProcess(ctx, payload, signature, eventType)
}

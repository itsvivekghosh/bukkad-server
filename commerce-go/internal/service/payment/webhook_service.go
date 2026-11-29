package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
)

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
	mac := hmac.New(sha256.New, []byte(s.secretKey))
	mac.Write(payload)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

func (s *WebhookService) ProcessRazorpayWebhook(ctx context.Context, payload []byte, eventType string) error {
	// Parse the webhook payload
	// This is a simplified implementation
	// In production, you would parse the actual Razorpay webhook format

	// Verify signature
	// if !s.VerifySignature(payload, signature) {
	//     return fmt.Errorf("invalid signature")
	// }

	// Parse event
	// var event RazorpayEvent
	// if err := json.Unmarshal(payload, &event); err != nil {
	//     return err
	// }

	// Process based on event type
	switch eventType {
	case "payment.captured":
		// Handle successful payment
		// paymentID := event.Payment.Entity.ID
		// await s.CompletePayment(ctx, paymentID, "RAZORPAY", event.Payment.Entity.ID, "")
	case "payment.failed":
		// Handle failed payment
		// paymentID := event.Payment.Entity.ID
		// await s.FailPayment(ctx, paymentID, event.Payment.Entity.ErrorDescription)
	case "refund.created":
		// Handle refund
	case "refund.failed":
		// Handle failed refund
	}

	return nil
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
package service

import (
	"context"
	"encoding/json"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
)

type IdentityEventPublisher struct {
	outboxClient *outbox.Client
}

func NewIdentityEventPublisher(outboxClient *outbox.Client) *IdentityEventPublisher {
	return &IdentityEventPublisher{
		outboxClient: outboxClient,
	}
}

func (p *IdentityEventPublisher) PublishCustomerRegistered(ctx context.Context, userID uuid.UUID, email, firstName, lastName, phone string) error {
	payload := map[string]interface{}{
		"user_id":    userID.String(),
		"email":      email,
		"first_name": firstName,
		"last_name":  lastName,
		"phone":      phone,
		"created_at": model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "CustomerRegistered", payload)
}

func (p *IdentityEventPublisher) PublishCustomerUpdated(ctx context.Context, userID uuid.UUID, changes map[string]interface{}) error {
	payload := map[string]interface{}{
		"user_id":    userID.String(),
		"changes":    changes,
		"updated_at": model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "CustomerUpdated", payload)
}

func (p *IdentityEventPublisher) PublishCustomerDeleted(ctx context.Context, userID uuid.UUID) error {
	payload := map[string]interface{}{
		"user_id":    userID.String(),
		"deleted_at": model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "CustomerDeleted", payload)
}

func (p *IdentityEventPublisher) PublishCustomerVerified(ctx context.Context, userID uuid.UUID, email string) error {
	payload := map[string]interface{}{
		"user_id":     userID.String(),
		"email":       email,
		"verified_at": model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "CustomerVerified", payload)
}

func (p *IdentityEventPublisher) PublishPasswordChanged(ctx context.Context, userID uuid.UUID) error {
	payload := map[string]interface{}{
		"user_id":     userID.String(),
		"changed_at":  model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "PasswordChanged", payload)
}

func (p *IdentityEventPublisher) PublishMFAEnabled(ctx context.Context, userID uuid.UUID, method string) error {
	payload := map[string]interface{}{
		"user_id":   userID.String(),
		"method":    method,
		"enabled_at": model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "MFAEnabled", payload)
}

func (p *IdentityEventPublisher) PublishMFADisabled(ctx context.Context, userID uuid.UUID) error {
	payload := map[string]interface{}{
		"user_id":     userID.String(),
		"disabled_at": model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "customer", "MFADisabled", payload)
}

func (p *IdentityEventPublisher) PublishReferralTracked(ctx context.Context, affiliateCodeID, referredUserID uuid.UUID) error {
	payload := map[string]interface{}{
		"affiliate_code_id": affiliateCodeID.String(),
		"referred_user_id":  referredUserID.String(),
		"tracked_at":        model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, referredUserID.String(), "referral", "ReferralTracked", payload)
}

func (p *IdentityEventPublisher) PublishConsentRecorded(ctx context.Context, userID uuid.UUID, purpose string, consented bool) error {
	payload := map[string]interface{}{
		"user_id":      userID.String(),
		"purpose":      purpose,
		"consented":    consented,
		"recorded_at":  model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "consent", "ConsentRecorded", payload)
}

func (p *IdentityEventPublisher) PublishConsentWithdrawn(ctx context.Context, userID uuid.UUID, purpose string) error {
	payload := map[string]interface{}{
		"user_id":       userID.String(),
		"purpose":       purpose,
		"withdrawn_at":  model.NowUTC().Format(model.RFC3339Milli),
	}
	return p.outboxClient.Enqueue(ctx, userID.String(), "consent", "ConsentWithdrawn", payload)
}

// Enqueue is a generic method to enqueue any event
func (p *IdentityEventPublisher) Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error {
	return p.outboxClient.Enqueue(ctx, aggregateID, aggregateType, eventType, payload)
}

// EnqueueEvent enqueues a raw outbox event
func (p *IdentityEventPublisher) EnqueueEvent(ctx context.Context, event *outbox.Event) error {
	return p.outboxClient.Save(ctx, event)
}

// EventTypes returns the list of event types this publisher handles
func (p *IdentityEventPublisher) EventTypes() []string {
	return []string{
		"CustomerRegistered",
		"CustomerUpdated",
		"CustomerDeleted",
		"CustomerVerified",
		"PasswordChanged",
		"MFAEnabled",
		"MFADisabled",
		"ReferralTracked",
		"ConsentRecorded",
		"ConsentWithdrawn",
	}
}

// Helper to convert map to JSON raw message
func toRawMessage(v map[string]interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

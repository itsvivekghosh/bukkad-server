package service

import (
	"context"
	"fmt"
)

// OutboxClient is the minimal outbox enqueue interface.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// EngagementEventPublisher publishes engagement domain events to the outbox.
type EngagementEventPublisher struct {
	Client OutboxClient
}

func NewEngagementEventPublisher(client OutboxClient) *EngagementEventPublisher {
	return &EngagementEventPublisher{Client: client}
}

// PublishPostCreated enqueues a post.created event.
func (p *EngagementEventPublisher) PublishPostCreated(ctx context.Context, postID, userID, restaurantID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", postID), "post", "post.created", map[string]interface{}{
		"post_id":       p,
		"user_id":       p,
		"restaurant_id": p,
	})
}

// PublishPostUpdated enqueues a post.updated event.
func (p *EngagementEventPublisher) PublishPostUpdated(ctx context.Context, postID int64, changes map[string]interface{}) error {
	if p.Client == nil {
		return nil
	}
	payload := map[string]interface{}{
		"post_id":  p,
		"changes":  changes,
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", postID), "post", "post.updated", payload)
}

// PublishPostDeleted enqueues a post.deleted event.
func (p *EngagementEventPublisher) PublishPostDeleted(ctx context.Context, postID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", postID), "post", "post.deleted", map[string]interface{}{
		"post_id": p,
	})
}

// PublishCommentCreated enqueues a comment.created event.
func (p *EngagementEventPublisher) PublishCommentCreated(ctx context.Context, commentID, postID, userID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", commentID), "comment", "comment.created", map[string]interface{}{
		"comment_id": p,
		"post_id":    p,
		"user_id":    p,
	})
}

// PublishLikeCreated enqueues a like.created event.
func (p *EngagementEventPublisher) PublishLikeCreated(ctx context.Context, likeID, postID, userID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", likeID), "like", "like.created", map[string]interface{}{
		"like_id":  p,
		"post_id":  p,
		"user_id":  p,
	})
}

// PublishOrderFromPostCreated enqueues an order_from_post.created event.
func (p *EngagementEventPublisher) PublishOrderFromPostCreated(ctx context.Context, orderID, postID, userID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", orderID), "order_from_post", "order_from_post.created", map[string]interface{}{
		"order_id":  p,
		"post_id":   p,
		"user_id":   p,
	})
}

// PublishReferralTracked enqueues a referral.tracked event.
func (p *EngagementEventPublisher) PublishReferralTracked(ctx context.Context, referralID, userID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", referralID), "referral", "referral.tracked", map[string]interface{}{
		"referral_id": p,
		"user_id":     p,
	})
}

// PublishLoyaltyCredited enqueues a loyalty.credited event.
func (p *EngagementEventPublisher) PublishLoyaltyCredited(ctx context.Context, loyaltyID, userID int64, points int) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", loyaltyID), "loyalty", "loyalty.credited", map[string]interface{}{
		"loyalty_id": p,
		"user_id":    p,
		"points":      p,
	})
}

// PublishLoyaltyRedeemed enqueues a loyalty.redeemed event.
func (p *EngagementEventPublisher) PublishLoyaltyRedeemed(ctx context.Context, loyaltyID, userID int64, points int) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", loyaltyID), "loyalty", "loyalty.redeemed", map[string]interface{}{
		"loyalty_id": p,
		"user_id":    p,
		"points":      p,
	})
}

// PublishFraudAlertCreated enqueues a fraud_alert.created event.
func (p *EngagementEventPublisher) PublishFraudAlertCreated(ctx context.Context, alertID, userID int64) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Enqueue(ctx, fmt.Sprintf("%d", alertID), "fraud_alert", "fraud_alert.created", map[string]interface{}{
		"alert_id": p,
		"user_id":  p,
	})
}

// EventTypes returns the list of event types this publisher handles.
func (p *EngagementEventPublisher) EventTypes() []string {
	return []string{
		"post.created",
		"post.updated",
		"post.deleted",
		"comment.created",
		"like.created",
		"order_from_post.created",
		"referral.tracked",
		"loyalty.credited",
		"loyalty.redeemed",
		"fraud_alert.created",
	}
}
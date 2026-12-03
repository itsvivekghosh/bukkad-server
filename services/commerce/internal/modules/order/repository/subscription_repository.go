package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/google/uuid"
)

// SubscriptionRepository defines the interface for subscription data access.
type SubscriptionRepository interface {
	// SubscriptionPlan operations
	CreateSubscriptionPlan(ctx context.Context, plan *entity.SubscriptionPlan) (*entity.SubscriptionPlan, error)
	GetSubscriptionPlanByID(ctx context.Context, id int64) (*entity.SubscriptionPlan, error)
	GetSubscriptionPlansByUserID(ctx context.Context, userID int64) ([]*entity.SubscriptionPlan, error)
	UpdateSubscriptionPlan(ctx context.Context, plan *entity.SubscriptionPlan) error
	DeleteSubscriptionPlan(ctx context.Context, id int64) error
	ListSubscriptionPlans(ctx context.Context, filter SubscriptionFilter) ([]*entity.SubscriptionPlan, pagination.PageResponse, error)

	// SubscriptionDelivery operations
	CreateSubscriptionDelivery(ctx context.Context, delivery *entity.SubscriptionDelivery) (*entity.SubscriptionDelivery, error)
	GetSubscriptionDeliveryByID(ctx context.Context, id int64) (*entity.SubscriptionDelivery, error)
	GetSubscriptionDeliveriesByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error)
	UpdateSubscriptionDelivery(ctx context.Context, delivery *entity.SubscriptionDelivery) error
	DeleteSubscriptionDelivery(ctx context.Context, id int64) error

	// Subscription operations
	CreateSubscription(ctx context.Context, sub *entity.Subscription) (*entity.Subscription, error)
	GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*entity.Subscription, error)
	GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*entity.Subscription, error)
	UpdateSubscription(ctx context.Context, sub *entity.Subscription) error
	DeleteSubscription(ctx context.Context, id uuid.UUID) error
	ListSubscriptions(ctx context.Context, filter SubscriptionFilter) ([]*entity.Subscription, pagination.PageResponse, error)
}

// SubscriptionFilter represents filter parameters for subscription queries.
type SubscriptionFilter struct {
	UserID       *int64
	RestaurantID *int64
	Status       *string
	Page         int
	Size         int
}
package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/google/uuid"
)

// SubscriptionService defines the interface for subscription business logic.
type SubscriptionService interface {
	// SubscriptionPlan operations
	CreateSubscriptionPlan(ctx context.Context, req *dto.SubscriptionPlanRequest) (*dto.SubscriptionPlanResponse, error)
	GetSubscriptionPlan(ctx context.Context, id int64) (*dto.SubscriptionPlanResponse, error)
	GetSubscriptionPlansByUserID(ctx context.Context, userID int64) ([]*dto.SubscriptionPlanResponse, error)
	UpdateSubscriptionPlan(ctx context.Context, id int64, req *dto.SubscriptionPlanRequest) (*dto.SubscriptionPlanResponse, error)
	DeleteSubscriptionPlan(ctx context.Context, id int64) error
	ListSubscriptionPlans(ctx context.Context, filter dto.SubscriptionFilter) ([]*dto.SubscriptionPlanResponse, *pagination.PageResponse, error)

	// SubscriptionDelivery operations
	CreateSubscriptionDelivery(ctx context.Context, req *dto.SubscriptionDeliveryRequest) (*dto.SubscriptionDeliveryResponse, error)
	GetSubscriptionDelivery(ctx context.Context, id int64) (*dto.SubscriptionDeliveryResponse, error)
	GetSubscriptionDeliveriesByPlanID(ctx context.Context, planID int64) ([]*dto.SubscriptionDeliveryResponse, error)
	UpdateSubscriptionDelivery(ctx context.Context, id int64, req *dto.SubscriptionDeliveryRequest) (*dto.SubscriptionDeliveryResponse, error)
	DeleteSubscriptionDelivery(ctx context.Context, id int64) error

	// Subscription operations
	CreateSubscription(ctx context.Context, req *dto.SubscriptionRequest) (*dto.SubscriptionResponse, error)
	GetSubscription(ctx context.Context, id uuid.UUID) (*dto.SubscriptionResponse, error)
	GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*dto.SubscriptionResponse, error)
	UpdateSubscription(ctx context.Context, id uuid.UUID, req *dto.SubscriptionRequest) (*dto.SubscriptionResponse, error)
	DeleteSubscription(ctx context.Context, id uuid.UUID) error
	ListSubscriptions(ctx context.Context, filter dto.SubscriptionFilter) ([]*dto.SubscriptionResponse, *pagination.PageResponse, error)
}
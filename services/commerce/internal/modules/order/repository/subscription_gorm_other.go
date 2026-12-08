package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CreateSubscriptionDelivery creates a new subscription delivery.
func (r *SubscriptionGORMRepository) CreateSubscriptionDelivery(ctx context.Context, delivery *entity.SubscriptionDelivery) (*entity.SubscriptionDelivery, error) {
	err := r.client.Create(ctx, delivery)
	return delivery, err
}

// GetSubscriptionDeliveryByID retrieves a subscription delivery by ID.
func (r *SubscriptionGORMRepository) GetSubscriptionDeliveryByID(ctx context.Context, id int64) (*entity.SubscriptionDelivery, error) {
	var delivery entity.SubscriptionDelivery
	err := r.client.First(ctx, &delivery, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &delivery, nil
}

// GetSubscriptionDeliveriesByPlanID retrieves subscription deliveries by plan ID.
func (r *SubscriptionGORMRepository) GetSubscriptionDeliveriesByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	var deliveries []*entity.SubscriptionDelivery
	err := r.client.WithContext(ctx).Where("subscription_plan_id = ?", planID).Find(&deliveries).Error
	return deliveries, err
}

// UpdateSubscriptionDelivery updates a subscription delivery.
func (r *SubscriptionGORMRepository) UpdateSubscriptionDelivery(ctx context.Context, delivery *entity.SubscriptionDelivery) error {
	return r.client.Save(ctx, delivery)
}

// DeleteSubscriptionDelivery deletes a subscription delivery.
func (r *SubscriptionGORMRepository) DeleteSubscriptionDelivery(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.SubscriptionDelivery{}, id)
}

// CreateSubscription creates a new subscription.
func (r *SubscriptionGORMRepository) CreateSubscription(ctx context.Context, sub *entity.Subscription) (*entity.Subscription, error) {
	err := r.client.Create(ctx, sub)
	return sub, err
}

// GetSubscriptionByID retrieves a subscription by ID.
func (r *SubscriptionGORMRepository) GetSubscriptionByID(ctx context.Context, id uuid.UUID) (*entity.Subscription, error) {
	var sub entity.Subscription
	err := r.client.First(ctx, &sub, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &sub, nil
}

// GetSubscriptionsByUserID retrieves subscriptions by user ID.
func (r *SubscriptionGORMRepository) GetSubscriptionsByUserID(ctx context.Context, userID int64) ([]*entity.Subscription, error) {
	var subs []*entity.Subscription
	err := r.client.WithContext(ctx).Where("customer_id = ?", userID).Find(&subs).Error
	return subs, err
}

// UpdateSubscription updates a subscription.
func (r *SubscriptionGORMRepository) UpdateSubscription(ctx context.Context, sub *entity.Subscription) error {
	return r.client.Save(ctx, sub)
}

// DeleteSubscription deletes a subscription.
func (r *SubscriptionGORMRepository) DeleteSubscription(ctx context.Context, id uuid.UUID) error {
	return r.client.Delete(ctx, &entity.Subscription{}, id)
}

// ListSubscriptions retrieves subscriptions with filtering and pagination.
func (r *SubscriptionGORMRepository) ListSubscriptions(ctx context.Context, filter SubscriptionFilter) ([]*entity.Subscription, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.Subscription{})

	if filter.UserID != nil {
		db = db.Where("customer_id = ?", *filter.UserID)
	}
	if filter.RestaurantID != nil {
		db = db.Where("restaurant_id = ?", *filter.RestaurantID)
	}
	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}

	db = db.Order("created_at DESC")

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	var subs []*entity.Subscription
	if err := db.Offset(offset).Limit(size).Find(&subs).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return subs, pageResp, nil
}

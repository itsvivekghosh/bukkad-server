package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)

// SubscriptionGORMRepository implements SubscriptionRepository using GORM.
type SubscriptionGORMRepository struct {
	client *database.GORMClient
}

// NewSubscriptionGORMRepository creates a new SubscriptionGORMRepository.
func NewSubscriptionGORMRepository(client *database.GORMClient) *SubscriptionGORMRepository {
	return &SubscriptionGORMRepository{client: client}
}

// CreateSubscriptionPlan creates a new subscription plan.
func (r *SubscriptionGORMRepository) CreateSubscriptionPlan(ctx context.Context, plan *entity.SubscriptionPlan) (*entity.SubscriptionPlan, error) {
	err := r.client.Create(ctx, plan)
	return plan, err
}

// GetSubscriptionPlanByID retrieves a subscription plan by ID.
func (r *SubscriptionGORMRepository) GetSubscriptionPlanByID(ctx context.Context, id int64) (*entity.SubscriptionPlan, error) {
	var plan entity.SubscriptionPlan
	err := r.client.First(ctx, &plan, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &plan, nil
}

// GetSubscriptionPlansByUserID retrieves subscription plans by user ID.
func (r *SubscriptionGORMRepository) GetSubscriptionPlansByUserID(ctx context.Context, userID int64) ([]*entity.SubscriptionPlan, error) {
	var plans []*entity.SubscriptionPlan
	err := r.client.WithContext(ctx).Where("user_id = ?", userID).Find(&plans).Error
	return plans, err
}

// UpdateSubscriptionPlan updates a subscription plan.
func (r *SubscriptionGORMRepository) UpdateSubscriptionPlan(ctx context.Context, plan *entity.SubscriptionPlan) error {
	return r.client.Save(ctx, plan)
}

// DeleteSubscriptionPlan deletes a subscription plan.
func (r *SubscriptionGORMRepository) DeleteSubscriptionPlan(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.SubscriptionPlan{}, id)
}

// ListSubscriptionPlans retrieves subscription plans with filtering and pagination.
func (r *SubscriptionGORMRepository) ListSubscriptionPlans(ctx context.Context, filter SubscriptionFilter) ([]*entity.SubscriptionPlan, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.SubscriptionPlan{})

	if filter.UserID != nil {
		db = db.Where("user_id = ?", *filter.UserID)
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

	var plans []*entity.SubscriptionPlan
	if err := db.Offset(offset).Limit(size).Find(&plans).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return plans, pageResp, nil
}


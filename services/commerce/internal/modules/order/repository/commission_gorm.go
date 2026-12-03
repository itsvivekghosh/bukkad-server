package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)


// CommissionGORMRepository implements CommissionRepository using GORM.
type CommissionGORMRepository struct {
	client *database.GORMClient
}

// NewCommissionGORMRepository creates a new CommissionGORMRepository.
func NewCommissionGORMRepository(client *database.GORMClient) *CommissionGORMRepository {
	return &CommissionGORMRepository{client: client}
}

func (r *CommissionGORMRepository) CreateCommission(ctx context.Context, commission *entity.RestaurantCommission) (*entity.RestaurantCommission, error) {
	err := r.client.Create(ctx, commission)
	return commission, err
}

func (r *CommissionGORMRepository) GetCommissionByID(ctx context.Context, id int64) (*entity.RestaurantCommission, error) {
	var commission entity.RestaurantCommission
	err := r.client.First(ctx, &commission, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &commission, nil
}

func (r *CommissionGORMRepository) GetCommissionsByRestaurantID(ctx context.Context, restaurantID int64) ([]*entity.RestaurantCommission, error) {
	var commissions []*entity.RestaurantCommission
	err := r.client.WithContext(ctx).Where("restaurant_id = ?", restaurantID).Find(&commissions).Error
	return commissions, err
}

func (r *CommissionGORMRepository) GetCommissionsByOrderID(ctx context.Context, orderID int64) ([]*entity.RestaurantCommission, error) {
	var commissions []*entity.RestaurantCommission
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).Find(&commissions).Error
	return commissions, err
}

func (r *CommissionGORMRepository) UpdateCommission(ctx context.Context, commission *entity.RestaurantCommission) error {
	return r.client.Save(ctx, commission)
}

func (r *CommissionGORMRepository) DeleteCommission(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.RestaurantCommission{}, id)
}

func (r *CommissionGORMRepository) ListCommissions(ctx context.Context, filter CommissionFilter) ([]*entity.RestaurantCommission, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.RestaurantCommission{})
	if filter.RestaurantID != nil {
		db = db.Where("restaurant_id = ?", *filter.RestaurantID)
	}
	if filter.OrderID != nil {
		db = db.Where("order_id = ?", *filter.OrderID)
	}
	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}
	db = db.Order("created_at DESC")

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	page, size := normalizePage(filter.Page, filter.Size)
	var commissions []*entity.RestaurantCommission
	if err := db.Offset((page - 1) * size).Limit(size).Find(&commissions).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	return commissions, pagination.NewPageResponse(page, size, total), nil
}


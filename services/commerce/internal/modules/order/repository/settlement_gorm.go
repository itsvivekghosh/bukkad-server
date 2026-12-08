package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)


// SettlementGORMRepository implements SettlementRepository using GORM.
type SettlementGORMRepository struct {
	client *database.GORMClient
}

// NewSettlementGORMRepository creates a new SettlementGORMRepository.
func NewSettlementGORMRepository(client *database.GORMClient) *SettlementGORMRepository {
	return &SettlementGORMRepository{client: client}
}

func (r *SettlementGORMRepository) CreateSettlement(ctx context.Context, settlement *entity.RestaurantSettlement) (*entity.RestaurantSettlement, error) {
	err := r.client.Create(ctx, settlement)
	return settlement, err
}

func (r *SettlementGORMRepository) GetSettlementByID(ctx context.Context, id int64) (*entity.RestaurantSettlement, error) {
	var settlement entity.RestaurantSettlement
	err := r.client.First(ctx, &settlement, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &settlement, nil
}

func (r *SettlementGORMRepository) UpdateSettlement(ctx context.Context, settlement *entity.RestaurantSettlement) error {
	return r.client.Save(ctx, settlement)
}

func (r *SettlementGORMRepository) DeleteSettlement(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.RestaurantSettlement{}, id)
}

func (r *SettlementGORMRepository) ListSettlements(ctx context.Context, filter SettlementFilter) ([]*entity.RestaurantSettlement, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.RestaurantSettlement{})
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
	page, size := normalizePage(filter.Page, filter.Size)
	var settlements []*entity.RestaurantSettlement
	if err := db.Offset((page - 1) * size).Limit(size).Find(&settlements).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	return settlements, pagination.NewPageResponse(page, size, total), nil
}


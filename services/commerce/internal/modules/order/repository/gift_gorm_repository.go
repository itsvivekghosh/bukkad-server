package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)

// GiftGORMRepository implements GiftRepository using GORM.
type GiftGORMRepository struct {
	client *database.GORMClient
}

// NewGiftGORMRepository creates a new GiftGORMRepository.
func NewGiftGORMRepository(client *database.GORMClient) *GiftGORMRepository {
	return &GiftGORMRepository{client: client}
}

func (r *GiftGORMRepository) CreateGiftCard(ctx context.Context, card *entity.GiftCard) (*entity.GiftCard, error) {
	err := r.client.Create(ctx, card)
	return card, err
}

func (r *GiftGORMRepository) GetGiftCardByID(ctx context.Context, id int64) (*entity.GiftCard, error) {
	var card entity.GiftCard
	err := r.client.First(ctx, &card, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &card, nil
}

func (r *GiftGORMRepository) GetGiftCardByCode(ctx context.Context, code string) (*entity.GiftCard, error) {
	var card entity.GiftCard
	err := r.client.WithContext(ctx).Where("code = ?", code).First(&card).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &card, nil
}

func (r *GiftGORMRepository) UpdateGiftCard(ctx context.Context, card *entity.GiftCard) error {
	return r.client.Save(ctx, card)
}

func (r *GiftGORMRepository) DeleteGiftCard(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.GiftCard{}, id)
}

func (r *GiftGORMRepository) ListGiftCards(ctx context.Context, filter GiftCardFilter) ([]*entity.GiftCard, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.GiftCard{})

	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}
	if filter.PurchasedBy != nil {
		db = db.Where("purchased_by = ?", *filter.PurchasedBy)
	}
	if filter.RecipientEmail != nil {
		db = db.Where("recipient_email = ?", *filter.RecipientEmail)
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

	var cards []*entity.GiftCard
	if err := db.Offset(offset).Limit(size).Find(&cards).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return cards, pageResp, nil
}

func (r *GiftGORMRepository) CreateGiftOrder(ctx context.Context, order *entity.GiftOrder) (*entity.GiftOrder, error) {
	err := r.client.Create(ctx, order)
	return order, err
}

func (r *GiftGORMRepository) GetGiftOrderByID(ctx context.Context, id int64) (*entity.GiftOrder, error) {
	var order entity.GiftOrder
	err := r.client.First(ctx, &order, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *GiftGORMRepository) GetGiftOrdersByOrderID(ctx context.Context, orderID int64) ([]*entity.GiftOrder, error) {
	var orders []*entity.GiftOrder
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).Find(&orders).Error
	return orders, err
}

// UpdateGiftOrder updates a gift order.
func (r *GiftGORMRepository) UpdateGiftOrder(ctx context.Context, order *entity.GiftOrder) error {
	return r.client.Save(ctx, order)
}

// DeleteGiftOrder deletes a gift order.
func (r *GiftGORMRepository) DeleteGiftOrder(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.GiftOrder{}, id)
}
package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)


// DisputeGORMRepository implements DisputeRepository using GORM.
type DisputeGORMRepository struct {
	client *database.GORMClient
}

// NewDisputeGORMRepository creates a new DisputeGORMRepository.
func NewDisputeGORMRepository(client *database.GORMClient) *DisputeGORMRepository {
	return &DisputeGORMRepository{client: client}
}

func (r *DisputeGORMRepository) CreateDispute(ctx context.Context, dispute *entity.Dispute) (*entity.Dispute, error) {
	err := r.client.Create(ctx, dispute)
	return dispute, err
}

func (r *DisputeGORMRepository) GetDisputeByID(ctx context.Context, id int64) (*entity.Dispute, error) {
	var dispute entity.Dispute
	err := r.client.First(ctx, &dispute, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &dispute, nil
}

func (r *DisputeGORMRepository) GetDisputesByPaymentID(ctx context.Context, paymentID int64) ([]*entity.Dispute, error) {
	var disputes []*entity.Dispute
	err := r.client.WithContext(ctx).Where("payment_id = ?", paymentID).Find(&disputes).Error
	return disputes, err
}

func (r *DisputeGORMRepository) GetDisputesByCustomerID(ctx context.Context, customerID int64) ([]*entity.Dispute, error) {
	var disputes []*entity.Dispute
	err := r.client.WithContext(ctx).Where("customer_id = ?", customerID).Find(&disputes).Error
	return disputes, err
}

func (r *DisputeGORMRepository) UpdateDispute(ctx context.Context, dispute *entity.Dispute) error {
	return r.client.Save(ctx, dispute)
}

func (r *DisputeGORMRepository) DeleteDispute(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.Dispute{}, id)
}

func (r *DisputeGORMRepository) ListDisputes(ctx context.Context, filter DisputeFilter) ([]*entity.Dispute, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.Dispute{})
	if filter.PaymentID != nil {
		db = db.Where("payment_id = ?", *filter.PaymentID)
	}
	if filter.CustomerID != nil {
		db = db.Where("customer_id = ?", *filter.CustomerID)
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
	var disputes []*entity.Dispute
	if err := db.Offset((page - 1) * size).Limit(size).Find(&disputes).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	return disputes, pagination.NewPageResponse(page, size, total), nil
}


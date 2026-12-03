package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)


// InvoiceGORMRepository implements InvoiceRepository using GORM.
type InvoiceGORMRepository struct {
	client *database.GORMClient
}

// NewInvoiceGORMRepository creates a new InvoiceGORMRepository.
func NewInvoiceGORMRepository(client *database.GORMClient) *InvoiceGORMRepository {
	return &InvoiceGORMRepository{client: client}
}

func (r *InvoiceGORMRepository) CreateInvoice(ctx context.Context, invoice *entity.OrderInvoice) (*entity.OrderInvoice, error) {
	err := r.client.Create(ctx, invoice)
	return invoice, err
}

func (r *InvoiceGORMRepository) GetInvoiceByID(ctx context.Context, id int64) (*entity.OrderInvoice, error) {
	var invoice entity.OrderInvoice
	err := r.client.First(ctx, &invoice, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &invoice, nil
}

func (r *InvoiceGORMRepository) GetInvoiceByOrderID(ctx context.Context, orderID int64) (*entity.OrderInvoice, error) {
	var invoice entity.OrderInvoice
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).First(&invoice).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &invoice, nil
}

func (r *InvoiceGORMRepository) GetInvoiceByNumber(ctx context.Context, invoiceNumber string) (*entity.OrderInvoice, error) {
	var invoice entity.OrderInvoice
	err := r.client.WithContext(ctx).Where("invoice_number = ?", invoiceNumber).First(&invoice).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &invoice, nil
}

func (r *InvoiceGORMRepository) UpdateInvoice(ctx context.Context, invoice *entity.OrderInvoice) error {
	return r.client.Save(ctx, invoice)
}

func (r *InvoiceGORMRepository) DeleteInvoice(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.OrderInvoice{}, id)
}

func (r *InvoiceGORMRepository) ListInvoices(ctx context.Context, filter InvoiceFilter) ([]*entity.OrderInvoice, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.OrderInvoice{})
	if filter.OrderID != nil {
		db = db.Where("order_id = ?", *filter.OrderID)
	}
	if filter.InvoiceNumber != nil {
		db = db.Where("invoice_number = ?", *filter.InvoiceNumber)
	}
	db = db.Order("created_at DESC")

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	page, size := normalizePage(filter.Page, filter.Size)
	var invoices []*entity.OrderInvoice
	if err := db.Offset((page - 1) * size).Limit(size).Find(&invoices).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	return invoices, pagination.NewPageResponse(page, size, total), nil
}


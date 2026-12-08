package repository

import (
	"context"
	"strings"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)

// OrderGORMRepository implements OrderRepository using GORM.
type OrderGORMRepository struct {
	client *database.GORMClient
}

// NewOrderGORMRepository creates a new OrderGORMRepository.
func NewOrderGORMRepository(client *database.GORMClient) *OrderGORMRepository {
	return &OrderGORMRepository{client: client}
}

// CreateOrder creates a new order.
func (r *OrderGORMRepository) CreateOrder(ctx context.Context, order *entity.Order) (*entity.Order, error) {
	err := r.client.Create(ctx, order)
	return order, err
}

// GetOrderByID retrieves an order by ID.
func (r *OrderGORMRepository) GetOrderByID(ctx context.Context, id int64) (*entity.Order, error) {
	var order entity.Order
	err := r.client.First(ctx, &order, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

// GetOrderByNumber retrieves an order by order number.
func (r *OrderGORMRepository) GetOrderByNumber(ctx context.Context, orderNumber string) (*entity.Order, error) {
	var order entity.Order
	err := r.client.WithContext(ctx).Where("order_number = ?", orderNumber).First(&order).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

// UpdateOrder updates an order.
func (r *OrderGORMRepository) UpdateOrder(ctx context.Context, order *entity.Order) error {
	return r.client.Save(ctx, order)
}

// DeleteOrder soft deletes an order.
func (r *OrderGORMRepository) DeleteOrder(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.Order{}, id)
}

// ListOrders retrieves orders with filtering and pagination.
func (r *OrderGORMRepository) ListOrders(ctx context.Context, filter OrderFilter) ([]*entity.Order, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.Order{})

	// Apply filters
	if filter.CustomerID != nil {
		db = db.Where("customer_id = ?", *filter.CustomerID)
	}
	if filter.RestaurantID != nil {
		db = db.Where("restaurant_id = ?", *filter.RestaurantID)
	}
	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}
	if filter.From != nil {
		db = db.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		db = db.Where("created_at <= ?", *filter.To)
	}

	// Apply sorting
	if filter.Sort != "" {
		parts := strings.Split(filter.Sort, ":")
		if len(parts) == 2 && parts[1] == "desc" {
			db = db.Order(parts[0] + " DESC")
		} else {
			db = db.Order(parts[0] + " ASC")
		}
	} else {
		db = db.Order("created_at DESC")
	}

	// Count total
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	var orders []*entity.Order
	if err := db.Offset(offset).Limit(size).Find(&orders).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return orders, pageResp, nil
}

// CreateOrderItems creates order items in bulk.
func (r *OrderGORMRepository) CreateOrderItems(ctx context.Context, items []*entity.OrderItem) error {
	return r.client.CreateInBatches(ctx, items, 100)
}

// GetOrderItemsByOrderID retrieves order items by order ID.
func (r *OrderGORMRepository) GetOrderItemsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	var items []*entity.OrderItem
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).Find(&items).Error
	return items, err
}

// UpdateOrderItem updates an order item.
func (r *OrderGORMRepository) UpdateOrderItem(ctx context.Context, item *entity.OrderItem) error {
	return r.client.Save(ctx, item)
}

// CreateOrderItemCustomizations creates order item customizations in bulk.
func (r *OrderGORMRepository) CreateOrderItemCustomizations(ctx context.Context, customizations []*entity.OrderItemCustomization) error {
	return r.client.CreateInBatches(ctx, customizations, 100)
}

// GetOrderItemCustomizationsByOrderItemID retrieves customizations by order item ID.
func (r *OrderGORMRepository) GetOrderItemCustomizationsByOrderItemID(ctx context.Context, orderItemID int64) ([]*entity.OrderItemCustomization, error) {
	var customizations []*entity.OrderItemCustomization
	err := r.client.WithContext(ctx).Where("order_item_id = ?", orderItemID).Find(&customizations).Error
	return customizations, err
}


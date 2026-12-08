package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"gorm.io/gorm"
)

// CreateCart creates a new cart.
func (r *OrderGORMRepository) CreateCart(ctx context.Context, cart *entity.Cart) (*entity.Cart, error) {
	err := r.client.Create(ctx, cart)
	return cart, err
}

// GetCartByID retrieves a cart by ID.
func (r *OrderGORMRepository) GetCartByID(ctx context.Context, id int64) (*entity.Cart, error) {
	var cart entity.Cart
	err := r.client.First(ctx, &cart, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &cart, nil
}

// GetCartByCustomerID retrieves a cart by customer ID.
func (r *OrderGORMRepository) GetCartByCustomerID(ctx context.Context, customerID int64) (*entity.Cart, error) {
	var cart entity.Cart
	err := r.client.WithContext(ctx).Where("customer_id = ?", customerID).First(&cart).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &cart, nil
}

// UpdateCart updates a cart.
func (r *OrderGORMRepository) UpdateCart(ctx context.Context, cart *entity.Cart) error {
	return r.client.Save(ctx, cart)
}

// DeleteCart deletes a cart.
func (r *OrderGORMRepository) DeleteCart(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.Cart{}, id)
}

// CreateCartItems creates cart items in bulk.
func (r *OrderGORMRepository) CreateCartItems(ctx context.Context, items []*entity.CartItem) error {
	return r.client.CreateInBatches(ctx, items, 100)
}

// GetCartItemsByCartID retrieves cart items by cart ID.
func (r *OrderGORMRepository) GetCartItemsByCartID(ctx context.Context, cartID int64) ([]*entity.CartItem, error) {
	var items []*entity.CartItem
	err := r.client.WithContext(ctx).Where("cart_id = ?", cartID).Find(&items).Error
	return items, err
}

// UpdateCartItem updates a cart item.
func (r *OrderGORMRepository) UpdateCartItem(ctx context.Context, item *entity.CartItem) error {
	return r.client.Save(ctx, item)
}

// DeleteCartItem deletes a cart item.
func (r *OrderGORMRepository) DeleteCartItem(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.CartItem{}, id)
}

// CreateCartItemCustomizations creates cart item customizations in bulk.
func (r *OrderGORMRepository) CreateCartItemCustomizations(ctx context.Context, customizations []*entity.CartItemCustomization) error {
	return r.client.CreateInBatches(ctx, customizations, 100)
}

// GetCartItemCustomizationsByCartItemID retrieves customizations by cart item ID.
func (r *OrderGORMRepository) GetCartItemCustomizationsByCartItemID(ctx context.Context, cartItemID int64) ([]*entity.CartItemCustomization, error) {
	var customizations []*entity.CartItemCustomization
	err := r.client.WithContext(ctx).Where("cart_item_id = ?", cartItemID).Find(&customizations).Error
	return customizations, err
}


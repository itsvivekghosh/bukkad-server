package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// OrderRepository defines the interface for order data access.
type OrderRepository interface {
	// Order operations
	CreateOrder(ctx context.Context, order *entity.Order) (*entity.Order, error)
	GetOrderByID(ctx context.Context, id int64) (*entity.Order, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*entity.Order, error)
	UpdateOrder(ctx context.Context, order *entity.Order) error
	DeleteOrder(ctx context.Context, id int64) error
	ListOrders(ctx context.Context, filter OrderFilter) ([]*entity.Order, pagination.PageResponse, error)

	// OrderItem operations
	CreateOrderItems(ctx context.Context, items []*entity.OrderItem) error
	GetOrderItemsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error)
	UpdateOrderItem(ctx context.Context, item *entity.OrderItem) error

	// OrderItemCustomization operations
	CreateOrderItemCustomizations(ctx context.Context, customizations []*entity.OrderItemCustomization) error
	GetOrderItemCustomizationsByOrderItemID(ctx context.Context, orderItemID int64) ([]*entity.OrderItemCustomization, error)

	// Cart operations
	CreateCart(ctx context.Context, cart *entity.Cart) (*entity.Cart, error)
	GetCartByID(ctx context.Context, id int64) (*entity.Cart, error)
	GetCartByCustomerID(ctx context.Context, customerID int64) (*entity.Cart, error)
	UpdateCart(ctx context.Context, cart *entity.Cart) error
	DeleteCart(ctx context.Context, id int64) error

	// CartItem operations
	CreateCartItems(ctx context.Context, items []*entity.CartItem) error
	GetCartItemsByCartID(ctx context.Context, cartID int64) ([]*entity.CartItem, error)
	UpdateCartItem(ctx context.Context, item *entity.CartItem) error
	DeleteCartItem(ctx context.Context, id int64) error

	// CartItemCustomization operations
	CreateCartItemCustomizations(ctx context.Context, customizations []*entity.CartItemCustomization) error
	GetCartItemCustomizationsByCartItemID(ctx context.Context, cartItemID int64) ([]*entity.CartItemCustomization, error)

	// Coupon operations
	CreateCoupon(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error)
	GetCouponByID(ctx context.Context, id int64) (*entity.Coupon, error)
	GetCouponByCode(ctx context.Context, code string) (*entity.Coupon, error)
	UpdateCoupon(ctx context.Context, coupon *entity.Coupon) error
	DeleteCoupon(ctx context.Context, id int64) error
	ListCoupons(ctx context.Context, filter CouponFilter) ([]*entity.Coupon, pagination.PageResponse, error)

	// CouponUsage operations
	CreateCouponUsage(ctx context.Context, usage *entity.CouponUsage) error
	GetCouponUsageByCouponID(ctx context.Context, couponID int64) ([]*entity.CouponUsage, error)
	GetCouponUsageByCustomerID(ctx context.Context, customerID int64) ([]*entity.CouponUsage, error)
}

// OrderFilter represents filter parameters for order queries.
type OrderFilter struct {
	CustomerID   *int64
	RestaurantID *int64
	Status       *string
	From         *string
	To           *string
	Page         int
	Size         int
	Sort         string
}

// CouponFilter represents filter parameters for coupon queries.
type CouponFilter struct {
	RestaurantID *int64
	Active       *bool
	Code         *string
	Page         int
	Size         int
}
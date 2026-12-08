package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/shopspring/decimal"
)

// OrderService defines the interface for order business logic.
type OrderService interface {
	// Order operations
	CreateOrder(ctx context.Context, req *dto.OrderCreateRequest) (*dto.OrderResponse, error)
	GetOrder(ctx context.Context, id int64) (*dto.OrderResponse, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*dto.OrderResponse, error)
	UpdateOrder(ctx context.Context, id int64, req *dto.OrderUpdateRequest) (*dto.OrderResponse, error)
	DeleteOrder(ctx context.Context, id int64) error
	ListOrders(ctx context.Context, filter dto.OrderFilter) ([]*dto.OrderResponse, pagination.PageResponse, error)

	// OrderItem operations
	GetOrderItems(ctx context.Context, orderID int64) ([]*dto.OrderItemResponse, error)

	// Cart operations
	CreateCart(ctx context.Context, req *dto.CartCreateRequest) (*dto.CartResponse, error)
	GetCart(ctx context.Context, id int64) (*dto.CartResponse, error)
	GetCartByCustomerID(ctx context.Context, customerID int64) (*dto.CartResponse, error)
	UpdateCart(ctx context.Context, id int64, req *dto.CartUpdateRequest) (*dto.CartResponse, error)
	DeleteCart(ctx context.Context, id int64) error
	AddCartItem(ctx context.Context, cartID int64, req *dto.CartItemRequest) (*dto.CartItemResponse, error)
	GetCartItems(ctx context.Context, cartID int64) ([]*dto.CartItemResponse, error)
	UpdateCartItem(ctx context.Context, id int64, req *dto.CartItemRequest) (*dto.CartItemResponse, error)
	DeleteCartItem(ctx context.Context, id int64) error

	// Coupon operations
	CreateCoupon(ctx context.Context, req *dto.CouponCreateRequest) (*dto.CouponResponse, error)
	GetCoupon(ctx context.Context, id int64) (*dto.CouponResponse, error)
	GetCouponByCode(ctx context.Context, code string) (*dto.CouponResponse, error)
	UpdateCoupon(ctx context.Context, id int64, req *dto.CouponUpdateRequest) (*dto.CouponResponse, error)
	DeleteCoupon(ctx context.Context, id int64) error
	ListCoupons(ctx context.Context, filter dto.CouponFilter) ([]*dto.CouponResponse, pagination.PageResponse, error)
	ValidateCoupon(ctx context.Context, code string, subtotal decimal.Decimal) (*dto.CouponResponse, error)

	// Timeline operations
	GetOrderTimeline(ctx context.Context, orderID int64) ([]*dto.TimelineEventResponse, error)
	AddTimelineEvent(ctx context.Context, orderID int64, eventType, status, message string, actorID *int64, actorRole string) (*dto.TimelineEventResponse, error)

	// Delivery proof operations
	GetDeliveryProof(ctx context.Context, orderID int64) (*dto.DeliveryProofResponse, error)
	UpdateDeliveryProof(ctx context.Context, orderID int64, req *dto.DeliveryProofUpdateRequest) (*dto.DeliveryProofResponse, error)

	// ETA operations
	GetOrderETAs(ctx context.Context, orderID int64) ([]*dto.ETASnapshotResponse, error)
}
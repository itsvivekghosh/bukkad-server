package order

import (
	"context"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/jackc/pgx/v5"
)

// RepositoryInterface is the combined interface for backward compatibility.
// It embeds all the smaller repository interfaces.
type RepositoryInterface interface {
	OrderRepositoryInterface
	OrderItemRepositoryInterface
	TimelineRepositoryInterface
	CouponRepositoryInterface
	ScheduledOrderRepositoryInterface
	GiftOrderRepositoryInterface
	GiftCardRepositoryInterface
	SubscriptionRepositoryInterface
	DeliveryRepositoryInterface
	GroupOrderRepositoryInterface
	CartRepositoryInterface
	SettlementRepositoryInterface

	// Transaction executes fn within a database transaction.
	Transaction(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error

	// Additional methods not covered by the smaller interfaces
	GetOrderByNumber(ctx context.Context, orderNumber string) (*order_domain.Order, error)
	UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error
	GetPaymentsByOrderID(ctx context.Context, orderID int64) ([]*order_domain.Payment, error)
	GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order_domain.OrderDeliveryProof, error)
	ListGiftCards(ctx context.Context, customerID int64) ([]*order_domain.GiftCard, error)
	UpdateOrderDeliveryProof(ctx context.Context, proof *order_domain.OrderDeliveryProof) error
	GetNextDelivery(ctx context.Context, planID int64) (*order_domain.SubscriptionDelivery, error)
	GetDueDeliveries(ctx context.Context) ([]*order_domain.SubscriptionDelivery, error)
	GetCartItemCustomizations(ctx context.Context, cartItemID int64) ([]*order_domain.CartItemCustomization, error)
	ResolveLegacyCustomerID(ctx context.Context, sub string) (int64, error)
}
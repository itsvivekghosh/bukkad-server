package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// GiftRepository defines the interface for gift card and gift order data access.
type GiftRepository interface {
	// GiftCard operations
	CreateGiftCard(ctx context.Context, card *entity.GiftCard) (*entity.GiftCard, error)
	GetGiftCardByID(ctx context.Context, id int64) (*entity.GiftCard, error)
	GetGiftCardByCode(ctx context.Context, code string) (*entity.GiftCard, error)
	UpdateGiftCard(ctx context.Context, card *entity.GiftCard) error
	DeleteGiftCard(ctx context.Context, id int64) error
	ListGiftCards(ctx context.Context, filter GiftCardFilter) ([]*entity.GiftCard, pagination.PageResponse, error)

	// GiftOrder operations
	CreateGiftOrder(ctx context.Context, order *entity.GiftOrder) (*entity.GiftOrder, error)
	GetGiftOrderByID(ctx context.Context, id int64) (*entity.GiftOrder, error)
	GetGiftOrdersByOrderID(ctx context.Context, orderID int64) ([]*entity.GiftOrder, error)
	UpdateGiftOrder(ctx context.Context, order *entity.GiftOrder) error
	DeleteGiftOrder(ctx context.Context, id int64) error
}

// GiftCardFilter represents filter parameters for gift card queries.
type GiftCardFilter struct {
	Status       *string
	PurchasedBy  *int64
	RecipientEmail *string
	Page         int
	Size         int
}
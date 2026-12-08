package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// GiftService defines the interface for gift card and gift order business logic.
type GiftService interface {
	// GiftCard operations
	CreateGiftCard(ctx context.Context, req *dto.GiftCardCreateRequest) (*dto.GiftCardResponse, error)
	GetGiftCard(ctx context.Context, id int64) (*dto.GiftCardResponse, error)
	GetGiftCardByCode(ctx context.Context, code string) (*dto.GiftCardResponse, error)
	UpdateGiftCard(ctx context.Context, id int64, req *dto.GiftCardUpdateRequest) (*dto.GiftCardResponse, error)
	DeleteGiftCard(ctx context.Context, id int64) error
	ListGiftCards(ctx context.Context, filter dto.GiftCardFilter) ([]*dto.GiftCardResponse, *pagination.PageResponse, error)

	// GiftOrder operations
	CreateGiftOrder(ctx context.Context, req *dto.GiftOrderCreateRequest) (*dto.GiftOrderResponse, error)
	GetGiftOrder(ctx context.Context, id int64) (*dto.GiftOrderResponse, error)
	GetGiftOrdersByOrderID(ctx context.Context, orderID int64) ([]*dto.GiftOrderResponse, error)
	UpdateGiftOrder(ctx context.Context, id int64, req *dto.GiftOrderCreateRequest) (*dto.GiftOrderResponse, error)
	DeleteGiftOrder(ctx context.Context, id int64) error
}
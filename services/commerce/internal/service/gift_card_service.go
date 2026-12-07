package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- Gift Card Service ----

type GiftCardService struct {
	cardRepo repository.GiftCardRepository
}

func NewGiftCardService(cardRepo repository.GiftCardRepository) *GiftCardService {
	return &GiftCardService{cardRepo: cardRepo}
}

type GiftCardRequest struct {
	Code           string  `json:"code"`
	Amount         float64 `json:"amount"`
	PurchasedBy    *int64  `json:"purchased_by,omitempty"`
	RecipientEmail string  `json:"recipient_email,omitempty"`
	RecipientName  string  `json:"recipient_name,omitempty"`
	Message        string  `json:"message,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
}

type GiftCardResponse struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Amount       float64   `json:"amount"`
	Balance      float64   `json:"balance"`
	Status       string    `json:"status"`
	PurchasedBy  *int64    `json:"purchased_by,omitempty"`
	RecipientEmail string   `json:"recipient_email,omitempty"`
	RecipientName  string    `json:"recipient_name,omitempty"`
	Message      string    `json:"message,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

func (s *GiftCardService) CreateGiftCard(ctx context.Context, req GiftCardRequest) (*GiftCardResponse, error) {
	if req.Code == "" {
		return nil, errors.New("gift card code is required")
	}
	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	card := &entity.GiftCard{
		Code:          req.Code,
		Amount:        req.Amount,
		Balance:       req.Amount,
		Status:        entity.GiftCardStatusActive,
		PurchasedBy:   req.PurchasedBy,
		RecipientEmail: req.RecipientEmail,
		RecipientName:  req.RecipientName,
		Message:       req.Message,
		ExpiresAt:     req.ExpiresAt,
		CreatedAt:     time.Now(),
	}
	if err := s.cardRepo.Create(ctx, card); err != nil {
		return nil, fmt.Errorf("failed to create gift card: %w", err)
	}
	return giftCardResponse(card), nil
}

func (s *GiftCardService) RedeemGiftCard(ctx context.Context, code string, amount float64) (*GiftCardResponse, error) {
	card, err := s.cardRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, errors.New("gift card not found")
	}
	if card.Status != entity.GiftCardStatusActive {
		return nil, errors.New("gift card is not active")
	}
	if card.Balance < amount {
		return nil, errors.New("insufficient gift card balance")
	}
	if card.ExpiresAt != nil && card.ExpiresAt.Before(time.Now()) {
		card.Status = entity.GiftCardStatusExpired
		s.cardRepo.Update(ctx, card)
		return nil, errors.New("gift card has expired")
	}
	card.Balance -= amount
	if card.Balance <= 0 {
		card.Status = entity.GiftCardStatusExhausted
	} else {
		card.Status = entity.GiftCardStatusRedeemed
	}
	if err := s.cardRepo.Update(ctx, card); err != nil {
		return nil, err
	}
	return giftCardResponse(card), nil
}

// GetGiftCard returns a gift card by ID.
func (s *GiftCardService) GetGiftCard(ctx context.Context, id int64) (*GiftCardResponse, error) {
	card, err := s.cardRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("gift card not found")
	}
	return giftCardResponse(card), nil
}

// ListGiftCardsByPurchaser returns gift cards purchased by a user.
func (s *GiftCardService) ListGiftCardsByPurchaser(ctx context.Context, purchasedBy int64, offset, limit int) ([]*GiftCardResponse, error) {
	cards, err := s.cardRepo.FindByPurchasedBy(ctx, purchasedBy, offset, limit)
	if err != nil {
		return nil, err
	}
	out := make([]*GiftCardResponse, len(cards))
	for i, c := range cards {
		out[i] = giftCardResponse(c)
	}
	return out, nil
}

func giftCardResponse(c *entity.GiftCard) *GiftCardResponse {
	return &GiftCardResponse{
		ID:           c.ID,
		Code:         c.Code,
		Amount:       c.Amount,
		Balance:      c.Balance,
		Status:       c.Status,
		PurchasedBy:  c.PurchasedBy,
		RecipientEmail: c.RecipientEmail,
		RecipientName:  c.RecipientName,
		Message:      c.Message,
		ExpiresAt:    c.ExpiresAt,
	}
}
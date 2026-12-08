package order

import (
	"context"

	"github.com/bhukkad/commerce/internal/domain/order"
)

// GiftCardRepositoryInterface defines gift card repository operations.
type GiftCardRepositoryInterface interface {
	GetGiftCardByCode(ctx context.Context, code string) (*order.GiftCard, error)
	CreateGiftCard(ctx context.Context, g *order.GiftCard) (*order.GiftCard, error)
	RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order.GiftCard, error)
	ListGiftCards(ctx context.Context, customerID int64) ([]*order.GiftCard, error)
}

func (r *Repository) GetGiftCardByCode(ctx context.Context, code string) (*order.GiftCard, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, code, balance, status, created_at, expires_at, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at FROM gift_cards WHERE code = $1`
	var g order.GiftCard
	err := r.db.QueryRow(ctx, query, code).Scan(
		&g.ID, &g.Code, &g.Balance, &g.Status, &g.CreatedAt, &g.ExpiresAt,
		&g.Amount, &g.PurchasedBy, &g.RecipientEmail, &g.RecipientName, &g.Message, &g.RedeemedBy, &g.RedeemedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) CreateGiftCard(ctx context.Context, g *order.GiftCard) (*order.GiftCard, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO gift_cards (code, balance, status, created_at, updated_at, expires_at, amount, purchased_by, recipient_email, recipient_name, message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		g.Code, g.Balance, g.Status, g.CreatedAt, g.UpdatedAt, g.ExpiresAt,
		g.Amount, g.PurchasedBy, g.RecipientEmail, g.RecipientName, g.Message,
	).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *Repository) RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order.GiftCard, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE gift_cards SET
			status = 'REDEEMED',
			redeemed_by = $2,
			redeemed_at = NOW()
		WHERE code = $1 AND status = 'ACTIVE'
		RETURNING id, code, balance, status, created_at, expires_at, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at
	`
	var g order.GiftCard
	err := r.db.QueryRow(ctx, query, code, customerID).Scan(
		&g.ID, &g.Code, &g.Balance, &g.Status, &g.CreatedAt, &g.ExpiresAt,
		&g.Amount, &g.PurchasedBy, &g.RecipientEmail, &g.RecipientName, &g.Message, &g.RedeemedBy, &g.RedeemedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) ListGiftCards(ctx context.Context, customerID int64) ([]*order.GiftCard, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, code, balance, status, created_at, expires_at, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at FROM gift_cards WHERE purchased_by = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []*order.GiftCard
	for rows.Next() {
		var g order.GiftCard
		err := rows.Scan(
			&g.ID, &g.Code, &g.Balance, &g.Status, &g.CreatedAt, &g.ExpiresAt,
			&g.Amount, &g.PurchasedBy, &g.RecipientEmail, &g.RecipientName, &g.Message,
			&g.RedeemedBy, &g.RedeemedAt,
		)
		if err != nil {
			return nil, err
		}
		cards = append(cards, &g)
	}
	return cards, rows.Err()
}
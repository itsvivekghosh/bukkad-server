package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

)

// GiftJDBCRepository implements GiftRepository using native SQL.
type GiftJDBCRepository struct {
	client *database.SQLClient
}

// NewGiftJDBCRepository creates a new GiftJDBCRepository.
func NewGiftJDBCRepository(client *database.SQLClient) *GiftJDBCRepository {
	return &GiftJDBCRepository{client: client}
}

func (r *GiftJDBCRepository) CreateGiftCard(ctx context.Context, card *entity.GiftCard) (*entity.GiftCard, error) {
	query := `INSERT INTO gift_cards (code, balance, status, amount, purchased_by, recipient_email, recipient_name, message, expires_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id, created_at, updated_at`
	err := r.client.QueryRow(ctx, query, card.Code, card.Balance, card.Status, card.Amount, card.PurchasedBy, card.RecipientEmail, card.RecipientName, card.Message, card.ExpiresAt).Scan(&card.ID, &card.CreatedAt, &card.UpdatedAt)
	return card, err
}

func (r *GiftJDBCRepository) GetGiftCardByID(ctx context.Context, id int64) (*entity.GiftCard, error) {
	query := `SELECT id, code, balance, status, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at, expires_at, created_at, updated_at FROM gift_cards WHERE id = $1 AND deleted_at IS NULL`
	var card entity.GiftCard
	err := r.client.QueryRow(ctx, query, id).Scan(&card.ID, &card.Code, &card.Balance, &card.Status, &card.Amount, &card.PurchasedBy, &card.RecipientEmail, &card.RecipientName, &card.Message, &card.RedeemedBy, &card.RedeemedAt, &card.ExpiresAt, &card.CreatedAt, &card.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &card, err
}

func (r *GiftJDBCRepository) GetGiftCardByCode(ctx context.Context, code string) (*entity.GiftCard, error) {
	query := `SELECT id, code, balance, status, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at, expires_at, created_at, updated_at FROM gift_cards WHERE code = $1 AND deleted_at IS NULL`
	var card entity.GiftCard
	err := r.client.QueryRow(ctx, query, code).Scan(&card.ID, &card.Code, &card.Balance, &card.Status, &card.Amount, &card.PurchasedBy, &card.RecipientEmail, &card.RecipientName, &card.Message, &card.RedeemedBy, &card.RedeemedAt, &card.ExpiresAt, &card.CreatedAt, &card.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &card, err
}

func (r *GiftJDBCRepository) UpdateGiftCard(ctx context.Context, card *entity.GiftCard) error {
	query := `UPDATE gift_cards SET balance = $2, status = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, card.ID, card.Balance, card.Status)
	return err
}

func (r *GiftJDBCRepository) DeleteGiftCard(ctx context.Context, id int64) error {
	query := `UPDATE gift_cards SET deleted_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

func (r *GiftJDBCRepository) ListGiftCards(ctx context.Context, filter GiftCardFilter) ([]*entity.GiftCard, pagination.PageResponse, error) {
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1
	if filter.Status != nil {
		whereClause += " AND status = $" + itoa(argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.PurchasedBy != nil {
		whereClause += " AND purchased_by = $" + itoa(argIndex)
		args = append(args, *filter.PurchasedBy)
		argIndex++
	}
	if filter.RecipientEmail != nil {
		whereClause += " AND recipient_email = $" + itoa(argIndex)
		args = append(args, *filter.RecipientEmail)
		argIndex++
	}

	countQuery := "SELECT COUNT(*) FROM gift_cards " + whereClause
	var total int64
	if err := r.client.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, pagination.PageResponse{}, err
	}
	page, size := normalizePage(filter.Page, filter.Size)
	selectQuery := "SELECT id, code, balance, status, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at, expires_at, created_at, updated_at FROM gift_cards " + whereClause + " ORDER BY created_at DESC LIMIT $" + itoa(argIndex) + " OFFSET $" + itoa(argIndex+1)
	args = append(args, size, (page-1)*size)
	rows, err := r.client.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, pagination.PageResponse{}, err
	}
	defer rows.Close()

	var cards []*entity.GiftCard
	for rows.Next() {
		var card entity.GiftCard
		if err := rows.Scan(&card.ID, &card.Code, &card.Balance, &card.Status, &card.Amount, &card.PurchasedBy, &card.RecipientEmail, &card.RecipientName, &card.Message, &card.RedeemedBy, &card.RedeemedAt, &card.ExpiresAt, &card.CreatedAt, &card.UpdatedAt); err != nil {
			return nil, pagination.PageResponse{}, err
		}
		cards = append(cards, &card)
	}
	return cards, pagination.NewPageResponse(page, size, total), nil
}

func (r *GiftJDBCRepository) CreateGiftOrder(ctx context.Context, order *entity.GiftOrder) (*entity.GiftOrder, error) {
	query := `INSERT INTO gift_orders (order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at`
	err := r.client.QueryRow(ctx, query, order.OrderID, order.SenderUserID, order.RecipientName, order.RecipientPhone, order.RecipientAddressID, order.Message).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	return order, err
}

func (r *GiftJDBCRepository) GetGiftOrderByID(ctx context.Context, id int64) (*entity.GiftOrder, error) {
	query := `SELECT id, order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message, created_at, updated_at FROM gift_orders WHERE id = $1`
	var order entity.GiftOrder
	err := r.client.QueryRow(ctx, query, id).Scan(&order.ID, &order.OrderID, &order.SenderUserID, &order.RecipientName, &order.RecipientPhone, &order.RecipientAddressID, &order.Message, &order.CreatedAt, &order.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &order, err
}

func (r *GiftJDBCRepository) GetGiftOrdersByOrderID(ctx context.Context, orderID int64) ([]*entity.GiftOrder, error) {
	query := `SELECT id, order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message, created_at, updated_at FROM gift_orders WHERE order_id = $1`
	rows, err := r.client.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.GiftOrder
	for rows.Next() {
		var order entity.GiftOrder
		if err := rows.Scan(&order.ID, &order.OrderID, &order.SenderUserID, &order.RecipientName, &order.RecipientPhone, &order.RecipientAddressID, &order.Message, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &order)
	}
	return orders, nil
}

func (r *GiftJDBCRepository) UpdateGiftOrder(ctx context.Context, order *entity.GiftOrder) error {
	query := `UPDATE gift_orders SET recipient_name = $2, recipient_phone = $3, message = $4, updated_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, order.ID, order.RecipientName, order.RecipientPhone, order.Message)
	return err
}

func (r *GiftJDBCRepository) DeleteGiftOrder(ctx context.Context, id int64) error {
	query := `DELETE FROM gift_orders WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// helper functions
func normalizePage(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return page, size
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}

var _ = uuid.UUID{}
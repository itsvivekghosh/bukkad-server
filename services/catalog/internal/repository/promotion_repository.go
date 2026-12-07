package repository

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// PromotionRepository handles promotion campaign persistence and usage counts.
type PromotionRepository interface {
	CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	DeletePromotion(ctx context.Context, id uuid.UUID) error
	GetPromotionByID(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error)
	FindActivePromotions(ctx context.Context, now time.Time) ([]*model.RestaurantPromotion, error)
	ListPromotionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error)
	CountUsageByCampaign(ctx context.Context, campaignID uuid.UUID) (int, error)
	CountUsageByCampaignAndUser(ctx context.Context, campaignID, userID uuid.UUID) (int, error)
}

type promotionRepository struct {
	db *database.Pool
}

// NewPromotionRepository constructs a PromotionRepository backed by pgx.
func NewPromotionRepository(db *database.Pool) PromotionRepository {
	return &promotionRepository{db: db}
}

const promotionColumns = `id, restaurant_id, name, description, campaign_type, discount_percent, flat_discount_amount, max_discount_amount, min_order_amount, free_delivery, priority, usage_limit, per_user_limit, buy_quantity, get_quantity, get_discount_percent, applicable_menu_item_id, starts_at, ends_at, is_active, created_at, updated_at`

func scanPromotion(row interface{ Scan(...interface{}) error }) (*model.RestaurantPromotion, error) {
	var p model.RestaurantPromotion
	err := row.Scan(
		&p.ID, &p.RestaurantID, &p.Name, &p.Description, &p.CampaignType,
		&p.DiscountPercent, &p.FlatDiscountAmount, &p.MaxDiscountAmount, &p.MinOrderAmount,
		&p.FreeDelivery, &p.Priority, &p.UsageLimit, &p.PerUserLimit,
		&p.BuyQuantity, &p.GetQuantity, &p.GetDiscountPercent, &p.ApplicableMenuItemID,
		&p.StartsAt, &p.EndsAt, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *promotionRepository) CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	query := `INSERT INTO restaurant_promotions (` + promotionColumns + `) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22)`
	_, err := r.db.GetPool().Exec(ctx, query,
		promotion.ID, promotion.RestaurantID, promotion.Name, promotion.Description, promotion.CampaignType,
		promotion.DiscountPercent, promotion.FlatDiscountAmount, promotion.MaxDiscountAmount, promotion.MinOrderAmount,
		promotion.FreeDelivery, promotion.Priority, promotion.UsageLimit, promotion.PerUserLimit,
		promotion.BuyQuantity, promotion.GetQuantity, promotion.GetDiscountPercent, promotion.ApplicableMenuItemID,
		promotion.StartsAt, promotion.EndsAt, promotion.IsActive, promotion.CreatedAt, promotion.UpdatedAt,
	)
	return err
}

func (r *promotionRepository) UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	query := `UPDATE restaurant_promotions SET restaurant_id = $2, name = $3, description = $4, campaign_type = $5,
		discount_percent = $6, flat_discount_amount = $7, max_discount_amount = $8, min_order_amount = $9,
		free_delivery = $10, priority = $11, usage_limit = $12, per_user_limit = $13, buy_quantity = $14,
		get_quantity = $15, get_discount_percent = $16, applicable_menu_item_id = $17, starts_at = $18,
		ends_at = $19, is_active = $20, updated_at = $21 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query,
		promotion.ID, promotion.RestaurantID, promotion.Name, promotion.Description, promotion.CampaignType,
		promotion.DiscountPercent, promotion.FlatDiscountAmount, promotion.MaxDiscountAmount, promotion.MinOrderAmount,
		promotion.FreeDelivery, promotion.Priority, promotion.UsageLimit, promotion.PerUserLimit,
		promotion.BuyQuantity, promotion.GetQuantity, promotion.GetDiscountPercent, promotion.ApplicableMenuItemID,
		promotion.StartsAt, promotion.EndsAt, promotion.IsActive, promotion.UpdatedAt,
	)
	return err
}

func (r *promotionRepository) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM restaurant_promotions WHERE id = $1`, id)
	return err
}

func (r *promotionRepository) GetPromotionByID(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM restaurant_promotions WHERE id = $1`
	return scanPromotion(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *promotionRepository) FindActivePromotions(ctx context.Context, now time.Time) ([]*model.RestaurantPromotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM restaurant_promotions
		WHERE is_active = true AND starts_at <= $1 AND ends_at >= $1
		ORDER BY priority DESC, created_at ASC`
	rows, err := r.db.GetPool().Query(ctx, query, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []*model.RestaurantPromotion
	for rows.Next() {
		p, err := scanPromotion(rows)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, p)
	}
	return promotions, rows.Err()
}

func (r *promotionRepository) ListPromotionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error) {
	query := `SELECT ` + promotionColumns + ` FROM restaurant_promotions
		WHERE restaurant_id = $1 OR restaurant_id IS NULL
		ORDER BY priority DESC, created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var promotions []*model.RestaurantPromotion
	for rows.Next() {
		p, err := scanPromotion(rows)
		if err != nil {
			return nil, err
		}
		promotions = append(promotions, p)
	}
	return promotions, rows.Err()
}

func (r *promotionRepository) CountUsageByCampaign(ctx context.Context, campaignID uuid.UUID) (int, error) {
	var count int
	err := r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM promotion_usages WHERE campaign_id = $1`, campaignID).Scan(&count)
	return count, err
}

func (r *promotionRepository) CountUsageByCampaignAndUser(ctx context.Context, campaignID, userID uuid.UUID) (int, error) {
	var count int
	err := r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM promotion_usages WHERE campaign_id = $1 AND user_id = $2`, campaignID, userID).Scan(&count)
	return count, err
}
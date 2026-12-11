package repository

import (
	"context"
	"encoding/json"

	"github.com/bhukkad/identity/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlatformRepository struct {
	db *pgxpool.Pool
}

func NewPlatformRepository(db *pgxpool.Pool) *PlatformRepository {
	return &PlatformRepository{db: db}
}

func (r *PlatformRepository) GetPlatformCities(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx,
		`SELECT DISTINCT city FROM restaurants WHERE city IS NOT NULL ORDER BY city`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cities := make([]string, 0)
	for rows.Next() {
		var city string
		if err := rows.Scan(&city); err == nil {
			cities = append(cities, city)
		}
	}
	return cities, nil
}

func (r *PlatformRepository) GetMembershipPlans(ctx context.Context) ([]*model.MembershipPlan, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, description, price_cents, currency, features FROM membership_plans WHERE is_active = true ORDER BY price_cents ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	plans := make([]*model.MembershipPlan, 0)
	for rows.Next() {
		var plan model.MembershipPlan
		var featuresJSON []byte
		if err := rows.Scan(&plan.ID, &plan.Name, &plan.Description, &plan.Price, &plan.Currency, &featuresJSON); err != nil {
			return nil, err
		}
		if len(featuresJSON) > 0 {
			_ = json.Unmarshal(featuresJSON, &plan.Features)
		}
		plans = append(plans, &plan)
	}
	return plans, rows.Err()
}

// SubscribeUser records a membership subscription for a user.
func (r *PlatformRepository) SubscribeUser(ctx context.Context, sub *model.UserSubscription) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_subscriptions (id, user_id, plan_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())`,
		sub.ID, sub.UserID, sub.PlanID, sub.Status)
	return err
}

package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/bhukkad/identity/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PlatformRepository struct {
	db *pgxpool.Pool
}

func NewPlatformRepository(db *pgxpool.Pool) *PlatformRepository {
	return &PlatformRepository{db: db}
}

// CreateCity inserts a managed city.
func (r *PlatformRepository) CreateCity(ctx context.Context, name string) (string, error) {
	var id string
	err := r.db.QueryRow(ctx, `INSERT INTO cities (name) VALUES ($1) ON CONFLICT (name) DO NOTHING RETURNING id::text`, name).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	if id == "" {
		return "", fmt.Errorf("city already exists")
	}
	return id, nil
}

// DeleteCity deletes a managed city by id.
func (r *PlatformRepository) DeleteCity(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM cities WHERE id = $1`, id)
	return err
}

// ListManagedCities returns admin-managed city names.
func (r *PlatformRepository) ListManagedCities(ctx context.Context) ([]string, error) {
	rows, err := r.db.Query(ctx, `SELECT name FROM cities WHERE is_active = true ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cities []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		cities = append(cities, n)
	}
	return cities, rows.Err()
}

func (r *PlatformRepository) GetPlatformCities(ctx context.Context) ([]string, error) {
	// In per-service-DB topology the identity DB has no restaurants table;
	// return an empty list instead of failing with 42703/42P01.
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT to_regclass('public.restaurants') IS NOT NULL`).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return []string{}, nil
	}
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

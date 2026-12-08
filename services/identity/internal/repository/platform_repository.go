package repository

import (
	"context"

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

func (r *PlatformRepository) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	// Tenants are not yet modeled; return a deterministic stub derived from domain.
	return &model.Tenant{
		Domain:   domain,
		TenantID: domain,
		Status:   "active",
		Features: map[string]bool{},
	}, nil
}
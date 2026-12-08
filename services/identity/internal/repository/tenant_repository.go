package repository

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TenantRepository struct {
	db *pgxpool.Pool
}

func NewTenantRepository(db *pgxpool.Pool) *TenantRepository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	// Tenants are not yet modeled; return a deterministic stub derived from domain.
	return &model.Tenant{
		Domain:   domain,
		TenantID: domain,
		Status:   "active",
		Features: map[string]bool{},
	}, nil
}

func (r *TenantRepository) VerifyTenantDomain(ctx context.Context, tenantID string) (*model.Tenant, error) {
	id, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, err
	}
	return &model.Tenant{
		ID:       id,
		TenantID: tenantID,
		Verified: true,
	}, nil
}

func (r *TenantRepository) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	return &model.TenantFeature{
		TenantID: tenantID,
		Flag:     flag,
		Enabled:  false,
	}, nil
}

func (r *TenantRepository) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	return &model.TenantFeature{
		TenantID: tenantID,
		Flag:     flag,
		Enabled:  enabled,
	}, nil
}
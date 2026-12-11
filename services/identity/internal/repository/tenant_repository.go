package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TenantRepository struct {
	db *pgxpool.Pool
}

func NewTenantRepository(db *pgxpool.Pool) *TenantRepository {
	return &TenantRepository{db: db}
}

const tenantColumns = `id, name, slug, owner_id, domain, status, features, created_at, updated_at`

func scanTenant(row pgx.Row) (*model.Tenant, error) {
	var t model.Tenant
	var featuresJSON []byte
	err := row.Scan(&t.ID, &t.Name, &t.Slug, &t.OwnerID, &t.Domain, &t.Status, &featuresJSON, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	t.TenantID = t.ID.String()
	t.Verified = t.Status == "active"
	t.Enabled = t.Status == "active"
	t.Features = map[string]bool{}
	if len(featuresJSON) > 0 {
		_ = json.Unmarshal(featuresJSON, &t.Features)
	}
	return &t, nil
}

func (r *TenantRepository) GetTenantByDomain(ctx context.Context, domain string) (*model.Tenant, error) {
	t, err := scanTenant(r.db.QueryRow(ctx, `SELECT `+tenantColumns+` FROM tenants WHERE domain = $1`, domain))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (r *TenantRepository) GetTenantFeature(ctx context.Context, tenantID, flag string) (*model.TenantFeature, error) {
	id, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, err
	}
	t, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	enabled := false
	if t != nil && t.Features != nil {
		enabled = t.Features[flag]
	}
	return &model.TenantFeature{TenantID: tenantID, Flag: flag, Enabled: enabled}, nil
}

func (r *TenantRepository) SetTenantFeature(ctx context.Context, tenantID, flag string, enabled bool) (*model.TenantFeature, error) {
	id, err := uuid.Parse(tenantID)
	if err != nil {
		return nil, err
	}
	t, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errors.New("tenant not found")
	}
	if t.Features == nil {
		t.Features = map[string]bool{}
	}
	t.Features[flag] = enabled
	featuresJSON, err := json.Marshal(t.Features)
	if err != nil {
		return nil, err
	}
	if _, err := r.db.Exec(ctx, `UPDATE tenants SET features = $2, updated_at = NOW() WHERE id = $1`, id, featuresJSON); err != nil {
		return nil, err
	}
	return &model.TenantFeature{TenantID: tenantID, Flag: flag, Enabled: enabled}, nil
}

func (r *TenantRepository) List(ctx context.Context) ([]*model.Tenant, error) {
	return r.list(ctx)
}

func (r *TenantRepository) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	return r.list(ctx)
}

func (r *TenantRepository) list(ctx context.Context) ([]*model.Tenant, error) {
	rows, err := r.db.Query(ctx, `SELECT `+tenantColumns+` FROM tenants ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tenants := make([]*model.Tenant, 0)
	for rows.Next() {
		t, err := scanTenant(rows)
		if err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, rows.Err()
}

func (r *TenantRepository) Create(ctx context.Context, tenant *model.Tenant) error {
	if tenant.ID == uuid.Nil {
		tenant.ID = uuid.New()
	}
	if tenant.Features == nil {
		tenant.Features = map[string]bool{}
	}
	if tenant.Status == "" {
		if tenant.Enabled {
			tenant.Status = "active"
		} else {
			tenant.Status = "inactive"
		}
	}
	featuresJSON, err := json.Marshal(tenant.Features)
	if err != nil {
		return err
	}
	return r.db.QueryRow(ctx,
		`INSERT INTO tenants (id, name, slug, owner_id, domain, status, features, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,NOW(),NOW()) RETURNING created_at, updated_at`,
		tenant.ID, tenant.Name, tenant.Slug, tenant.OwnerID, tenant.Domain, tenant.Status, featuresJSON).
		Scan(&tenant.CreatedAt, &tenant.UpdatedAt)
}

func (r *TenantRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	t, err := scanTenant(r.db.QueryRow(ctx, `SELECT `+tenantColumns+` FROM tenants WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return t, err
}

func (r *TenantRepository) Update(ctx context.Context, tenant *model.Tenant) error {
	if tenant.Features == nil {
		tenant.Features = map[string]bool{}
	}
	featuresJSON, err := json.Marshal(tenant.Features)
	if err != nil {
		return err
	}
	status := tenant.Status
	if status == "" {
		if tenant.Enabled {
			status = "active"
		} else {
			status = "inactive"
		}
	}
	_, err = r.db.Exec(ctx,
		`UPDATE tenants SET name = $2, slug = $3, owner_id = $4, domain = $5, status = $6, features = $7, updated_at = NOW() WHERE id = $1`,
		tenant.ID, tenant.Name, tenant.Slug, tenant.OwnerID, tenant.Domain, status, featuresJSON)
	return err
}

func (r *TenantRepository) Delete(ctx context.Context, id uuid.UUID) error {
	// Soft-deactivate to match Java tenant lifecycle (no hard delete endpoint).
	_, err := r.db.Exec(ctx, `UPDATE tenants SET status = 'inactive', updated_at = NOW() WHERE id = $1`, id)
	return err
}

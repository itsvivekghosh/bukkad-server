package repository

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// ExtendedRepository handles extended catalog operations (pricing, alerts, tenants, bulk)
type ExtendedRepository struct{ db *database.Pool }

func NewExtendedRepository(db *database.Pool) *ExtendedRepository { return &ExtendedRepository{db: db} }

func (r *ExtendedRepository) CreatePricingRule(ctx context.Context, p *model.DynamicPricingRule) error {
	q := `INSERT INTO dynamic_pricing_rules (id, restaurant_id, name, multiplier, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err := r.db.GetPool().Exec(ctx, q, p.ID, p.RestaurantID, p.Name, p.Multiplier, p.IsActive, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *ExtendedRepository) GetPricingRule(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error) {
	q := `SELECT id, restaurant_id, name, multiplier, is_active, created_at, updated_at FROM dynamic_pricing_rules WHERE id=$1`
	var p model.DynamicPricingRule
	err := r.db.GetPool().QueryRow(ctx, q, id).Scan(&p.ID, &p.RestaurantID, &p.Name, &p.Multiplier, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ExtendedRepository) ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error) {
	q := `SELECT id, restaurant_id, name, multiplier, is_active, created_at, updated_at FROM dynamic_pricing_rules WHERE restaurant_id=$1 AND is_active=true`
	rows, err := r.db.GetPool().Query(ctx, q, restaurantID)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*model.DynamicPricingRule
	for rows.Next() {
		var p model.DynamicPricingRule
		if err := rows.Scan(&p.ID, &p.RestaurantID, &p.Name, &p.Multiplier, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil { return nil, err }
		out = append(out, &p)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) UpdatePricingRule(ctx context.Context, p *model.DynamicPricingRule) error {
	p.UpdatedAt = time.Now()
	_, err := r.db.GetPool().Exec(ctx, `UPDATE dynamic_pricing_rules SET name=$2, multiplier=$3, is_active=$4, updated_at=$5 WHERE id=$1`, p.ID, p.Name, p.Multiplier, p.IsActive, p.UpdatedAt)
	return err
}

func (r *ExtendedRepository) DeletePricingRule(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM dynamic_pricing_rules WHERE id=$1`, id)
	return err
}

func (r *ExtendedRepository) CreateInventoryAlert(ctx context.Context, a *model.InventoryAlert) error {
	q := `INSERT INTO inventory_alerts (id, menu_item_id, current_stock, threshold, acknowledged, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.GetPool().Exec(ctx, q, a.ID, a.MenuItemID, a.CurrentStock, a.Threshold, a.Acknowledged, a.CreatedAt)
	return err
}

func (r *ExtendedRepository) ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error) {
	q := `SELECT id, menu_item_id, current_stock, threshold, acknowledged, created_at FROM inventory_alerts WHERE menu_item_id=$1 ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, q, menuItemID)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*model.InventoryAlert
	for rows.Next() {
		var a model.InventoryAlert
		if err := rows.Scan(&a.ID, &a.MenuItemID, &a.CurrentStock, &a.Threshold, &a.Acknowledged, &a.CreatedAt); err != nil { return nil, err }
		out = append(out, &a)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) AcknowledgeInventoryAlert(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `UPDATE inventory_alerts SET acknowledged=true WHERE id=$1`, id)
	return err
}

func (r *ExtendedRepository) CreateTenant(ctx context.Context, t *model.Tenant) error {
	q := `INSERT INTO tenants (id, name, slug, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.GetPool().Exec(ctx, q, t.ID, t.Name, t.Slug, t.IsActive, t.CreatedAt, t.UpdatedAt)
	return err
}

func (r *ExtendedRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	q := `SELECT id, name, slug, is_active, created_at, updated_at FROM tenants WHERE id=$1`
	var t model.Tenant
	err := r.db.GetPool().QueryRow(ctx, q, id).Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ExtendedRepository) GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error) {
	q := `SELECT id, name, slug, is_active, created_at, updated_at FROM tenants WHERE slug=$1`
	var t model.Tenant
	err := r.db.GetPool().QueryRow(ctx, q, slug).Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ExtendedRepository) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	rows, err := r.db.GetPool().Query(ctx, `SELECT id, name, slug, is_active, created_at, updated_at FROM tenants ORDER BY created_at DESC`)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*model.Tenant
	for rows.Next() {
		var t model.Tenant
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil { return nil, err }
		out = append(out, &t)
	}
	return out, rows.Err()
}

func (r *ExtendedRepository) UpdateTenant(ctx context.Context, t *model.Tenant) error {
	_, err := r.db.GetPool().Exec(ctx, `UPDATE tenants SET name=$2, slug=$3, is_active=$4, updated_at=$5 WHERE id=$1`, t.ID, t.Name, t.Slug, t.IsActive, time.Now())
	return err
}

func (r *ExtendedRepository) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM tenants WHERE id=$1`, id)
	return err
}

func (r *ExtendedRepository) BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error {
	for _, it := range items {
		_, err := r.db.GetPool().Exec(ctx, `INSERT INTO menu_items (id, restaurant_id, name, price, is_available, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,NOW(),NOW()) ON CONFLICT (id) DO UPDATE SET name=$3, price=$4, is_available=$5`,
			uuid.New(), restaurantID, it.Name, it.Price, it.Available)
		if err != nil { return err }
	}
	return nil
}
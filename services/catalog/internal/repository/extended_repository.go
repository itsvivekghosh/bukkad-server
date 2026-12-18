package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/model"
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
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.DynamicPricingRule
	for rows.Next() {
		var p model.DynamicPricingRule
		if err := rows.Scan(&p.ID, &p.RestaurantID, &p.Name, &p.Multiplier, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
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
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.InventoryAlert
	for rows.Next() {
		var a model.InventoryAlert
		if err := rows.Scan(&a.ID, &a.MenuItemID, &a.CurrentStock, &a.Threshold, &a.Acknowledged, &a.CreatedAt); err != nil {
			return nil, err
		}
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
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Tenant
	for rows.Next() {
		var t model.Tenant
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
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
		if err != nil {
			return err
		}
	}
	return nil
}

// GetSettlementsByRestaurant returns settlements for a restaurant
func (r *ExtendedRepository) GetSettlementsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Settlement, error) {
	rows, err := r.db.GetPool().Query(ctx, `SELECT id, restaurant_id, amount, status, period_start, period_end, paid_at, created_at, updated_at FROM settlements WHERE restaurant_id=$1 ORDER BY created_at DESC`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Settlement
	for rows.Next() {
		var s model.Settlement
		if err := rows.Scan(&s.ID, &s.RestaurantID, &s.Amount, &s.Status, &s.PeriodStart, &s.PeriodEnd, &s.PaidAt, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

// GetOwnerAnalytics returns analytics for a restaurant owner
func (r *ExtendedRepository) GetOwnerAnalytics(ctx context.Context, restaurantID uuid.UUID) (*model.OwnerAnalytics, error) {
	// Get total orders
	var totalOrders int64
	err := r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(COUNT(*), 0) FROM orders WHERE restaurant_id=$1`, restaurantID).Scan(&totalOrders)
	if err != nil {
		totalOrders = 0
	}

	// Get total revenue
	var totalRevenue float64
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE restaurant_id=$1 AND status NOT IN ('cancelled', 'refunded')`, restaurantID).Scan(&totalRevenue)
	if err != nil {
		totalRevenue = 0
	}

	// Get average rating
	var avgRating float64
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE restaurant_id=$1 AND status='approved'`, restaurantID).Scan(&avgRating)
	if err != nil {
		avgRating = 0
	}

	// Get total reviews
	var totalReviews int64
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(COUNT(*), 0) FROM reviews WHERE restaurant_id=$1 AND status='approved'`, restaurantID).Scan(&totalReviews)
	if err != nil {
		totalReviews = 0
	}

	// Get popular items (top 5 by order count)
	popularItems := []*model.MenuItem{}
	rows, err := r.db.GetPool().Query(ctx, `
		SELECT mi.id, mi.restaurant_id, mi.category_id, mi.name, mi.description, mi.price, mi.is_available, mi.is_veg, mi.image_url, mi.created_at, mi.updated_at
		FROM menu_items mi
		JOIN order_items oi ON mi.id = oi.menu_item_id
		JOIN orders o ON oi.order_id = o.id
		WHERE mi.restaurant_id = $1 AND o.status NOT IN ('cancelled', 'refunded')
		GROUP BY mi.id, mi.restaurant_id, mi.category_id, mi.name, mi.description, mi.price, mi.is_available, mi.is_veg, mi.image_url, mi.created_at, mi.updated_at
		ORDER BY COUNT(oi.id) DESC
		LIMIT 5
	`, restaurantID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var mi model.MenuItem
			if err := rows.Scan(&mi.ID, &mi.RestaurantID, &mi.CategoryID, &mi.Name, &mi.Description, &mi.Price, &mi.IsAvailable, &mi.IsVeg, &mi.ImageURL, &mi.CreatedAt, &mi.UpdatedAt); err == nil {
				popularItems = append(popularItems, &mi)
			}
		}
	}

	// Get peak hours
	peakHours := []string{}
	rows, err = r.db.GetPool().Query(ctx, `
		SELECT EXTRACT(HOUR FROM created_at)::int as hour, COUNT(*) as cnt
		FROM orders
		WHERE restaurant_id=$1 AND status NOT IN ('cancelled', 'refunded')
		GROUP BY EXTRACT(HOUR FROM created_at)
		ORDER BY cnt DESC
		LIMIT 5
	`, restaurantID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var hour int
			var cnt int64
			if err := rows.Scan(&hour, &cnt); err == nil {
				peakHours = append(peakHours, formatHour(hour))
			}
		}
	}

	return &model.OwnerAnalytics{
		RestaurantID:  restaurantID,
		TotalOrders:   totalOrders,
		TotalRevenue:  totalRevenue,
		AverageRating: avgRating,
		TotalReviews:  totalReviews,
		PopularItems:  popularItems,
		PeakHours:     peakHours,
	}, nil
}

// GetOwnerDashboard returns dashboard data for a restaurant owner
func (r *ExtendedRepository) GetOwnerDashboard(ctx context.Context, restaurantID uuid.UUID) (*model.OwnerDashboard, error) {
	var dashboard model.OwnerDashboard
	dashboard.RestaurantID = restaurantID

	// Get today's orders
	err := r.db.GetPool().QueryRow(ctx, `
		SELECT COALESCE(COUNT(*), 0) FROM orders
		WHERE restaurant_id=$1 AND DATE(created_at) = CURRENT_DATE
	`, restaurantID).Scan(&dashboard.TodayOrders)
	if err != nil {
		dashboard.TodayOrders = 0
	}

	// Get today's revenue
	err = r.db.GetPool().QueryRow(ctx, `
		SELECT COALESCE(SUM(total_amount), 0) FROM orders
		WHERE restaurant_id=$1 AND DATE(created_at) = CURRENT_DATE AND status NOT IN ('cancelled', 'refunded')
	`, restaurantID).Scan(&dashboard.TodayRevenue)
	if err != nil {
		dashboard.TodayRevenue = 0
	}

	// Get pending orders
	err = r.db.GetPool().QueryRow(ctx, `
		SELECT COALESCE(COUNT(*), 0) FROM orders
		WHERE restaurant_id=$1 AND status IN ('pending', 'confirmed', 'preparing', 'ready')
	`, restaurantID).Scan(&dashboard.PendingOrders)
	if err != nil {
		dashboard.PendingOrders = 0
	}

	// Get average rating
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE restaurant_id=$1 AND status='approved'`, restaurantID).Scan(&dashboard.AverageRating)
	if err != nil {
		dashboard.AverageRating = 0
	}

	// Get active items count
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(COUNT(*), 0) FROM menu_items WHERE restaurant_id=$1 AND is_available=true`, restaurantID).Scan(&dashboard.ActiveItems)
	if err != nil {
		dashboard.ActiveItems = 0
	}

	// Get low stock items
	err = r.db.GetPool().QueryRow(ctx, `
		SELECT COALESCE(COUNT(*), 0) FROM inventory_alerts
		WHERE menu_item_id IN (SELECT id FROM menu_items WHERE restaurant_id=$1) AND acknowledged=false
	`, restaurantID).Scan(&dashboard.LowStockItems)
	if err != nil {
		dashboard.LowStockItems = 0
	}

	// Get total orders
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(COUNT(*), 0) FROM orders WHERE restaurant_id=$1`, restaurantID).Scan(&dashboard.TotalOrders)
	if err != nil {
		dashboard.TotalOrders = 0
	}

	// Get total revenue
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE restaurant_id=$1 AND status NOT IN ('cancelled', 'refunded')`, restaurantID).Scan(&dashboard.TotalRevenue)
	if err != nil {
		dashboard.TotalRevenue = 0
	}

	// Get average rating
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE restaurant_id=$1 AND status='approved'`, restaurantID).Scan(&dashboard.AverageRating)
	if err != nil {
		dashboard.AverageRating = 0
	}

	// Get total reviews
	err = r.db.GetPool().QueryRow(ctx, `SELECT COALESCE(COUNT(*), 0) FROM reviews WHERE restaurant_id=$1 AND status='approved'`, restaurantID).Scan(&dashboard.TotalReviews)
	if err != nil {
		dashboard.TotalReviews = 0
	}

	return &dashboard, nil
}

// formatHour formats hour as string (e.g., "12:00 PM")
func formatHour(hour int) string {
	if hour == 0 {
		return "12:00 AM"
	} else if hour < 12 {
		return fmt.Sprintf("%d:00 AM", hour)
	} else if hour == 12 {
		return "12:00 PM"
	} else {
		return fmt.Sprintf("%d:00 PM", hour-12)
	}
}

// GetCommissionTiers returns active commission tiers from the database.
func (r *ExtendedRepository) GetCommissionTiers(ctx context.Context) ([]model.CommissionTier, error) {
	rows, err := r.db.GetPool().Query(ctx, `SELECT id::text, min_order_count, max_order_count, commission_pct FROM commission_tiers WHERE active = true ORDER BY min_order_count`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.CommissionTier
	for rows.Next() {
		var t model.CommissionTier
		var pct float64
		if err := rows.Scan(&t.ID, &t.MinOrders, &t.MaxOrders, &pct); err != nil {
			return nil, err
		}
		// commission_pct is stored as a percentage (e.g. 15.00) in legacy
		// schema; normalize values ≤1 as fractions.
		if pct > 1 {
			t.Rate = pct / 100
		} else {
			t.Rate = pct
		}
		switch {
		case t.MinOrders >= 1000:
			t.Name = "Platinum"
		case t.MinOrders >= 500:
			t.Name = "Gold"
		case t.MinOrders >= 100:
			t.Name = "Silver"
		default:
			t.Name = "Standard"
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// GetRestaurantSettlementTotals returns (paidTotal, pendingTotal) for a restaurant.
func (r *ExtendedRepository) GetRestaurantSettlementTotals(ctx context.Context, restaurantID uuid.UUID) (float64, float64, error) {
	var paid, pending float64
	err := r.db.GetPool().QueryRow(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN status='PAID' THEN net_amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status='PENDING' THEN net_amount ELSE 0 END), 0)
		FROM restaurant_settlements WHERE restaurant_uuid = $1`, restaurantID).Scan(&paid, &pending)
	return paid, pending, err
}

// CreateSettlementRun records a new settlement run row for a restaurant.
// Amounts are zero until the commerce revenue feed populates them; the run
// row itself is the auditable trigger record (previously SettlePayouts was
// a no-op touch of restaurants.updated_at).
func (r *ExtendedRepository) CreateSettlementRun(ctx context.Context, restaurantID uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `
		INSERT INTO restaurant_settlements (settlement_run_id, restaurant_uuid, order_count, gross_amount, commission, net_amount, status, created_at)
		SELECT COALESCE(MAX(settlement_run_id), 0) + 1, $1, 0, 0, 0, 0, 'PENDING', NOW()
		FROM restaurant_settlements`, restaurantID)
	return err
}

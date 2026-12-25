package delivery

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/delivery"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *database.Pool) *Repository {
	return &Repository{db: db.GetPool()}
}

func (r *Repository) CreateAgent(ctx context.Context, a *delivery.DeliveryAgent) (*delivery.DeliveryAgent, error) {
	query := `INSERT INTO delivery_agents (name, phone, is_active, created_at, updated_at) VALUES ($1,$2,$3,NOW(),NOW()) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, a.Name, a.Phone, a.IsActive).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create agent: %w", err)
	}
	return a, nil
}

func (r *Repository) CreateAgentWithID(ctx context.Context, a *delivery.DeliveryAgent) (*delivery.DeliveryAgent, error) {
	query := `INSERT INTO delivery_agents (id, name, phone, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,NOW(),NOW()) OVERRIDING SYSTEM VALUE RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, a.ID, a.Name, a.Phone, a.IsActive).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create agent with id: %w", err)
	}
	return a, nil
}

func (r *Repository) GetAgent(ctx context.Context, id int64) (*delivery.DeliveryAgent, error) {
	query := `SELECT * FROM delivery_agents WHERE id = $1`
	var a delivery.DeliveryAgent
	err := r.db.QueryRow(ctx, query, id).Scan(&a.ID, &a.Name, &a.Phone, &a.IsActive, &a.CreatedAt, &a.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *Repository) ListAgents(ctx context.Context, activeOnly bool) ([]*delivery.DeliveryAgent, error) {
	query := `SELECT * FROM delivery_agents`
	if activeOnly {
		query += ` WHERE is_active = true`
	}
	query += ` ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []*delivery.DeliveryAgent
	for rows.Next() {
		var a delivery.DeliveryAgent
		if err := rows.Scan(&a.ID, &a.Name, &a.Phone, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		agents = append(agents, &a)
	}
	return agents, rows.Err()
}

func (r *Repository) UpdateAgent(ctx context.Context, a *delivery.DeliveryAgent) error {
	query := `UPDATE delivery_agents SET name = $2, phone = $3, is_active = $4, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, a.ID, a.Name, a.Phone, a.IsActive)
	return err
}

// GetAvailableRiders returns active agents within a radius (approximate).
// For now, returns all active agents - in production, use PostGIS for proper geo queries.
func (r *Repository) GetAvailableRiders(ctx context.Context, centerLat, centerLng, radiusKm float64) ([]*delivery.DeliveryAgent, error) {
	// In production, use PostGIS ST_DWithin for proper geospatial queries.
	// For now, return all active agents.
	query := `SELECT * FROM delivery_agents WHERE is_active = true ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []*delivery.DeliveryAgent
	for rows.Next() {
		var a delivery.DeliveryAgent
		if err := rows.Scan(&a.ID, &a.Name, &a.Phone, &a.IsActive, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		agents = append(agents, &a)
	}
	return agents, rows.Err()
}

func (r *Repository) CreateAssignment(ctx context.Context, asg *delivery.DeliveryAssignment) (*delivery.DeliveryAssignment, error) {
	query := `INSERT INTO delivery_assignments (order_id, agent_id, status, assigned_at, created_at) VALUES ($1,$2,$3,NOW(),NOW()) RETURNING id, assigned_at, created_at`
	err := r.db.QueryRow(ctx, query, asg.OrderID, asg.AgentID, asg.Status).Scan(&asg.ID, &asg.AssignedAt, &asg.CreatedAt)
	return asg, err
}

func (r *Repository) GetAssignment(ctx context.Context, id int64) (*delivery.DeliveryAssignment, error) {
	query := `SELECT * FROM delivery_assignments WHERE id = $1`
	var asg delivery.DeliveryAssignment
	err := r.db.QueryRow(ctx, query, id).Scan(&asg.ID, &asg.OrderID, &asg.AgentID, &asg.Status, &asg.AssignedAt, &asg.PickedUpAt, &asg.DeliveredAt, &asg.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &asg, err
}

// GetAssignmentByOrderID returns the assignment for a given order.
func (r *Repository) GetAssignmentByOrderID(ctx context.Context, orderID int64) (*delivery.DeliveryAssignment, error) {
	query := `SELECT * FROM delivery_assignments WHERE order_id = $1 ORDER BY assigned_at DESC LIMIT 1`
	var asg delivery.DeliveryAssignment
	err := r.db.QueryRow(ctx, query, orderID).Scan(&asg.ID, &asg.OrderID, &asg.AgentID, &asg.Status, &asg.AssignedAt, &asg.PickedUpAt, &asg.DeliveredAt, &asg.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &asg, err
}

func (r *Repository) GetAssignmentsByOrder(ctx context.Context, orderID int64) ([]*delivery.DeliveryAssignment, error) {
	query := `SELECT * FROM delivery_assignments WHERE order_id = $1 ORDER BY assigned_at DESC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assignments []*delivery.DeliveryAssignment
	for rows.Next() {
		var asg delivery.DeliveryAssignment
		if err := rows.Scan(&asg.ID, &asg.OrderID, &asg.AgentID, &asg.Status, &asg.AssignedAt, &asg.PickedUpAt, &asg.DeliveredAt, &asg.CreatedAt); err != nil {
			return nil, err
		}
		assignments = append(assignments, &asg)
	}
	return assignments, rows.Err()
}

func (r *Repository) UpdateAssignmentStatus(ctx context.Context, id int64, status delivery.AssignmentStatus) error {
	query := `UPDATE delivery_assignments SET status = $2, picked_up_at = CASE WHEN $2 = 'PICKED_UP' THEN NOW() ELSE picked_up_at END, delivered_at = CASE WHEN $2 = 'DELIVERED' THEN NOW() ELSE delivered_at END WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status)
	return err
}

func (r *Repository) CreateZone(ctx context.Context, z *delivery.DeliveryZone) (*delivery.DeliveryZone, error) {
	query := `INSERT INTO delivery_zones (name, center_lat, center_lng, radius_km, is_active, created_at) VALUES ($1,$2,$3,$4,$5,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, z.Name, z.CenterLat, z.CenterLng, z.RadiusKm, z.IsActive).Scan(&z.ID, &z.CreatedAt)
	return z, err
}

func (r *Repository) GetZone(ctx context.Context, id int64) (*delivery.DeliveryZone, error) {
	query := `SELECT id, name, center_lat, center_lng, radius_km, is_active, created_at FROM delivery_zones WHERE id = $1`
	var z delivery.DeliveryZone
	err := r.db.QueryRow(ctx, query, id).Scan(&z.ID, &z.Name, &z.CenterLat, &z.CenterLng, &z.RadiusKm, &z.IsActive, &z.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &z, err
}

func (r *Repository) ListZones(ctx context.Context, activeOnly bool) ([]*delivery.DeliveryZone, error) {
	query := `SELECT id, name, center_lat, center_lng, radius_km, is_active, created_at FROM delivery_zones`
	if activeOnly {
		query += ` WHERE is_active = true`
	}
	query += ` ORDER BY name`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zones []*delivery.DeliveryZone
	for rows.Next() {
		var z delivery.DeliveryZone
		if err := rows.Scan(&z.ID, &z.Name, &z.CenterLat, &z.CenterLng, &z.RadiusKm, &z.IsActive, &z.CreatedAt); err != nil {
			return nil, err
		}
		zones = append(zones, &z)
	}
	return zones, rows.Err()
}

func (r *Repository) CreateBatch(ctx context.Context, b *delivery.RiderDeliveryBatch) (*delivery.RiderDeliveryBatch, error) {
	query := `INSERT INTO rider_delivery_batches (agent_id, status, created_at) VALUES ($1,$2,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, b.AgentID, b.Status).Scan(&b.ID, &b.CreatedAt)
	return b, err
}

func (r *Repository) GetBatch(ctx context.Context, id int64) (*delivery.RiderDeliveryBatch, error) {
	query := `SELECT * FROM rider_delivery_batches WHERE id = $1`
	var b delivery.RiderDeliveryBatch
	err := r.db.QueryRow(ctx, query, id).Scan(&b.ID, &b.AgentID, &b.Status, &b.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &b, err
}

func (r *Repository) GetBatchesByAgent(ctx context.Context, agentID int64) ([]*delivery.RiderDeliveryBatch, error) {
	rows, err := r.db.Query(ctx, `SELECT * FROM rider_delivery_batches WHERE agent_id = $1 ORDER BY created_at DESC`, agentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var batches []*delivery.RiderDeliveryBatch
	for rows.Next() {
		var b delivery.RiderDeliveryBatch
		if err := rows.Scan(&b.ID, &b.AgentID, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		batches = append(batches, &b)
	}
	return batches, rows.Err()
}

func (r *Repository) AddOrderToBatch(ctx context.Context, batchID, orderID int64) error {
	query := `INSERT INTO rider_delivery_batch_orders (batch_id, order_id, created_at) VALUES ($1,$2,NOW()) ON CONFLICT (batch_id, order_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, batchID, orderID)
	return err
}

func (r *Repository) UpdateBatchStatus(ctx context.Context, id int64, status delivery.BatchStatus) error {
	query := `UPDATE rider_delivery_batches SET status = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status)
	return err
}

func (r *Repository) CreateLocationUpdate(ctx context.Context, loc *delivery.RiderLocationUpdate) error {
	query := `INSERT INTO rider_location_updates (agent_id, latitude, longitude, recorded_at, created_at) VALUES ($1,$2,$3,$4,NOW())`
	_, err := r.db.Exec(ctx, query, loc.AgentID, loc.Latitude, loc.Longitude, loc.RecordedAt)
	return err
}

func (r *Repository) GetAgentLocationHistory(ctx context.Context, agentID int64, limit int) ([]*delivery.RiderLocationUpdate, error) {
	query := `SELECT * FROM rider_location_updates WHERE agent_id = $1 ORDER BY recorded_at DESC LIMIT $2`
	rows, err := r.db.Query(ctx, query, agentID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var locations []*delivery.RiderLocationUpdate
	for rows.Next() {
		var loc delivery.RiderLocationUpdate
		if err := rows.Scan(&loc.ID, &loc.AgentID, &loc.Latitude, &loc.Longitude, &loc.RecordedAt, &loc.CreatedAt); err != nil {
			return nil, err
		}
		locations = append(locations, &loc)
	}
	return locations, rows.Err()
}

func (r *Repository) CreateEarnings(ctx context.Context, e *delivery.RiderEarnings) error {
	query := `INSERT INTO rider_earnings (agent_id, order_id, amount, status, paid_at, created_at, bonus_amount, bonus_reason) VALUES ($1,$2,$3,$4,$5,NOW(),$6,$7) RETURNING id, created_at`
	return r.db.QueryRow(ctx, query, e.AgentID, e.OrderID, e.Amount, e.Status, e.PaidAt, e.BonusAmount, e.BonusReason).Scan(&e.ID, &e.CreatedAt)
}

func (r *Repository) GetAgentEarnings(ctx context.Context, agentID int64, limit, offset int) ([]*delivery.RiderEarnings, error) {
	query := `SELECT * FROM rider_earnings WHERE agent_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, agentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var earnings []*delivery.RiderEarnings
	for rows.Next() {
		var e delivery.RiderEarnings
		if err := rows.Scan(&e.ID, &e.AgentID, &e.OrderID, &e.Amount, &e.Status, &e.PaidAt, &e.CreatedAt, &e.BonusAmount, &e.BonusReason); err != nil {
			return nil, err
		}
		earnings = append(earnings, &e)
	}
	return earnings, rows.Err()
}

func (r *Repository) GetAgentEarningsSummary(ctx context.Context, agentID int64) (*delivery.RiderEarningsSummary, error) {
	query := `
		SELECT 
			COALESCE(SUM(CASE WHEN status = 'PAID' THEN amount ELSE 0 END), 0) as total_earnings,
			COALESCE(SUM(CASE WHEN status = 'PENDING' THEN amount ELSE 0 END), 0) as pending_earnings,
			COUNT(CASE WHEN status = 'PAID' THEN 1 END) as completed_orders,
			COUNT(CASE WHEN status = 'CANCELLED' THEN 1 END) as cancelled_orders
		FROM rider_earnings WHERE agent_id = $1
	`
	var summary delivery.RiderEarningsSummary
	err := r.db.QueryRow(ctx, query, agentID).Scan(&summary.TotalEarnings, &summary.PendingEarnings, &summary.CompletedOrders, &summary.CancelledOrders)
	return &summary, err
}

func (r *Repository) CreateCODWallet(ctx context.Context, w *delivery.AgentCODWallet) error {
	query := `INSERT INTO agent_cod_wallets (agent_id, total_cash_collected, total_cash_deposited, created_at) VALUES ($1,$2,$3,NOW()) RETURNING id, created_at`
	return r.db.QueryRow(ctx, query, w.AgentID, w.TotalCashCollected, w.TotalCashDeposited).Scan(&w.ID, &w.CreatedAt)
}

func (r *Repository) GetCODWallet(ctx context.Context, agentID int64) (*delivery.AgentCODWallet, error) {
	query := `SELECT * FROM agent_cod_wallets WHERE agent_id = $1`
	var w delivery.AgentCODWallet
	err := r.db.QueryRow(ctx, query, agentID).Scan(&w.ID, &w.AgentID, &w.TotalCashCollected, &w.TotalCashDeposited, &w.LastReconciledAt, &w.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &w, err
}

func (r *Repository) UpdateCODWallet(ctx context.Context, w *delivery.AgentCODWallet) error {
	query := `UPDATE agent_cod_wallets SET total_cash_collected = $2, total_cash_deposited = $3, last_reconciled_at = $4 WHERE agent_id = $1`
	_, err := r.db.Exec(ctx, query, w.AgentID, w.TotalCashCollected, w.TotalCashDeposited, w.LastReconciledAt)
	return err
}

// ============================================================================
// Extended Delivery Repository Methods
// ============================================================================

func (r *Repository) CreateAgentShift(ctx context.Context, s *delivery.AgentShift) (*delivery.AgentShift, error) {
	query := `INSERT INTO agent_shifts (agent_id, start_time, end_time, status, created_at) VALUES ($1,$2,$3,$4,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, s.AgentID, s.StartTime, s.EndTime, s.Status).Scan(&s.ID, &s.CreatedAt)
	return s, err
}

func (r *Repository) GetAgentShift(ctx context.Context, id int64) (*delivery.AgentShift, error) {
	query := `SELECT * FROM agent_shifts WHERE id = $1`
	var s delivery.AgentShift
	err := r.db.QueryRow(ctx, query, id).Scan(&s.ID, &s.AgentID, &s.StartTime, &s.EndTime, &s.Status, &s.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

func (r *Repository) GetAgentActiveShift(ctx context.Context, agentID int64) (*delivery.AgentShift, error) {
	query := `SELECT * FROM agent_shifts WHERE agent_id = $1 AND status = 'ACTIVE' ORDER BY start_time DESC LIMIT 1`
	var s delivery.AgentShift
	err := r.db.QueryRow(ctx, query, agentID).Scan(&s.ID, &s.AgentID, &s.StartTime, &s.EndTime, &s.Status, &s.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

func (r *Repository) UpdateAgentShift(ctx context.Context, s *delivery.AgentShift) error {
	query := `UPDATE agent_shifts SET end_time = $2, status = $3 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, s.ID, s.EndTime, s.Status)
	return err
}

func (r *Repository) GetAgentShifts(ctx context.Context, agentID int64, limit, offset int) ([]*delivery.AgentShift, error) {
	query := `SELECT * FROM agent_shifts WHERE agent_id = $1 ORDER BY start_time DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, agentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []*delivery.AgentShift
	for rows.Next() {
		var s delivery.AgentShift
		if err := rows.Scan(&s.ID, &s.AgentID, &s.StartTime, &s.EndTime, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		shifts = append(shifts, &s)
	}
	return shifts, rows.Err()
}

func (r *Repository) CreateCityConfig(ctx context.Context, c *delivery.CityConfig) (*delivery.CityConfig, error) {
	query := `INSERT INTO city_configs (city_name, currency, timezone, created_at) VALUES ($1,$2,$3,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, c.CityName, c.Currency, c.Timezone).Scan(&c.ID, &c.CreatedAt)
	return c, err
}

func (r *Repository) GetCityConfig(ctx context.Context, id int64) (*delivery.CityConfig, error) {
	query := `SELECT * FROM city_configs WHERE id = $1`
	var c delivery.CityConfig
	err := r.db.QueryRow(ctx, query, id).Scan(&c.ID, &c.CityName, &c.Currency, &c.Timezone, &c.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &c, err
}

func (r *Repository) ListCityConfigs(ctx context.Context) ([]*delivery.CityConfig, error) {
	query := `SELECT id, city_name, currency, timezone, created_at FROM city_configs ORDER BY city_name`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []*delivery.CityConfig
	for rows.Next() {
		var c delivery.CityConfig
		if err := rows.Scan(&c.ID, &c.CityName, &c.Currency, &c.Timezone, &c.CreatedAt); err != nil {
			return nil, err
		}
		configs = append(configs, &c)
	}
	return configs, rows.Err()
}

func (r *Repository) CreateDeliveryProof(ctx context.Context, p *delivery.OrderDeliveryProof) (*delivery.OrderDeliveryProof, error) {
	query := `INSERT INTO order_delivery_proofs (order_id, agent_id, proof_type, status, otp_code_hash, otp_issued_at, otp_expires_at, otp_attempts, verified_at, photo_storage_key, photo_uploaded_at, recipient_name, capture_latitude, capture_longitude, notes, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,NOW(),NOW()) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, p.OrderID, p.AgentID, p.ProofType, p.Status, p.OTPCodeHash, p.OTPIssuedAt, p.OTPExpiresAt, p.OTPAttempts, p.VerifiedAt, p.PhotoStorageKey, p.PhotoUploadedAt, p.RecipientName, p.CaptureLatitude, p.CaptureLongitude, p.Notes).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	return p, err
}

func (r *Repository) GetDeliveryProof(ctx context.Context, orderID int64) (*delivery.OrderDeliveryProof, error) {
	query := `SELECT * FROM order_delivery_proofs WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var p delivery.OrderDeliveryProof
	err := r.db.QueryRow(ctx, query, orderID).Scan(&p.ID, &p.OrderID, &p.AgentID, &p.ProofType, &p.Status, &p.OTPCodeHash, &p.OTPIssuedAt, &p.OTPExpiresAt, &p.OTPAttempts, &p.VerifiedAt, &p.PhotoStorageKey, &p.PhotoUploadedAt, &p.RecipientName, &p.CaptureLatitude, &p.CaptureLongitude, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &p, err
}

func (r *Repository) UpdateDeliveryProof(ctx context.Context, p *delivery.OrderDeliveryProof) error {
	query := `UPDATE order_delivery_proofs SET status = $2, otp_code_hash = $3, otp_issued_at = $4, otp_expires_at = $5, otp_attempts = $6, verified_at = $7, photo_storage_key = $8, photo_uploaded_at = $9, recipient_name = $10, capture_latitude = $11, capture_longitude = $11, notes = $12, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, p.ID, p.Status, p.OTPCodeHash, p.OTPIssuedAt, p.OTPExpiresAt, p.OTPAttempts, p.VerifiedAt, p.PhotoStorageKey, p.PhotoUploadedAt, p.RecipientName, p.CaptureLatitude, p.CaptureLongitude, p.Notes)
	return err
}

func (r *Repository) CreateRiderDeliveryBatchOrder(ctx context.Context, b *delivery.RiderDeliveryBatchOrder) error {
	query := `INSERT INTO rider_delivery_batch_orders (batch_id, order_id, created_at) VALUES ($1,$2,NOW()) ON CONFLICT (batch_id, order_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, b.BatchID, b.OrderID)
	return err
}

func (r *Repository) GetBatchOrders(ctx context.Context, batchID int64) ([]*delivery.RiderDeliveryBatchOrder, error) {
	query := `SELECT * FROM rider_delivery_batch_orders WHERE batch_id = $1`
	rows, err := r.db.Query(ctx, query, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*delivery.RiderDeliveryBatchOrder
	for rows.Next() {
		var o delivery.RiderDeliveryBatchOrder
		if err := rows.Scan(&o.ID, &o.BatchID, &o.OrderID, &o.CreatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &o)
	}
	return orders, rows.Err()
}

func (r *Repository) CreateZoneSurgeRule(ctx context.Context, rule *delivery.ZoneSurgeRule) (*delivery.ZoneSurgeRule, error) {
	query := `INSERT INTO zone_surge_rules (zone_id, day_of_week, start_time, end_time, multiplier, active, created_at) VALUES ($1,$2,$3,$4,$5,$6,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, rule.ZoneID, rule.DayOfWeek, rule.StartTime, rule.EndTime, rule.Multiplier, rule.Active).Scan(&rule.ID, &rule.CreatedAt)
	return rule, err
}

// CreateRiderEarning inserts an earning record.
func (r *Repository) CreateRiderEarning(ctx context.Context, e *delivery.RiderEarning) (*delivery.RiderEarning, error) {
	err := r.db.QueryRow(ctx, `INSERT INTO rider_earnings (agent_id, order_id, amount, bonus_amount, bonus_reason, status) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at`,
		e.AgentID, e.OrderID, e.Amount, e.BonusAmount, e.BonusReason, e.Status).Scan(&e.ID, &e.CreatedAt)
	return e, err
}

// MarkEarningPaid marks an earning as PAID.
func (r *Repository) MarkEarningPaid(ctx context.Context, id int64) error {
	_, err := r.db.Exec(ctx, `UPDATE rider_earnings SET status = 'PAID', paid_at = NOW() WHERE id = $1`, id)
	return err
}

// ListRiderEarningsCursor returns rider earnings with id < cursorID
// (cursorID <= 0 starts from newest), newest first.
func (r *Repository) ListRiderEarningsCursor(ctx context.Context, agentID, cursorID int64, limit int) ([]*delivery.RiderEarning, error) {
	rows, err := r.db.Query(ctx, `SELECT id, agent_id, order_id, amount, bonus_amount, bonus_reason, status, paid_at, created_at FROM rider_earnings WHERE agent_id = $1 AND ($2 <= 0 OR id < $2) ORDER BY id DESC LIMIT $3`, agentID, cursorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*delivery.RiderEarning, 0, limit)
	for rows.Next() {
		var e delivery.RiderEarning
		if err := rows.Scan(&e.ID, &e.AgentID, &e.OrderID, &e.Amount, &e.BonusAmount, &e.BonusReason, &e.Status, &e.PaidAt, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

func (r *Repository) GetZoneSurgeRules(ctx context.Context, zoneID int64) ([]*delivery.ZoneSurgeRule, error) {
	query := `SELECT * FROM zone_surge_rules WHERE zone_id = $1 AND active = true ORDER BY day_of_week, start_time`
	rows, err := r.db.Query(ctx, query, zoneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []*delivery.ZoneSurgeRule
	for rows.Next() {
		var r delivery.ZoneSurgeRule
		if err := rows.Scan(&r.ID, &r.ZoneID, &r.DayOfWeek, &r.StartTime, &r.EndTime, &r.Multiplier, &r.Active, &r.CreatedAt); err != nil {
			return nil, err
		}
		rules = append(rules, &r)
	}
	return rules, rows.Err()
}

func (r *Repository) GetZoneSurgeRuleByID(ctx context.Context, id int64) (*delivery.ZoneSurgeRule, error) {
	var rule delivery.ZoneSurgeRule
	err := r.db.QueryRow(ctx, `SELECT * FROM zone_surge_rules WHERE id = $1`, id).Scan(&rule.ID, &rule.ZoneID, &rule.DayOfWeek, &rule.StartTime, &rule.EndTime, &rule.Multiplier, &rule.Active, &rule.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *Repository) UpdateZoneSurgeRule(ctx context.Context, rule *delivery.ZoneSurgeRule) error {
	query := `UPDATE zone_surge_rules SET day_of_week = $2, start_time = $3, end_time = $4, multiplier = $5, active = $6 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, rule.ID, rule.DayOfWeek, rule.StartTime, rule.EndTime, rule.Multiplier, rule.Active)
	return err
}

func (r *Repository) DeleteCityConfig(ctx context.Context, id int64) error {
	query := `DELETE FROM city_configs WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) DeleteZone(ctx context.Context, id int64) error {
	query := `DELETE FROM delivery_zones WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) GetAssignmentsByAgent(ctx context.Context, agentID int64, status string, limit, offset int) ([]*delivery.DeliveryAssignment, error) {
	query := `SELECT * FROM delivery_assignments WHERE agent_id = $1`
	args := []interface{}{agentID}
	if status != "" {
		query += ` AND status = $2`
		args = append(args, status)
	}
	query += ` ORDER BY assigned_at DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)
	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assignments []*delivery.DeliveryAssignment
	for rows.Next() {
		var asg delivery.DeliveryAssignment
		if err := rows.Scan(&asg.ID, &asg.OrderID, &asg.AgentID, &asg.Status, &asg.AssignedAt, &asg.PickedUpAt, &asg.DeliveredAt, &asg.CreatedAt); err != nil {
			return nil, err
		}
		assignments = append(assignments, &asg)
	}
	return assignments, rows.Err()
}

func (r *Repository) scanAssignments(ctx context.Context, query string, args ...interface{}) ([]*delivery.DeliveryAssignment, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	assignments := make([]*delivery.DeliveryAssignment, 0)
	for rows.Next() {
		var asg delivery.DeliveryAssignment
		if err := rows.Scan(&asg.ID, &asg.OrderID, &asg.AgentID, &asg.Status, &asg.AssignedAt, &asg.PickedUpAt, &asg.DeliveredAt, &asg.CreatedAt); err != nil {
			return nil, err
		}
		assignments = append(assignments, &asg)
	}
	return assignments, rows.Err()
}

// GetAvailableAssignments returns ASSIGNED (awaiting pickup) assignments
// not currently assigned to the given agent, oldest first.
func (r *Repository) GetAvailableAssignments(ctx context.Context, agentID int64, limit, offset int) ([]*delivery.DeliveryAssignment, error) {
	if limit <= 0 {
		limit = 20
	}
	return r.scanAssignments(ctx, `SELECT * FROM delivery_assignments WHERE status = 'ASSIGNED' AND agent_id <> $1 ORDER BY assigned_at ASC LIMIT $2 OFFSET $3`, agentID, limit, offset)
}

// GetActiveAssignmentsByAgent returns the agent's ASSIGNED/PICKED_UP assignments.
func (r *Repository) GetActiveAssignmentsByAgent(ctx context.Context, agentID int64) ([]*delivery.DeliveryAssignment, error) {
	return r.scanAssignments(ctx, `SELECT * FROM delivery_assignments WHERE agent_id = $1 AND status IN ('ASSIGNED','PICKED_UP') ORDER BY assigned_at ASC`, agentID)
}

// GetCompletedAssignmentsByAgent returns the agent's DELIVERED assignments.
func (r *Repository) GetCompletedAssignmentsByAgent(ctx context.Context, agentID int64, limit, offset int) ([]*delivery.DeliveryAssignment, error) {
	if limit <= 0 {
		limit = 20
	}
	return r.scanAssignments(ctx, `SELECT * FROM delivery_assignments WHERE agent_id = $1 AND status = 'DELIVERED' ORDER BY assigned_at DESC LIMIT $2 OFFSET $3`, agentID, limit, offset)
}

// AcceptAssignment reassigns an awaiting-pickup assignment to the given agent.
func (r *Repository) AcceptAssignment(ctx context.Context, orderID, agentID int64) (*delivery.DeliveryAssignment, error) {
	var asg delivery.DeliveryAssignment
	err := r.db.QueryRow(ctx, `
		UPDATE delivery_assignments SET agent_id = $2
		WHERE order_id = $1 AND status = 'ASSIGNED'
		RETURNING id, order_id, agent_id, status, assigned_at, picked_up_at, delivered_at, created_at`, orderID, agentID).
		Scan(&asg.ID, &asg.OrderID, &asg.AgentID, &asg.Status, &asg.AssignedAt, &asg.PickedUpAt, &asg.DeliveredAt, &asg.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &asg, nil
}

// UpdateZone updates a delivery zone.
func (r *Repository) UpdateZone(ctx context.Context, z *delivery.DeliveryZone) (*delivery.DeliveryZone, error) {
	err := r.db.QueryRow(ctx, `
		UPDATE delivery_zones SET name = $2, center_lat = $3, center_lng = $4, radius_km = $5, is_active = $6
		WHERE id = $1
		RETURNING id, name, center_lat, center_lng, radius_km, is_active, created_at`,
		z.ID, z.Name, z.CenterLat, z.CenterLng, z.RadiusKm, z.IsActive).
		Scan(&z.ID, &z.Name, &z.CenterLat, &z.CenterLng, &z.RadiusKm, &z.IsActive, &z.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return z, nil
}

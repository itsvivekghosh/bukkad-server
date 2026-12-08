package fulfillment

import (
	"context"
	"fmt"

	fulfillment_domain "github.com/bhukkad/commerce/internal/domain/fulfillment"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *database.Pool) *Repository {
	return &Repository{db: db.Pool}
}

func (r *Repository) CreateFulfillment(ctx context.Context, f *fulfillment_domain.Fulfillment) (*fulfillment_domain.Fulfillment, error) {
	query := `
		INSERT INTO fulfillments (order_id, customer_id, restaurant_id, status, type, agent_id, assigned_at, picked_up_at, delivered_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		f.OrderID, f.CustomerID, f.RestaurantID, f.Status, f.Type,
		f.AgentID, f.AssignedAt, f.PickedUpAt, f.DeliveredAt,
	).Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("create fulfillment: %w", err)
	}
	return f, nil
}

func (r *Repository) GetFulfillmentByID(ctx context.Context, id int64) (*fulfillment_domain.Fulfillment, error) {
	query := `SELECT * FROM fulfillments WHERE id = $1`
	var f fulfillment_domain.Fulfillment
	err := r.db.QueryRow(ctx, query, id).Scan(
		&f.ID, &f.OrderID, &f.CustomerID, &f.RestaurantID, &f.Status, &f.Type,
		&f.AgentID, &f.AssignedAt, &f.PickedUpAt, &f.DeliveredAt,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) GetFulfillmentByOrderID(ctx context.Context, orderID int64) (*fulfillment_domain.Fulfillment, error) {
	query := `SELECT * FROM fulfillments WHERE order_id = $1`
	var f fulfillment_domain.Fulfillment
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&f.ID, &f.OrderID, &f.CustomerID, &f.RestaurantID, &f.Status, &f.Type,
		&f.AgentID, &f.AssignedAt, &f.PickedUpAt, &f.DeliveredAt,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *Repository) UpdateFulfillment(ctx context.Context, f *fulfillment_domain.Fulfillment) error {
	query := `UPDATE fulfillments SET status = $2, agent_id = $3, assigned_at = $4, picked_up_at = $5, delivered_at = $6, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, f.ID, f.Status, f.AgentID, f.AssignedAt, f.PickedUpAt, f.DeliveredAt)
	return err
}

func (r *Repository) ListFulfillments(ctx context.Context, filter FulfillmentFilter) ([]*fulfillment_domain.Fulfillment, error) {
	query := `SELECT * FROM fulfillments WHERE 1=1`
	args := []interface{}{}
	argCount := 0

	if filter.CustomerID != nil {
		argCount++
		query += fmt.Sprintf(" AND customer_id = $%d", argCount)
		args = append(args, *filter.CustomerID)
	}

	if filter.RestaurantID != nil {
		argCount++
		query += fmt.Sprintf(" AND restaurant_id = $%d", argCount)
		args = append(args, *filter.RestaurantID)
	}

	if filter.AgentID != nil {
		argCount++
		query += fmt.Sprintf(" AND agent_id = $%d", argCount)
		args = append(args, *filter.AgentID)
	}

	if filter.Status != nil {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, *filter.Status)
	}

	if filter.Type != nil {
		argCount++
		query += fmt.Sprintf(" AND type = $%d", argCount)
		args = append(args, *filter.Type)
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Limit)
	}

	if filter.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list fulfillments: %w", err)
	}
	defer rows.Close()

	var fulfillments []*fulfillment_domain.Fulfillment
	for rows.Next() {
		var f fulfillment_domain.Fulfillment
		if err := rows.Scan(
			&f.ID, &f.OrderID, &f.CustomerID, &f.RestaurantID, &f.Status, &f.Type,
			&f.AgentID, &f.AssignedAt, &f.PickedUpAt, &f.DeliveredAt,
			&f.CreatedAt, &f.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan fulfillment: %w", err)
		}
		fulfillments = append(fulfillments, &f)
	}

	return fulfillments, rows.Err()
}

func (r *Repository) CreateDeliveryAddress(ctx context.Context, addr *fulfillment_domain.DeliveryAddress) (*fulfillment_domain.DeliveryAddress, error) {
	query := `
		INSERT INTO delivery_addresses (customer_id, label, address_line1, address_line2, city, state, postal_code, country, latitude, longitude, is_default)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		addr.CustomerID, addr.Label, addr.AddressLine1, addr.AddressLine2,
		addr.City, addr.State, addr.PostalCode, addr.Country,
		addr.Latitude, addr.Longitude, addr.IsDefault,
	).Scan(&addr.ID, &addr.CreatedAt, &addr.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("create delivery address: %w", err)
	}
	return addr, nil
}

func (r *Repository) GetDeliveryAddress(ctx context.Context, id int64) (*fulfillment_domain.DeliveryAddress, error) {
	query := `SELECT * FROM delivery_addresses WHERE id = $1`
	var addr fulfillment_domain.DeliveryAddress
	err := r.db.QueryRow(ctx, query, id).Scan(
		&addr.ID, &addr.CustomerID, &addr.Label, &addr.AddressLine1, &addr.AddressLine2,
		&addr.City, &addr.State, &addr.PostalCode, &addr.Country,
		&addr.Latitude, &addr.Longitude, &addr.IsDefault,
		&addr.CreatedAt, &addr.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &addr, nil
}

func (r *Repository) ListDeliveryAddresses(ctx context.Context, customerID int64) ([]*fulfillment_domain.DeliveryAddress, error) {
	query := `SELECT * FROM delivery_addresses WHERE customer_id = $1 ORDER BY is_default DESC, created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*fulfillment_domain.DeliveryAddress
	for rows.Next() {
		var addr fulfillment_domain.DeliveryAddress
		if err := rows.Scan(
			&addr.ID, &addr.CustomerID, &addr.Label, &addr.AddressLine1, &addr.AddressLine2,
			&addr.City, &addr.State, &addr.PostalCode, &addr.Country,
			&addr.Latitude, &addr.Longitude, &addr.IsDefault,
			&addr.CreatedAt, &addr.UpdatedAt,
		); err != nil {
			return nil, err
		}
		addresses = append(addresses, &addr)
	}
	return addresses, rows.Err()
}

func (r *Repository) CreateShipmentTracking(ctx context.Context, t *fulfillment_domain.ShipmentTracking) (*fulfillment_domain.ShipmentTracking, error) {
	query := `
		INSERT INTO shipment_tracking (fulfillment_id, tracking_number, carrier, status)
		VALUES ($1,$2,$3,$4) RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		t.FulfillmentID, t.TrackingNumber, t.Carrier, t.Status,
	).Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("create shipment tracking: %w", err)
	}
	return t, nil
}

func (r *Repository) GetShipmentTracking(ctx context.Context, id int64) (*fulfillment_domain.ShipmentTracking, error) {
	query := `SELECT * FROM shipment_tracking WHERE id = $1`
	var t fulfillment_domain.ShipmentTracking
	err := r.db.QueryRow(ctx, query, id).Scan(
		&t.ID, &t.FulfillmentID, &t.TrackingNumber, &t.Carrier, &t.Status,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	t.Events, _ = r.GetTrackingEvents(ctx, t.ID)
	return &t, nil
}

func (r *Repository) GetShipmentTrackingByFulfillmentID(ctx context.Context, fulfillmentID int64) (*fulfillment_domain.ShipmentTracking, error) {
	query := `SELECT * FROM shipment_tracking WHERE fulfillment_id = $1`
	var t fulfillment_domain.ShipmentTracking
	err := r.db.QueryRow(ctx, query, fulfillmentID).Scan(
		&t.ID, &t.FulfillmentID, &t.TrackingNumber, &t.Carrier, &t.Status,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	t.Events, _ = r.GetTrackingEvents(ctx, t.ID)
	return &t, nil
}

func (r *Repository) UpdateShipmentTracking(ctx context.Context, t *fulfillment_domain.ShipmentTracking) error {
	query := `UPDATE shipment_tracking SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, t.ID, t.Status)
	return err
}

func (r *Repository) CreateTrackingEvent(ctx context.Context, e *fulfillment_domain.TrackingEvent) (*fulfillment_domain.TrackingEvent, error) {
	query := `
		INSERT INTO tracking_events (tracking_id, status, location, description, timestamp)
		VALUES ($1,$2,$3,$4,$5) RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		e.TrackingID, e.Status, e.Location, e.Description, e.Timestamp,
	).Scan(&e.ID, &e.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("create tracking event: %w", err)
	}
	return e, nil
}

func (r *Repository) GetTrackingEvents(ctx context.Context, trackingID int64) ([]fulfillment_domain.TrackingEvent, error) {
	query := `SELECT * FROM tracking_events WHERE tracking_id = $1 ORDER BY timestamp ASC`
	rows, err := r.db.Query(ctx, query, trackingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []fulfillment_domain.TrackingEvent
	for rows.Next() {
		var e fulfillment_domain.TrackingEvent
		if err := rows.Scan(&e.ID, &e.TrackingID, &e.Status, &e.Location, &e.Description, &e.Timestamp, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *Repository) UpdateDefaultAddress(ctx context.Context, customerID int64, excludeID int64) error {
	query := `UPDATE delivery_addresses SET is_default = FALSE WHERE customer_id = $1 AND id != $2`
	_, err := r.db.Exec(ctx, query, customerID, excludeID)
	return err
}

type FulfillmentFilter struct {
	CustomerID  *int64
	RestaurantID *int64
	AgentID     *int64
	Status      *fulfillment_domain.FulfillmentStatus
	Type        *fulfillment_domain.FulfillmentType
	Limit       int
	Offset      int
}
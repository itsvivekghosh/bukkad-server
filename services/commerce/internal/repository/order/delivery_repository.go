package order

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/domain/order"
	"github.com/jackc/pgx/v5"
)

// DeliveryRepositoryInterface defines delivery repository operations.
type DeliveryRepositoryInterface interface {
	CreateOrderDeliveryProof(ctx context.Context, dp *order.OrderDeliveryProof) (*order.OrderDeliveryProof, error)
	GetOrderDeliveryProofs(ctx context.Context, orderID int64) ([]*order.OrderDeliveryProof, error)
	UpdateOrderDeliveryProof(ctx context.Context, proof *order.OrderDeliveryProof) error
	GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order.OrderDeliveryProof, error)
	GetOrderInvoice(ctx context.Context, orderID int64) (*order.OrderInvoice, error)
	CreateOrderInvoice(ctx context.Context, i *order.OrderInvoice) (*order.OrderInvoice, error)
	GetOrderETA(ctx context.Context, orderID int64) (*order.OrderETA, error)
	CreateOrderETA(ctx context.Context, e *order.OrderETA) (*order.OrderETA, error)
	CreateOrderETASnapshot(ctx context.Context, e *order.OrderETASnapshot) (*order.OrderETASnapshot, error)
	GetOrderETASnapshots(ctx context.Context, orderID int64) ([]*order.OrderETASnapshot, error)
	GetLatestRiderLocation(ctx context.Context, agentID int64) (map[string]interface{}, error)
	GetOrderAgentID(ctx context.Context, orderID int64) (*int64, error)
}

func (r *Repository) CreateOrderDeliveryProof(ctx context.Context, dp *order.OrderDeliveryProof) (*order.OrderDeliveryProof, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO order_delivery_proofs (
			order_id, agent_id, proof_type, status, otp_code_hash, otp_issued_at,
			otp_expires_at, otp_attempts, verified_at, photo_storage_key,
			photo_uploaded_at, recipient_name, capture_latitude, capture_longitude,
			notes, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		dp.OrderID, dp.AgentID, dp.ProofType, dp.Status, dp.OTPCodeHash, dp.OTPIssuedAt,
		dp.OTPExpiresAt, dp.OTPAttempts, dp.VerifiedAt, dp.PhotoStorageKey,
		dp.PhotoUploadedAt, dp.RecipientName, dp.CaptureLatitude, dp.CaptureLongitude,
		dp.Notes,
	).Scan(&dp.ID, &dp.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create order delivery proof: %w", err)
	}
	return dp, nil
}

func (r *Repository) GetOrderDeliveryProofs(ctx context.Context, orderID int64) ([]*order.OrderDeliveryProof, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, agent_id, proof_type, status, otp_code_hash, otp_issued_at, otp_expires_at, otp_attempts, verified_at, photo_storage_key, photo_uploaded_at, recipient_name, capture_latitude, capture_longitude, notes, created_at FROM order_delivery_proofs WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proofs []*order.OrderDeliveryProof
	for rows.Next() {
		var dp order.OrderDeliveryProof
		err := rows.Scan(
			&dp.ID, &dp.OrderID, &dp.AgentID, &dp.ProofType, &dp.Status,
			&dp.OTPCodeHash, &dp.OTPIssuedAt, &dp.OTPExpiresAt, &dp.OTPAttempts,
			&dp.VerifiedAt, &dp.PhotoStorageKey, &dp.PhotoUploadedAt, &dp.RecipientName,
			&dp.CaptureLatitude, &dp.CaptureLongitude, &dp.Notes, &dp.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		proofs = append(proofs, &dp)
	}
	return proofs, rows.Err()
}

func (r *Repository) UpdateOrderDeliveryProof(ctx context.Context, proof *order.OrderDeliveryProof) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE order_delivery_proofs SET
			agent_id = $2, proof_type = $3, status = $4, otp_code_hash = $5,
			otp_issued_at = $6, otp_expires_at = $7, otp_attempts = $8,
			verified_at = $9, photo_storage_key = $10, photo_uploaded_at = $11,
			recipient_name = $12, capture_latitude = $13, capture_longitude = $14,
			notes = $15, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		proof.ID, proof.AgentID, proof.ProofType, proof.Status, proof.OTPCodeHash,
		proof.OTPIssuedAt, proof.OTPExpiresAt, proof.OTPAttempts,
		proof.VerifiedAt, proof.PhotoStorageKey, proof.PhotoUploadedAt,
		proof.RecipientName, proof.CaptureLatitude, proof.CaptureLongitude,
		proof.Notes,
	)
	return err
}

func (r *Repository) GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order.OrderDeliveryProof, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, agent_id, proof_type, status, otp_code_hash, otp_issued_at, otp_expires_at, otp_attempts, verified_at, photo_storage_key, photo_uploaded_at, recipient_name, capture_latitude, capture_longitude, notes, created_at FROM order_delivery_proofs WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var dp order.OrderDeliveryProof
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&dp.ID, &dp.OrderID, &dp.AgentID, &dp.ProofType, &dp.Status,
		&dp.OTPCodeHash, &dp.OTPIssuedAt, &dp.OTPExpiresAt, &dp.OTPAttempts,
		&dp.VerifiedAt, &dp.PhotoStorageKey, &dp.PhotoUploadedAt, &dp.RecipientName,
		&dp.CaptureLatitude, &dp.CaptureLongitude, &dp.Notes, &dp.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &dp, nil
}

func (r *Repository) GetOrderInvoice(ctx context.Context, orderID int64) (*order.OrderInvoice, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, invoice_number, currency, customer_id, restaurant_id, gst_amount, total, subtotal, delivery_fee, tax_amount, cgst_amount, sgst_amount, discount_amount, total_amount, COALESCE(restaurant_gstin,''), issued_at, COALESCE(pdf_storage_key, ''), pdf_generated_at, emailed_at, COALESCE(email_recipient,''), email_attempts, created_at, updated_at FROM order_invoices WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var i order.OrderInvoice
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&i.ID, &i.OrderID, &i.InvoiceNumber, &i.Currency, &i.CustomerID, &i.RestaurantID,
		&i.GSTAmount, &i.Total, &i.Subtotal, &i.DeliveryFee, &i.TaxAmount, &i.CGSTAmount, &i.SGSTAmount,
		&i.DiscountAmount, &i.TotalAmount, &i.RestaurantGSTIN, &i.IssuedAt,
		&i.PDFStorageKey, &i.PDFGeneratedAt, &i.EmailedAt, &i.EmailRecipient,
		&i.EmailAttempts, &i.CreatedAt, &i.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *Repository) CreateOrderInvoice(ctx context.Context, i *order.OrderInvoice) (*order.OrderInvoice, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO order_invoices (
			order_id, order_number, currency, customer_id, restaurant_id, invoice_number,
			gst_amount, total, subtotal, delivery_fee, tax_amount, cgst_amount, sgst_amount,
			discount_amount, total_amount, restaurant_gstin, issued_at, pdf_storage_key,
			pdf_generated_at, emailed_at, email_recipient, email_attempts, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		i.OrderID, i.OrderNumber, i.Currency, i.CustomerID, i.RestaurantID, i.InvoiceNumber,
		i.GSTAmount, i.Total, i.Subtotal, i.DeliveryFee, i.TaxAmount, i.CGSTAmount, i.SGSTAmount,
		i.DiscountAmount, i.TotalAmount, i.RestaurantGSTIN, i.IssuedAt, i.PDFStorageKey,
		i.PDFGeneratedAt, i.EmailedAt, i.EmailRecipient, i.EmailAttempts,
	).Scan(&i.ID, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create order invoice: %w", err)
	}
	return i, nil
}

func (r *Repository) GetOrderETA(ctx context.Context, orderID int64) (*order.OrderETA, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, restaurant_id, eta_minutes, confidence_low, confidence_high, calculated_at, factors, created_at, updated_at FROM order_etas WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var e order.OrderETA
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&e.ID, &e.OrderID, &e.RestaurantID, &e.ETAMinutes, &e.ConfidenceLow, &e.ConfidenceHigh,
		&e.CalculatedAt, &e.Factors, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *Repository) CreateOrderETA(ctx context.Context, e *order.OrderETA) (*order.OrderETA, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO order_etas (id, order_id, eta_minutes, confidence_low, confidence_high, calculated_at, factors, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING id
	`
	err := r.db.QueryRow(ctx, query,
		e.ID, e.OrderID, e.ETAMinutes, e.ConfidenceLow, e.ConfidenceHigh,
		e.CalculatedAt, e.Factors,
	).Scan(&e.ID)
	if err != nil {
		return nil, fmt.Errorf("create order eta: %w", err)
	}
	return e, nil
}

func (r *Repository) CreateOrderETASnapshot(ctx context.Context, e *order.OrderETASnapshot) (*order.OrderETASnapshot, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO order_eta_snapshots (
			order_id, eta_minutes, actual_minutes, eta_at, confidence_low_minutes,
			confidence_high_minutes, traffic_factor, surge_multiplier, factors_summary, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		e.OrderID, e.ETAMinutes, e.ActualMinutes, e.ETAAt,
		e.ConfidenceLowMinutes, e.ConfidenceHighMinutes, e.TrafficFactor,
		e.SurgeMultiplier, e.FactorsSummary,
	).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create order eta snapshot: %w", err)
	}
	return e, nil
}

func (r *Repository) GetOrderETASnapshots(ctx context.Context, orderID int64) ([]*order.OrderETASnapshot, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, order_id, menu_item_uuid, eta_minutes, actual_minutes, created_at, eta_at, confidence_low_minutes, confidence_high_minutes, traffic_factor, surge_multiplier, factors_summary FROM order_eta_snapshots WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []*order.OrderETASnapshot
	for rows.Next() {
		var e order.OrderETASnapshot
		err := rows.Scan(
			&e.ID, &e.OrderID, &e.ETAMinutes, &e.ActualMinutes, &e.CreatedAt,
			&e.ETAAt, &e.ConfidenceLowMinutes, &e.ConfidenceHighMinutes,
			&e.TrafficFactor, &e.SurgeMultiplier, &e.FactorsSummary,
		)
		if err != nil {
			return nil, err
		}
		snapshots = append(snapshots, &e)
	}
	return snapshots, rows.Err()
}
func (r *Repository) GetLatestRiderLocation(ctx context.Context, agentID int64) (map[string]interface{}, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	var latitude, longitude float64
	var recordedAt time.Time
	err := r.db.QueryRow(ctx, `SELECT latitude, longitude, recorded_at FROM rider_location_updates WHERE agent_id = $1 ORDER BY recorded_at DESC LIMIT 1`, agentID).Scan(&latitude, &longitude, &recordedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"latitude": latitude, "longitude": longitude, "recorded_at": recordedAt}, nil
}

func (r *Repository) GetOrderAgentID(ctx context.Context, orderID int64) (*int64, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	var agentID int64
	err := r.db.QueryRow(ctx, `SELECT agent_id FROM delivery_assignments WHERE order_id = $1 ORDER BY assigned_at DESC LIMIT 1`, orderID).Scan(&agentID)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &agentID, nil
}

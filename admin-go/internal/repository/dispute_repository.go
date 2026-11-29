package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	defaultPageSize = 20
	maxPageSize     = 200
)

func normalizePagination(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize
}

// DisputeRepository provides persistence for disputes and their evidence.
type DisputeRepository struct {
	db *database.Pool
}

func NewDisputeRepository(db *database.Pool) *DisputeRepository {
	return &DisputeRepository{db: db}
}

const disputeColumns = `id, order_id, customer_id, type, status, customer_evidence, rider_evidence, restaurant_evidence, resolution_notes, resolution, refund_amount, resolved_by_id, resolved_at, created_at, updated_at`

func scanDispute(row pgx.Row) (*model.Dispute, error) {
	var d model.Dispute
	err := row.Scan(
		&d.ID, &d.OrderID, &d.CustomerID, &d.Type, &d.Status, &d.CustomerEvidence,
		&d.RiderEvidence, &d.RestaurantEvidence, &d.ResolutionNotes, &d.Resolution,
		&d.RefundAmount, &d.ResolvedByID, &d.ResolvedAt, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DisputeRepository) CreateDispute(ctx context.Context, d *model.Dispute) error {
	query := `INSERT INTO disputes (` + disputeColumns + `) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`
	_, err := r.db.Exec(ctx, query,
		d.ID, d.OrderID, d.CustomerID, d.Type, d.Status, d.CustomerEvidence,
		d.RiderEvidence, d.RestaurantEvidence, d.ResolutionNotes, d.Resolution,
		d.RefundAmount, d.ResolvedByID, d.ResolvedAt, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (r *DisputeRepository) GetDisputeByID(ctx context.Context, id uuid.UUID) (*model.Dispute, error) {
	query := `SELECT ` + disputeColumns + ` FROM disputes WHERE id = $1`
	d, err := scanDispute(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return d, err
}

func (r *DisputeRepository) GetDisputeByOrderID(ctx context.Context, orderID string) (*model.Dispute, error) {
	query := `SELECT ` + disputeColumns + ` FROM disputes WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	d, err := scanDispute(r.db.QueryRow(ctx, query, orderID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return d, err
}

func (r *DisputeRepository) ExistsDisputeByOrderID(ctx context.Context, orderID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM disputes WHERE order_id = $1)`, orderID).Scan(&exists)
	return exists, err
}

func (r *DisputeRepository) UpdateDispute(ctx context.Context, d *model.Dispute) error {
	query := `UPDATE disputes SET type = $2, status = $3, customer_evidence = $4, rider_evidence = $5, restaurant_evidence = $6, resolution_notes = $7, resolution = $8, refund_amount = $9, resolved_by_id = $10, resolved_at = $11, updated_at = $12 WHERE id = $1`
	_, err := r.db.Exec(ctx, query,
		d.ID, d.Type, d.Status, d.CustomerEvidence, d.RiderEvidence, d.RestaurantEvidence,
		d.ResolutionNotes, d.Resolution, d.RefundAmount, d.ResolvedByID, d.ResolvedAt, d.UpdatedAt,
	)
	return err
}

func (r *DisputeRepository) ListDisputesForAdmin(ctx context.Context, filter model.DisputeFilter) ([]*model.Dispute, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Status != nil && *filter.Status != "" {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}
	if filter.Type != nil && *filter.Type != "" {
		argCount++
		where = append(where, fmt.Sprintf("type = $%d", argCount))
		args = append(args, *filter.Type)
	}
	if filter.CustomerID != nil {
		argCount++
		where = append(where, fmt.Sprintf("customer_id = $%d", argCount))
		args = append(args, *filter.CustomerID)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM disputes WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM disputes WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		disputeColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var disputes []*model.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, 0, err
		}
		disputes = append(disputes, d)
	}
	return disputes, total, rows.Err()
}

func (r *DisputeRepository) ListDisputesForCustomer(ctx context.Context, customerID uuid.UUID) ([]*model.Dispute, error) {
	query := `SELECT ` + disputeColumns + ` FROM disputes WHERE customer_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var disputes []*model.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, err
		}
		disputes = append(disputes, d)
	}
	return disputes, rows.Err()
}

func (r *DisputeRepository) ListOpenDisputes(ctx context.Context) ([]*model.Dispute, error) {
	query := `SELECT ` + disputeColumns + ` FROM disputes WHERE status IN ($1, $2) ORDER BY created_at ASC`
	rows, err := r.db.Query(ctx, query, model.DisputeStatusOpen, model.DisputeStatusUnderReview)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var disputes []*model.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, err
		}
		disputes = append(disputes, d)
	}
	return disputes, rows.Err()
}

// CreateEvidence persists a dispute evidence record.
func (r *DisputeRepository) CreateEvidence(ctx context.Context, e *model.DisputeEvidence) error {
	query := `INSERT INTO dispute_evidence (id, dispute_id, submitted_by, party, content, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(ctx, query, e.ID, e.DisputeID, e.SubmittedBy, e.Party, e.Content, e.CreatedAt)
	return err
}

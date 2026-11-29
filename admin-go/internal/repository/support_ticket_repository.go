package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
)

// SupportTicketRepository provides persistence for support tickets.
type SupportTicketRepository struct {
	db *database.Pool
}

func NewSupportTicketRepository(db *database.Pool) *SupportTicketRepository {
	return &SupportTicketRepository{db: db}
}

const supportTicketColumns = `id, ticket_number, customer_id, order_id, category, subject, description, status, priority, resolution_notes, created_at, updated_at`

func scanSupportTicket(row interface{ Scan(...interface{}) error }) (*model.SupportTicket, error) {
	var t model.SupportTicket
	err := row.Scan(
		&t.ID, &t.TicketNumber, &t.CustomerID, &t.OrderID, &t.Category, &t.Subject,
		&t.Description, &t.Status, &t.Priority, &t.ResolutionNotes, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SupportTicketRepository) CreateSupportTicket(ctx context.Context, t *model.SupportTicket) error {
	query := `INSERT INTO support_tickets (` + supportTicketColumns + `) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	_, err := r.db.Exec(ctx, query,
		t.ID, t.TicketNumber, t.CustomerID, t.OrderID, t.Category, t.Subject,
		t.Description, t.Status, t.Priority, t.ResolutionNotes, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *SupportTicketRepository) GetSupportTicketByID(ctx context.Context, id uuid.UUID) (*model.SupportTicket, error) {
	query := `SELECT ` + supportTicketColumns + ` FROM support_tickets WHERE id = $1`
	return scanSupportTicket(r.db.QueryRow(ctx, query, id))
}

func (r *SupportTicketRepository) ListSupportTicketsByCustomer(ctx context.Context, customerID uuid.UUID) ([]*model.SupportTicket, error) {
	query := `SELECT ` + supportTicketColumns + ` FROM support_tickets WHERE customer_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tickets []*model.SupportTicket
	for rows.Next() {
		t, err := scanSupportTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}

func (r *SupportTicketRepository) ListSupportTickets(ctx context.Context, filter model.SupportTicketFilter) ([]*model.SupportTicket, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.Status != nil && *filter.Status != "" {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}
	if filter.Priority != nil && *filter.Priority != "" {
		argCount++
		where = append(where, fmt.Sprintf("priority = $%d", argCount))
		args = append(args, *filter.Priority)
	}
	if filter.CustomerID != nil {
		argCount++
		where = append(where, fmt.Sprintf("customer_id = $%d", argCount))
		args = append(args, *filter.CustomerID)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM support_tickets WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM support_tickets WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		supportTicketColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var tickets []*model.SupportTicket
	for rows.Next() {
		t, err := scanSupportTicket(rows)
		if err != nil {
			return nil, 0, err
		}
		tickets = append(tickets, t)
	}
	return tickets, total, rows.Err()
}

func (r *SupportTicketRepository) UpdateSupportTicketStatus(ctx context.Context, id uuid.UUID, status, resolutionNotes string) error {
	query := `UPDATE support_tickets SET status = $2, resolution_notes = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status, resolutionNotes)
	return err
}

package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SupportTicketRepository struct {
	db *pgxpool.Pool
}

func NewSupportTicketRepository(db *pgxpool.Pool) *SupportTicketRepository {
	return &SupportTicketRepository{db: db}
}

func (r *SupportTicketRepository) Create(ctx context.Context, t *SupportTicket) (int64, error) {
	var id int64
	err := r.db.QueryRow(ctx, `
		INSERT INTO support_tickets (user_id, subject, status, priority, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6) RETURNING id`,
		t.UserID, t.Subject, t.Status, t.Priority, t.CreatedAt, t.UpdatedAt).Scan(&id)
	return id, err
}

func (r *SupportTicketRepository) GetByID(ctx context.Context, id int64) (*SupportTicket, error) {
	var t SupportTicket
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, subject, status, priority, assigned_to, created_at, updated_at, closed_at
		FROM support_tickets WHERE id = $1`, id).Scan(
		&t.ID, &t.UserID, &t.Subject, &t.Status, &t.Priority, &t.AssignedTo, &t.CreatedAt, &t.UpdatedAt, &t.ClosedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *SupportTicketRepository) List(ctx context.Context, limit, offset int) ([]*SupportTicket, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, subject, status, priority, assigned_to, created_at, updated_at, closed_at
		FROM support_tickets ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tickets []*SupportTicket
	for rows.Next() {
		var t SupportTicket
		if err := rows.Scan(&t.ID, &t.UserID, &t.Subject, &t.Status, &t.Priority, &t.AssignedTo, &t.CreatedAt, &t.UpdatedAt, &t.ClosedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, &t)
	}
	return tickets, nil
}

func (r *SupportTicketRepository) ListByUser(ctx context.Context, userID int64, limit, offset int) ([]*SupportTicket, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, subject, status, priority, assigned_to, created_at, updated_at, closed_at
		FROM support_tickets WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tickets []*SupportTicket
	for rows.Next() {
		var t SupportTicket
		if err := rows.Scan(&t.ID, &t.UserID, &t.Subject, &t.Status, &t.Priority, &t.AssignedTo, &t.CreatedAt, &t.UpdatedAt, &t.ClosedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, &t)
	}
	return tickets, nil
}

func (r *SupportTicketRepository) UpdateStatus(ctx context.Context, id int64, status string, closedAt *time.Time) error {
	_, err := r.db.Exec(ctx, `
		UPDATE support_tickets SET status = $2, closed_at = $3, updated_at = NOW() WHERE id = $1`,
		id, status, closedAt)
	return err
}

func (r *SupportTicketRepository) Update(ctx context.Context, id int64, subject, priority, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE support_tickets SET
			subject = COALESCE(NULLIF($2,''), subject),
			priority = COALESCE(NULLIF($3,''), priority),
			status = COALESCE(NULLIF($4,''), status),
			closed_at = CASE WHEN $4 IN ('RESOLVED','CLOSED') THEN NOW() ELSE closed_at END,
			updated_at = NOW() WHERE id = $1`, id, subject, priority, status)
	return err
}

func (r *SupportTicketRepository) Assign(ctx context.Context, id int64, assignedTo string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE support_tickets SET assigned_to = $2, updated_at = NOW() WHERE id = $1`, id, assignedTo)
	return err
}
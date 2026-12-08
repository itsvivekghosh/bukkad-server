package ai

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SupportTicketTool struct {
	db *pgxpool.Pool
}

func NewSupportTicketTool(db *pgxpool.Pool) *SupportTicketTool {
	return &SupportTicketTool{db: db}
}

func (t *SupportTicketTool) Execute(ctx context.Context, input SupportTicketInput) (SupportTicketOutput, error) {
	var ticketID int64
	err := t.db.QueryRow(ctx, `
		INSERT INTO support_tickets (user_id, subject, status, priority, created_at, updated_at)
		VALUES ($1, $2, 'OPEN', 'NORMAL', NOW(), NOW()) RETURNING id`,
		input.UserID, input.Subject).Scan(&ticketID)
	
	return SupportTicketOutput{
		TicketID: ticketID,
		Status:   "OPEN",
	}, err
}

type DevSupportTicketTool struct {
	*SupportTicketTool
}

func NewDevSupportTicketTool(db *pgxpool.Pool) *DevSupportTicketTool {
	return &DevSupportTicketTool{SupportTicketTool: NewSupportTicketTool(db)}
}
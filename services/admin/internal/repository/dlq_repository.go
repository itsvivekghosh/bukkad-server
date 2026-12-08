package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
)

const dlqEntryColumns = `id, queue_name, payload, error_message, retry_count, max_retries, status, next_retry_at, created_at, updated_at`

type DLQRepository struct {
	db *database.Pool
}

func NewDLQRepository(db *database.Pool) *DLQRepository {
	return &DLQRepository{db: db}
}

func (r *DLQRepository) CreateDLQEntry(ctx context.Context, entry *model.DLQEntry) error {
	query := `
		INSERT INTO dlq_entries (id, queue_name, message_id, payload, headers, error_message, error_code, retry_count, max_retries, status, last_error, next_retry_at, original_queue, original_message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.Exec(ctx, query,
		entry.ID, entry.QueueName, entry.MessageID, entry.Payload, entry.Headers,
		entry.ErrorMessage, entry.ErrorCode, entry.RetryCount, entry.MaxRetries,
		entry.Status, entry.LastError, entry.NextRetryAt, entry.OriginalQueue,
		entry.OriginalMessage, entry.CreatedAt, entry.UpdatedAt,
	)
	return err
}

func (r *DLQRepository) GetDLQEntry(ctx context.Context, id uuid.UUID) (*model.DLQEntry, error) {
	query := `SELECT ` + dlqEntryColumns + ` FROM dlq_entries WHERE id = $1`
	var entry model.DLQEntry
	err := r.db.QueryRow(ctx, query, id).Scan(
		&entry.ID, &entry.QueueName, &entry.MessageID, &entry.Payload, &entry.Headers,
		&entry.ErrorMessage, &entry.ErrorCode, &entry.RetryCount, &entry.MaxRetries,
		&entry.Status, &entry.LastError, &entry.NextRetryAt, &entry.OriginalQueue,
		&entry.OriginalMessage, &entry.CreatedAt, &entry.UpdatedAt, &entry.ResolvedAt, &entry.ResolvedBy, &entry.ResolutionNotes,
	)
	if err != nil {
		return nil, err
	}
	return &entry, nil
}

func (r *DLQRepository) ListDLQEntries(ctx context.Context, filter model.DLQFilter) ([]*model.DLQEntry, int64, error) {
	page, pageSize := normalizePagination(filter.Page, filter.PageSize)

	where := []string{"1=1"}
	args := []interface{}{}
	argCount := 0

	if filter.QueueName != nil {
		argCount++
		where = append(where, fmt.Sprintf("queue_name = $%d", argCount))
		args = append(args, *filter.QueueName)
	}
	if filter.Status != nil {
		argCount++
		where = append(where, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM dlq_entries WHERE %s`, whereClause)
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(
		`SELECT %s FROM dlq_entries WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		dlqEntryColumns, whereClause, argCount+1, argCount+2,
	)
	args = append(args, pageSize, (page-1)*pageSize)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []*model.DLQEntry
	for rows.Next() {
		var entry model.DLQEntry
		err := rows.Scan(
			&entry.ID, &entry.QueueName, &entry.Payload, &entry.ErrorMessage, &entry.RetryCount,
			&entry.MaxRetries, &entry.Status, &entry.NextRetryAt, &entry.CreatedAt, &entry.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		entries = append(entries, &entry)
	}

	return entries, total, rows.Err()
}

func (r *DLQRepository) UpdateDLQEntry(ctx context.Context, entry *model.DLQEntry) error {
	query := `
		UPDATE dlq_entries SET
			retry_count = $2, max_retries = $3, status = $4, last_error = $5,
			next_retry_at = $6, updated_at = $7,
			resolved_at = $8, resolved_by = $9, resolution_notes = $10
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		entry.ID, entry.RetryCount, entry.MaxRetries, entry.Status,
		entry.LastError, entry.NextRetryAt,
		time.Now(), entry.ResolvedAt, entry.ResolvedBy, entry.ResolutionNotes,
	)
	return err
}

func (r *DLQRepository) IncrementRetryCount(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE dlq_entries SET retry_count = retry_count + 1, updated_at = $1 WHERE id = $2`
	_, err := r.db.Exec(ctx, query, time.Now(), id)
	return err
}

func (r *DLQRepository) SetNextRetryAt(ctx context.Context, id uuid.UUID, nextRetryAt time.Time) error {
	query := `UPDATE dlq_entries SET next_retry_at = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, nextRetryAt, time.Now(), id)
	return err
}

func (r *DLQRepository) GetOutboxDLQ(ctx context.Context, filter model.DLQFilter) ([]*model.DLQEntry, int64, error) {
	return r.ListDLQEntries(ctx, filter)
}

func (r *DLQRepository) GetPendingDLQCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM dlq_entries WHERE status = 'PENDING'`).Scan(&count)
	return count, err
}

func (r *DLQRepository) ReprocessDLQ(ctx context.Context, req *model.DLQReprocessRequest) error {
	now := time.Now()
	query := `UPDATE dlq_entries SET status = 'PENDING', retry_count = 0, next_retry_at = $1, updated_at = $2, last_error = '' WHERE id = $3`
	_, err := r.db.Exec(ctx, query, &now, &now, req.EntryID)
	return err
}

func (r *DLQRepository) BatchReprocessDLQ(ctx context.Context, req *model.DLQBatchReprocessRequest) error {
	now := time.Now()
	if len(req.EntryIDs) > 0 {
		for _, id := range req.EntryIDs {
			query := `UPDATE dlq_entries SET status = 'PENDING', retry_count = 0, next_retry_at = $1, updated_at = $2, last_error = '' WHERE id = $3`
			_, err := r.db.Exec(ctx, query, &now, &now, id)
			if err != nil {
				return err
			}
		}
	} else if req.QueueName != "" {
		query := `UPDATE dlq_entries SET status = 'PENDING', retry_count = 0, next_retry_at = $1, updated_at = $2, last_error = '' WHERE queue_name = $3`
		_, err := r.db.Exec(ctx, query, &now, &now, req.QueueName)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *DLQRepository) SkipDLQ(ctx context.Context, req *model.DLQSkipRequest) error {
	query := `UPDATE dlq_entries SET status = 'DISCARDED', updated_at = $1, resolution_notes = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, time.Now(), req.Reason, req.EntryID)
	return err
}

func (r *DLQRepository) GetDLQCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM dlq_entries`).Scan(&count)
	return count, err
}
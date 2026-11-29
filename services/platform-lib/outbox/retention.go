package outbox

import (
	"context"
	"database/sql"
	"time"
)

// RetentionService deletes processed outbox events older than the retention period.
type RetentionService struct {
	db              *sql.DB
	retentionPeriod time.Duration
}

// NewRetentionService creates a new retention service.
func NewRetentionService(db *sql.DB, retentionPeriod time.Duration) *RetentionService {
	if retentionPeriod <= 0 {
		retentionPeriod = 7 * 24 * time.Hour
	}
	return &RetentionService{db: db, retentionPeriod: retentionPeriod}
}

// Purge deletes processed events older than the retention period.
func (r *RetentionService) Purge(ctx context.Context) (int64, error) {
	cutoff := time.Now().Add(-r.retentionPeriod)
	res, err := r.db.ExecContext(ctx, `
		DELETE FROM outbox_events WHERE status = 'processed' AND created_at < $1
	`, cutoff)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Run periodically purges until ctx is cancelled.
func (r *RetentionService) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Hour
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if n, err := r.Purge(ctx); err == nil && n > 0 {
				// purged n events
			}
		}
	}
}
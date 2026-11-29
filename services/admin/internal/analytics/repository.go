package analytics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperror "com.bhukkad/platform-lib/error"
)

// Analytics represents an analytics metric.
type Analytics struct {
	ID        int64     `json:"id"`
	Metric    string    `json:"metric"`
	Value     float64   `json:"value"`
	Date      string    `json:"date"`
	CreatedAt time.Time `json:"created_at"`
}

// AnalyticsRepository is the interface for analytics data access.
type AnalyticsRepository interface {
	Create(ctx context.Context, a *Analytics) error
	GetByID(ctx context.Context, id int64) (*Analytics, error)
	ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*Analytics, error)
}

type analyticsRepository struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) Create(ctx context.Context, a *Analytics) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO analytics (metric, value, date, created_at)
		VALUES ($1, $2, $3, now())
		RETURNING id, created_at
	`, a.Metric, a.Value, a.Date).Scan(&a.ID, &a.CreatedAt)
	return err
}

func (r *analyticsRepository) GetByID(ctx context.Context, id int64) (*Analytics, error) {
	var a Analytics
	err := r.db.QueryRowContext(ctx, `
		SELECT id, metric, value, date, created_at
		FROM analytics
		WHERE id = $1
	`, id).Scan(&a.ID, &a.Metric, &a.Value, &a.Date, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("analytics")
		}
		return nil, err
	}
	return &a, nil
}

func (r *analyticsRepository) ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*Analytics, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, metric, value, date, created_at
		FROM analytics
		WHERE metric = $1
		ORDER BY date DESC
		LIMIT $2 OFFSET $3
	`, metric, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analytics []*Analytics
	for rows.Next() {
		var a Analytics
		if err := rows.Scan(&a.ID, &a.Metric, &a.Value, &a.Date, &a.CreatedAt); err != nil {
			return nil, err
		}
		analytics = append(analytics, &a)
	}
	return analytics, nil
}

var errAnalyticsNotFound = errors.New("analytics not found")

package repository

import (
	"context"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TemplateRepository struct {
	db *pgxpool.Pool
}

func NewTemplateRepository(db *pgxpool.Pool) *TemplateRepository {
	return &TemplateRepository{db: db}
}

func (r *TemplateRepository) Create(ctx context.Context, t *domain.Template) error {
	query := `
		INSERT INTO templates (id, name, subject, body, channel, version, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
	`
	_, err := r.db.Exec(ctx, query,
		t.ID, t.Name, t.Subject, t.Body, t.Channel, t.Version, t.CreatedAt,
	)
	return err
}

func (r *TemplateRepository) Get(ctx context.Context, name string) (*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, created_at, updated_at
		FROM templates WHERE name = $1 AND is_active = true
		ORDER BY version DESC LIMIT 1
	`
	var t domain.Template
	err := r.db.QueryRow(ctx, query, name).Scan(
		&t.ID, &t.Name, &t.Subject, &t.Body, &t.Channel, &t.Version,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TemplateRepository) Update(ctx context.Context, t *domain.Template) error {
	query := `
		UPDATE templates SET subject = $2, body = $3, channel = $4, version = $5, updated_at = $6
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		t.ID, t.Subject, t.Body, t.Channel, t.Version, t.UpdatedAt,
	)
	return err
}

func (r *TemplateRepository) List(ctx context.Context, channel string) ([]*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, created_at, updated_at
		FROM templates WHERE is_active = true
	`
	args := []interface{}{}
	if channel != "" {
		query += " AND channel = $1"
		args = append(args, channel)
	}
	query += " ORDER BY name, version DESC"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*domain.Template
	for rows.Next() {
		var t domain.Template
		err := rows.Scan(
			&t.ID, &t.Name, &t.Subject, &t.Body, &t.Channel, &t.Version,
			&t.CreatedAt, &t.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		templates = append(templates, &t)
	}
	return templates, nil
}

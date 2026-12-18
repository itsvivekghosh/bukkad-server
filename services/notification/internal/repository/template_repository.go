package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TemplateRepository struct {
	db *pgxpool.Pool
}

func NewTemplateRepository(db *pgxpool.Pool) *TemplateRepository {
	return &TemplateRepository{db: db}
}

func (r *TemplateRepository) Create(ctx context.Context, template *domain.Template) error {
	query := `
		INSERT INTO templates (id, name, subject, body, channel, version, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		template.ID,
		template.Name,
		template.Subject,
		template.Body,
		template.Channel,
		template.Version,
		template.IsActive,
		template.CreatedAt,
		template.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create template: %w", err)
	}
	return nil
}

func (r *TemplateRepository) GetByID(ctx context.Context, id string) (*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, is_active, created_at, updated_at
		FROM templates
		WHERE id = $1
	`
	row := r.db.QueryRow(ctx, query, id)
	return r.scanTemplate(row)
}

func (r *TemplateRepository) GetByNameAndChannel(ctx context.Context, name string, channel domain.ChannelType) (*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, is_active, created_at, updated_at
		FROM templates
		WHERE name = $1 AND channel = $2 AND is_active = true
		ORDER BY version DESC
		LIMIT 1
	`
	row := r.db.QueryRow(ctx, query, name, channel)
	return r.scanTemplate(row)
}

func (r *TemplateRepository) List(ctx context.Context, channel domain.ChannelType, limit, offset int) ([]*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, is_active, created_at, updated_at
		FROM templates
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if channel != "" {
		argCount++
		query += fmt.Sprintf(" AND channel = $%d", argCount)
		args = append(args, channel)
	}

	query += " ORDER BY created_at DESC"

	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}
	if offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	var templates []*domain.Template
	for rows.Next() {
		t, err := r.scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, t)
	}
	return templates, rows.Err()
}

func (r *TemplateRepository) Update(ctx context.Context, template *domain.Template) error {
	query := `
		UPDATE templates
		SET name = $1, subject = $2, body = $3, channel = $4, version = $5, is_active = $6, updated_at = NOW()
		WHERE id = $7
	`
	_, err := r.db.Exec(ctx, query,
		template.Name,
		template.Subject,
		template.Body,
		template.Channel,
		template.Version,
		template.IsActive,
		template.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}
	return nil
}

func (r *TemplateRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM templates WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}
	return nil
}

func (r *TemplateRepository) scanTemplate(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.Template, error) {
	var t domain.Template
	err := scanner.Scan(
		&t.ID,
		&t.Name,
		&t.Subject,
		&t.Body,
		&t.Channel,
		&t.Version,
		&t.IsActive,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}
package template

import (
	"bytes"
	"context"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mailgun/raymond/v2"
)

type TemplateEngine struct {
	db *pgxpool.Pool
}

type RenderedTemplate struct {
	Subject string
	Body    string
	HTML    string
	Text    string
}

func NewTemplateEngine(db *pgxpool.Pool) *TemplateEngine {
	return &TemplateEngine{db: db}
}

func (e *TemplateEngine) CreateTemplate(ctx context.Context, t *domain.Template) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	if t.Version == 0 {
		t.Version = 1
	}
	query := `
		INSERT INTO templates (id, name, subject, body, channel, version, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
	`
	_, err := e.db.Exec(ctx, query,
		t.ID, t.Name, t.Subject, t.Body, t.Channel, t.Version, t.IsActive, t.CreatedAt,
	)
	return err
}

func (e *TemplateEngine) GetTemplate(ctx context.Context, name string) (*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, is_active, created_at, updated_at
		FROM templates WHERE name = $1 AND is_active = true
	`
	var t domain.Template
	err := e.db.QueryRow(ctx, query, name).Scan(
		&t.ID, &t.Name, &t.Subject, &t.Body, &t.Channel, &t.Version, &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (e *TemplateEngine) ListTemplates(ctx context.Context, channel string) ([]*domain.Template, error) {
	query := `
		SELECT id, name, subject, body, channel, version, is_active, created_at, updated_at
		FROM templates WHERE is_active = true
	`
	args := []interface{}{}
	if channel != "" {
		query += " AND channel = $1"
		args = append(args, channel)
	}
	query += " ORDER BY name"

	rows, err := e.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var templates []*domain.Template
	for rows.Next() {
		var t domain.Template
		err := rows.Scan(&t.ID, &t.Name, &t.Subject, &t.Body, &t.Channel, &t.Version, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		templates = append(templates, &t)
	}
	return templates, nil
}

func (e *TemplateEngine) UpdateTemplate(ctx context.Context, t *domain.Template) error {
	t.Version++
	t.UpdatedAt = time.Now()
	query := `
		UPDATE templates
		SET subject = $1, body = $2, version = $3, is_active = $4, updated_at = $5
		WHERE id = $6
	`
	_, err := e.db.Exec(ctx, query, t.Subject, t.Body, t.Version, t.IsActive, t.UpdatedAt, t.ID)
	return err
}

func (e *TemplateEngine) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE templates SET is_active = false, updated_at = $1 WHERE id = $2`
	_, err := e.db.Exec(ctx, query, time.Now(), id)
	return err
}

func (e *TemplateEngine) Render(ctx context.Context, templateName string, data map[string]interface{}) (*RenderedTemplate, error) {
	t, err := e.GetTemplate(ctx, templateName)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Use Handlebars (raymond) for more powerful templating
	subject, err := raymond.Render(t.Subject, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render subject: %w", err)
	}

	body, err := raymond.Render(t.Body, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render body: %w", err)
	}

	// Also try Go template for compatibility
	_, _ = e.renderGoTemplate(t.Subject, data)
	goBody, _ := e.renderGoTemplate(t.Body, data)

	return &RenderedTemplate{
		Subject: subject,
		Body:    body,
		HTML:    goBody,
		Text:    stripHTML(goBody),
	}, nil
}

func (e *TemplateEngine) renderGoTemplate(tmpl string, data map[string]interface{}) (string, error) {
	t, err := template.New("notification").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func stripHTML(s string) string {
	// Simple HTML stripping - in production use a proper library
	return strings.ReplaceAll(strings.ReplaceAll(s, "<br>", "\n"), "<br/>", "\n")
}

// TemplateWithLayout applies a layout template
func (e *TemplateEngine) TemplateWithLayout(ctx context.Context, templateName, layoutName string, data map[string]interface{}) (*RenderedTemplate, error) {
	content, err := e.Render(ctx, templateName, data)
	if err != nil {
		return nil, err
	}

	layout, err := e.GetTemplate(ctx, layoutName)
	if err != nil {
		return nil, err
	}

	// Add rendered content to data for layout
	data["Content"] = template.HTML(content.Body)
	data["Subject"] = content.Subject

	rendered, err := raymond.Render(layout.Body, data)
	if err != nil {
		return nil, fmt.Errorf("failed to render layout: %w", err)
	}

	return &RenderedTemplate{
		Subject: content.Subject,
		Body:    rendered,
		HTML:    rendered,
		Text:    stripHTML(rendered),
	}, nil
}

// PreviewTemplate renders a template with sample data for preview
func (e *TemplateEngine) PreviewTemplate(ctx context.Context, templateName string, sampleData map[string]interface{}) (*RenderedTemplate, error) {
	return e.Render(ctx, templateName, sampleData)
}

// ValidateTemplate validates template syntax
func (e *TemplateEngine) ValidateTemplate(subject, body string) error {
	// Test Handlebars rendering
	testData := map[string]interface{}{
		"name":      "Test User",
		"email":     "test@example.com",
		"order_id":  "12345",
		"amount":    99.99,
		"timestamp": time.Now(),
	}

	if _, err := raymond.Render(subject, testData); err != nil {
		return fmt.Errorf("invalid subject template: %w", err)
	}
	if _, err := raymond.Render(body, testData); err != nil {
		return fmt.Errorf("invalid body template: %w", err)
	}

	// Test Go template
	if _, err := e.renderGoTemplate(subject, testData); err != nil {
		return fmt.Errorf("invalid Go subject template: %w", err)
	}
	if _, err := e.renderGoTemplate(body, testData); err != nil {
		return fmt.Errorf("invalid Go body template: %w", err)
	}

	return nil
}

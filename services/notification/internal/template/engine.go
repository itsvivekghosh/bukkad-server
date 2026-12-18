package template

import (
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/mailgun/raymond/v2"
)

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Render(tmpl *domain.Template, data map[string]interface{}) (string, string, error) {
	subject, err := e.renderString(tmpl.Subject, data)
	if err != nil {
		return "", "", fmt.Errorf("failed to render subject: %w", err)
	}

	body, err := e.renderString(tmpl.Body, data)
	if err != nil {
		return "", "", fmt.Errorf("failed to render body: %w", err)
	}

	return subject, body, nil
}

func (e *Engine) renderString(tmplStr string, data map[string]interface{}) (string, error) {
	if tmplStr == "" {
		return "", nil
	}

	result, err := raymond.Render(tmplStr, data)
	if err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return result, nil
}

func (e *Engine) RenderString(tmplStr string, data map[string]interface{}) (string, error) {
	return e.renderString(tmplStr, data)
}
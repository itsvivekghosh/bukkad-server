package template

import (
	"testing"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/google/uuid"
	"time"
)

func TestEngine_Render_SimpleTemplate(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "test",
		Subject:   "Hello {{name}}!",
		Body:      "Welcome {{name}}, your code is {{code}}",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data := map[string]interface{}{
		"name": "John",
		"code": "123456",
	}

	subject, body, err := engine.Render(tmpl, data)
	require.NoError(t, err)
	assert.Equal(t, "Hello John!", subject)
	assert.Equal(t, "Welcome John, your code is 123456", body)
}

func TestEngine_Render_EmptyTemplate(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "test",
		Subject:   "",
		Body:      "",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data := map[string]interface{}{"name": "John"}

	subject, body, err := engine.Render(tmpl, data)
	require.NoError(t, err)
	assert.Equal(t, "", subject)
	assert.Equal(t, "", body)
}

func TestEngine_Render_WithDefaultValue(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "test",
		Subject:   "Hello {{name}}!",
		Body:      "Welcome!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Test with missing key - Handlebars renders empty string for missing keys
	data := map[string]interface{}{}

	subject, body, err := engine.Render(tmpl, data)
	require.NoError(t, err)
	assert.Equal(t, "Hello !", subject)
	assert.Equal(t, "Welcome!", body)
}

func TestEngine_Render_WithProvidedValue(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "test",
		Subject:   "Hello {{name}}!",
		Body:      "Welcome!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data := map[string]interface{}{"name": "John"}

	subject, body, err := engine.Render(tmpl, data)
	require.NoError(t, err)
	assert.Equal(t, "Hello John!", subject)
	assert.Equal(t, "Welcome!", body)
}

func TestEngine_Render_ComplexTemplate(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "order-confirmation",
		Subject:   "Order #{{order_id}} Confirmed",
		Body:      `Hi {{customer_name}},

Your order #{{order_id}} has been confirmed.
Items: {{#each items}}
- {{name}} x {{quantity}} @ ${{price}}
{{/each}}
Total: ${{total}}
`,
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data := map[string]interface{}{
		"order_id":      "ORD-123",
		"customer_name": "John Doe",
		"items": []map[string]interface{}{
			{"name": "Widget A", "quantity": 2, "price": 10.00},
			{"name": "Widget B", "quantity": 1, "price": 25.00},
		},
		"total": 45.00,
	}

	subject, body, err := engine.Render(tmpl, data)
	require.NoError(t, err)
	assert.Equal(t, "Order #ORD-123 Confirmed", subject)
	assert.Contains(t, body, "Hi John Doe")
	assert.Contains(t, body, "order #ORD-123")
	assert.Contains(t, body, "Widget A")
	assert.Contains(t, body, "Widget B")
	assert.Contains(t, body, "$45")
}

func TestEngine_RenderString(t *testing.T) {
	engine := NewEngine()

	result, err := engine.RenderString("Hello {{name}}!", map[string]interface{}{"name": "World"})
	require.NoError(t, err)
	assert.Equal(t, "Hello World!", result)
}

func TestEngine_RenderString_Empty(t *testing.T) {
	engine := NewEngine()

	result, err := engine.RenderString("", map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, "", result)
}

func TestEngine_Render_WithNilData(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "test",
		Subject:   "Hello!",
		Body:      "Welcome!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	subject, body, err := engine.Render(tmpl, nil)
	require.NoError(t, err)
	assert.Equal(t, "Hello!", subject)
	assert.Equal(t, "Welcome!", body)
}

func TestEngine_Render_WithMissingKeys(t *testing.T) {
	engine := NewEngine()

	tmpl := &domain.Template{
		ID:        uuid.New(),
		Name:      "test",
		Subject:   "Hello {{name}}!",
		Body:      "Your code: {{code}}",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	data := map[string]interface{}{"name": "John"}

	subject, body, err := engine.Render(tmpl, data)
	require.NoError(t, err)
	assert.Equal(t, "Hello John!", subject)
	// Missing key renders as empty string in Handlebars
	assert.Equal(t, "Your code: ", body)
}
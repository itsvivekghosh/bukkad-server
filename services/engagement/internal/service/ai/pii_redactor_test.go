package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPIIRedactorTool_Name(t *testing.T) {
	tool := NewPIIRedactorTool()
	assert.Equal(t, "pii_redactor", tool.Name())
}

func TestPIIRedactorTool_Description(t *testing.T) {
	tool := NewPIIRedactorTool()
	desc := tool.Description()
	assert.NotEmpty(t, desc)
}

func TestPIIRedactorTool_Parameters(t *testing.T) {
	tool := NewPIIRedactorTool()
	params := tool.Parameters()
	assert.NotNil(t, params)
	assert.Contains(t, params, "properties")
}

func TestPIIRedactorTool_Execute(t *testing.T) {
	tool := NewPIIRedactorTool()
	ctx := context.Background()

	tests := []struct {
		name       string
		input      string
		shouldContain []string
		shouldNotContain []string
	}{
		{
			name:       "email redaction",
			input:      "Contact me at john.doe@example.com for more info",
			shouldContain: []string{"[EMAIL]"},
			shouldNotContain: []string{"john.doe@example.com"},
		},
		{
			name:       "phone redaction US format",
			input:      "Call me at 555-123-4567",
			shouldContain: []string{"[PHONE]"},
			shouldNotContain: []string{"555-123-4567"},
		},
		{
			name:       "phone redaction with dots",
			input:      "Call me at 555.123.4567",
			shouldContain: []string{"[PHONE]"},
			shouldNotContain: []string{"555.123.4567"},
		},
		{
			name:       "SSN redaction",
			input:      "My SSN is 123-45-6789",
			shouldContain: []string{"[SSN]"},
			shouldNotContain: []string{"123-45-6789"},
		},
		{
			name:       "credit card redaction",
			input:      "Card number: 1234 5678 9012 3456",
			shouldContain: []string{"[CARD]"},
			shouldNotContain: []string{"1234 5678 9012 3456"},
		},
		{
			name:       "credit card with dashes",
			input:      "Card: 1234-5678-9012-3456",
			shouldContain: []string{"[CARD]"},
			shouldNotContain: []string{"1234-5678-9012-3456"},
		},
		{
			name:       "multiple PII types",
			input:      "Email: test@example.com, Phone: 555-123-4567, SSN: 123-45-6789",
			shouldContain: []string{"[EMAIL]", "[PHONE]", "[SSN]"},
			shouldNotContain: []string{"test@example.com", "555-123-4567", "123-45-6789"},
		},
		{
			name:       "no PII",
			input:      "This is a normal message without PII",
			shouldContain: []string{"This is a normal message without PII"},
			shouldNotContain: []string{"[EMAIL]", "[PHONE]", "[SSN]", "[CARD]"},
		},
		{
			name:       "empty text",
			input:      "",
			shouldContain: []string{""},
			shouldNotContain: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tool.Execute(ctx, map[string]interface{}{"text": tc.input})
			assert.NoError(t, err)
			assert.NotNil(t, result)

			resultMap, ok := result.(map[string]interface{})
			assert.True(t, ok)
			redactedText, ok := resultMap["redacted_text"].(string)
			assert.True(t, ok)

			for _, contain := range tc.shouldContain {
				assert.Contains(t, redactedText, contain)
			}
			for _, notContain := range tc.shouldNotContain {
				assert.NotContains(t, redactedText, notContain)
			}
		})
	}
}

func TestPIIRedactorTool_Execute_MissingParam(t *testing.T) {
	tool := NewPIIRedactorTool()
	ctx := context.Background()

	_, err := tool.Execute(ctx, map[string]interface{}{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "text is required")
}

func TestPIIRedactorTool_Execute_InvalidParamType(t *testing.T) {
	tool := NewPIIRedactorTool()
	ctx := context.Background()

	_, err := tool.Execute(ctx, map[string]interface{}{"text": 123})
	assert.Error(t, err)
}
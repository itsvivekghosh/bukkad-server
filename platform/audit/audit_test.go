package audit

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAuditLogRedactsSecrets(t *testing.T) {
	var buf bytes.Buffer
	l := NewLoggerWithHandler(slog.NewJSONHandler(&buf, nil))
	l.Log(context.Background(), "user_login", "u-1", map[string]any{
		"email":         "a@b.co",
		"password":      "hunter2",
		"refresh_token": "abc",
		"ip":            "1.2.3.4",
	})
	out := buf.String()
	assert.Contains(t, out, "audit_event")
	assert.Contains(t, out, "user_login")
	assert.Contains(t, out, "a@b.co")
	assert.Contains(t, out, "[REDACTED]")
	assert.NotContains(t, out, "hunter2")
	assert.NotContains(t, out, "\"abc\"")
	assert.True(t, strings.Contains(out, "1.2.3.4"))
}

package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewLoggerWritesToConfiguredFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "audit.log")
	t.Setenv("AUDIT_LOG_PATH", path)

	logger := NewLogger()
	require.NotNil(t, logger)
	logger.Log(context.Background(), "login", "user-1", map[string]any{"ok": true})

	data, err := os.ReadFile(path)
	require.NoError(t, err)

	var event map[string]any
	require.NoError(t, json.Unmarshal(data, &event))
	assert.Equal(t, "login", event["action"])
	assert.Equal(t, "audit_event", event["msg"])
}

func TestNewLoggerFallsBackWhenPathCannotBeOpened(t *testing.T) {
	t.Setenv("AUDIT_LOG_PATH", filepath.Join(t.TempDir(), "missing-parent", "audit.log"))
	logger := NewLogger()
	require.NotNil(t, logger)
}

func TestLoggerLogRedactsSensitiveDetails(t *testing.T) {
	var output bytes.Buffer
	logger := NewLoggerWithHandler(slog.NewJSONHandler(&output, nil))

	logger.Log(context.Background(), "update", "user-2", map[string]any{
		"Password": "visible-must-not-leak",
		"access_token": "visible-must-not-leak",
		"clientSecret": "visible-must-not-leak",
		"safe": "kept",
	})

	var event map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &event))
	details := event["details"].(map[string]any)
	assert.Equal(t, "[REDACTED]", details["Password"])
	assert.Equal(t, "[REDACTED]", details["access_token"])
	assert.Equal(t, "[REDACTED]", details["clientSecret"])
	assert.Equal(t, "kept", details["safe"])
	assert.NotContains(t, output.String(), "visible-must-not-leak")
}

// Package audit provides structured audit logging for security-sensitive
// operations (login, registration, password changes, admin actions).
// It never logs secrets: password/token/secret keys are redacted.
package audit

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bhukkad/platform/logger"
)

// Logger writes audit events as structured JSON via slog.
type Logger struct {
	logger *slog.Logger
}

// NewLogger creates an audit logger. When AUDIT_LOG_PATH is set, events are
// appended to that file (dedicated audit stream for SIEM/retention);
// otherwise they go to stdout.
func NewLogger() *Logger {
	w := io.Writer(os.Stdout)
	if path := os.Getenv("AUDIT_LOG_PATH"); path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err == nil {
			if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o640); err == nil {
				w = f
			}
		}
	}
	return &Logger{
		logger: slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})),
	}
}

// NewLoggerWithHandler creates an audit logger over a custom handler (tests).
func NewLoggerWithHandler(h slog.Handler) *Logger {
	return &Logger{logger: slog.New(h)}
}

// Log records an audit event. details are sanitized: sensitive keys are
// redacted recursively (including nested maps/slices) and obvious secret
// patterns in string values are redacted.
func (a *Logger) Log(ctx context.Context, action, userID string, details map[string]any) {
	clean := redactAuditDetails(details)
	a.logger.Info("audit_event",
		slog.String("event_type", "audit"),
		slog.String("action", action),
		slog.String("user_id", userID),
		slog.String("timestamp", time.Now().UTC().Format(time.RFC3339)),
		slog.String("request_id", logger.GetCorrelationID(ctx)),
		slog.Any("details", clean),
	)
}

var auditSensitiveKeyParts = []string{
	"password", "passwd", "token", "secret", "authorization", "cookie",
	"api_key", "apikey", "private_key", "credit_card", "card_number",
	"cvv", "ssn", "account_number", "iban",
}

func isSensitiveAuditKey(key string) bool {
	lower := strings.ToLower(key)
	for _, part := range auditSensitiveKeyParts {
		if strings.Contains(lower, part) {
			return true
		}
	}
	return false
}

func redactAuditDetails(details map[string]any) map[string]any {
	clean := make(map[string]any, len(details)+4)
	for k, v := range details {
		clean[k] = redactAuditValue(k, v)
	}
	return clean
}

func redactAuditValue(key string, value any) any {
	if isSensitiveAuditKey(key) {
		return "[REDACTED]"
	}
	switch v := value.(type) {
	case map[string]any:
		return redactAuditDetails(v)
	case map[string]string:
		result := make(map[string]string, len(v))
		for k, val := range v {
			result[k] = redactAuditString(k, val)
		}
		return result
	case []any:
		result := make([]any, len(v))
		for i, item := range v {
			result[i] = redactAuditValue("", item)
		}
		return result
	case []string:
		result := make([]string, len(v))
		for i, val := range v {
			result[i] = redactAuditString("", val)
		}
		return result
	case string:
		return redactAuditString(key, v)
	default:
		return value
	}
}

func redactAuditString(key, value string) string {
	if isSensitiveAuditKey(key) {
		return "[REDACTED]"
	}
	lower := strings.ToLower(value)
	if strings.Contains(lower, "bearer ") ||
		strings.Contains(lower, "password=") ||
		strings.Contains(lower, "secret=") ||
		(len(strings.Split(value, ".")) == 3 && len(value) > 40) {
		return "[REDACTED]"
	}
	return value
}

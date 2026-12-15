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

// Log records an audit event. details are sanitized: keys containing
// password/token/secret are redacted before logging.
func (a *Logger) Log(ctx context.Context, action, userID string, details map[string]any) {
	clean := make(map[string]any, len(details)+4)
	for k, v := range details {
		lk := strings.ToLower(k)
		if strings.Contains(lk, "password") || strings.Contains(lk, "token") || strings.Contains(lk, "secret") {
			clean[k] = "[REDACTED]"
			continue
		}
		clean[k] = v
	}
	a.logger.Info("audit_event",
		slog.String("event_type", "audit"),
		slog.String("action", action),
		slog.String("user_id", userID),
		slog.String("timestamp", time.Now().UTC().Format(time.RFC3339)),
		slog.String("request_id", logger.GetCorrelationID(ctx)),
		slog.Any("details", clean),
	)
}

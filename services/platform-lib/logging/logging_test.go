package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestLogger_Info(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, DebugLevel)

	logger.Info("test message")
	output := buf.String()
	if !strings.Contains(output, "INFO") {
		t.Fatalf("expected INFO level, got %s", output)
	}
	if !strings.Contains(output, "test message") {
		t.Fatalf("expected test message, got %s", output)
	}
}

func TestLogger_Debug(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, DebugLevel)

	logger.Debug("debug message")
	output := buf.String()
	if !strings.Contains(output, "DEBUG") {
		t.Fatalf("expected DEBUG level, got %s", output)
	}
}

func TestLogger_Error(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, ErrorLevel)

	// INFO should not appear at ERROR level
	logger.Info("info message")
	output := buf.String()
	if strings.Contains(output, "info message") {
		t.Fatal("expected INFO to be filtered at ERROR level")
	}

	logger.Error("error message")
	output = buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Fatalf("expected ERROR level, got %s", output)
	}
}

func TestLogger_WithField(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, DebugLevel)
	logger = logger.WithField("user_id", "user-123")

	logger.Info("test message")
	output := buf.String()
	if !strings.Contains(output, "user_id=user-123") {
		t.Fatalf("expected user_id field, got %s", output)
	}
}

func TestLogger_Levels(t *testing.T) {
	tests := []struct {
		level Level
		msg   string
	}{
		{DebugLevel, "debug"},
		{InfoLevel, "info"},
		{WarnLevel, "warn"},
		{ErrorLevel, "error"},
		{FatalLevel, "fatal"},
	}

	for _, tt := range tests {
		var buf bytes.Buffer
		logger := NewLogger(&buf, tt.level)
		switch tt.level {
		case DebugLevel:
			logger.Debug("debug")
		case InfoLevel:
			logger.Info("info")
		case WarnLevel:
			logger.Warn("warn")
		case ErrorLevel:
			logger.Error("error")
		case FatalLevel:
			// Don't actually call Fatal as it exits
			_ = logger
		}
	}
}
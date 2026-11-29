package logging

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// Level represents a log level.
type Level int

const (
	DebugLevel Level = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

// String returns the string representation of the level.
func (l Level) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger is a structured logger.
type Logger struct {
	level  Level
	writer io.Writer
	mu     sync.Mutex
	fields map[string]interface{}
}

// NewLogger creates a new logger.
func NewLogger(w io.Writer, level Level) *Logger {
	return &Logger{
		level:  level,
		writer: w,
		fields: make(map[string]interface{}),
	}
}

// NewStdoutLogger creates a new logger writing to stdout.
func NewStdoutLogger(level Level) *Logger {
	return NewLogger(os.Stdout, level)
}

// WithField returns a new logger with an added field.
func (l *Logger) WithField(key string, value interface{}) *Logger {
	l.mu.Lock()
	fields := make(map[string]interface{})
	for k, v := range l.fields {
		fields[k] = v
	}
	fields[key] = value
	l.mu.Unlock()

	return &Logger{
		level:  l.level,
		writer: l.writer,
		fields: fields,
	}
}

// WithFields returns a new logger with multiple added fields.
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	l.mu.Lock()
	merged := make(map[string]interface{})
	for k, v := range l.fields {
		merged[k] = v
	}
	for k, v := range fields {
		merged[k] = v
	}
	l.mu.Unlock()

	return &Logger{
		level:  l.level,
		writer: l.writer,
		fields: merged,
	}
}

// Debug logs a debug message.
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.log(DebugLevel, msg, args...)
}

// Info logs an info message.
func (l *Logger) Info(msg string, args ...interface{}) {
	l.log(InfoLevel, msg, args...)
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.log(WarnLevel, msg, args...)
}

// Error logs an error message.
func (l *Logger) Error(msg string, args ...interface{}) {
	l.log(ErrorLevel, msg, args...)
}

// Fatal logs a fatal message and exits.
func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.log(FatalLevel, msg, args...)
}

// log logs a message at the given level.
func (l *Logger) log(level Level, msg string, args ...interface{}) {
	if level < l.level {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	levelStr := level.String()

	// Build message
	msgStr := msg
	if len(args) > 0 {
		msgStr = fmt.Sprintf(msg, args...)
	}

	// Format: LEVEL timestamp fields msg
	_, _ = l.writer.Write([]byte(levelStr))
	_, _ = l.writer.Write([]byte(" "))
	_, _ = l.writer.Write([]byte(now.Format("2006-01-02T15:04:05.000Z")))
	_, _ = l.writer.Write([]byte(" "))

	// Write fields
	for k, v := range l.fields {
		_, _ = l.writer.Write([]byte(k))
		_, _ = l.writer.Write([]byte("="))
		_, _ = l.writer.Write([]byte(fmt.Sprintf("%v", v)))
		_, _ = l.writer.Write([]byte(" "))
	}

	_, _ = l.writer.Write([]byte(msgStr))
	_, _ = l.writer.Write([]byte("\n"))

	if level == FatalLevel {
		os.Exit(1)
	}
}
package logging

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"gopkg.in/natefinch/lumberjack.v2"
)

var timeFormatOnce sync.Once
var globalLoggerOnce sync.Once

// Config holds logging configuration
type Config struct {
	Level      string // debug, info, warn, error, fatal, panic
	Format     string // json, console
	Output     string // stdout, stderr, file
	FilePath   string
	MaxSize    int // MB
	MaxBackups int
	MaxAge     int // days
	Compress   bool
	TimeFormat string
}

// DefaultConfig returns default logging configuration
func DefaultConfig() Config {
	return Config{
		Level:      "info",
		Format:     "json",
		Output:     "stdout",
		FilePath:   "./logs/app.log",
		MaxSize:    100,
		MaxBackups: 3,
		MaxAge:     28,
		Compress:   true,
		TimeFormat: time.RFC3339,
	}
}

// Logger wraps zerolog logger with additional functionality
type Logger struct {
	logger zerolog.Logger
	config Config
}

// New creates a new logger
func New(cfg Config) *Logger {
	// Set global time format (once, to avoid races when New is called concurrently).
	timeFormatOnce.Do(func() {
		zerolog.TimeFieldFormat = cfg.TimeFormat
	})

	// Parse level
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}

	// Configure output
	var writer io.Writer
	switch cfg.Output {
	case "stderr":
		writer = os.Stderr
	case "file":
		// Ensure log directory exists
		if err := os.MkdirAll(filepath.Dir(cfg.FilePath), 0755); err != nil {
			log.Fatal().Err(err).Msg("Failed to create log directory")
		}

		writer = &lumberjack.Logger{
			Filename:   cfg.FilePath,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
		}
	case "stdout":
		fallthrough
	default:
		writer = os.Stdout
	}

	// Configure format
	var logger zerolog.Logger
	if cfg.Format == "console" {
		logger = zerolog.New(zerolog.ConsoleWriter{
			Out:        writer,
			TimeFormat: time.RFC3339,
		}).Level(zerolog.GlobalLevel()).With().Timestamp().Caller().Logger()
	} else {
		logger = zerolog.New(writer).Level(level).With().Timestamp().Caller().Logger()
	}

	// Set global logger (once, to avoid races when New is called concurrently).
	globalLoggerOnce.Do(func() {
		log.Logger = logger
	})

	return &Logger{
		logger: logger,
		config: cfg,
	}
}

// Logger returns the underlying zerolog logger
func (l *Logger) Logger() *zerolog.Logger {
	return &l.logger
}

// SetLevel sets the log level
func (l *Logger) SetLevel(level string) error {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	l.logger = l.logger.Level(lvl)
	l.config.Level = level
	return nil
}

// GetLevel returns the current log level
func (l *Logger) GetLevel() string {
	return l.config.Level
}

// With creates a child logger with additional fields
func (l *Logger) With(fields map[string]interface{}) *Logger {
	ctx := l.logger.With()
	for k, v := range fields {
		ctx = ctx.Interface(k, v)
	}
	return &Logger{
		logger: ctx.Logger(),
		config: l.config,
	}
}

// WithFields creates a child logger with fields
func (l *Logger) WithFields(fields ...interface{}) *Logger {
	ctx := l.logger.With()
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			ctx = ctx.Interface(fields[i].(string), fields[i+1])
		}
	}
	return &Logger{
		logger: ctx.Logger(),
		config: l.config,
	}
}

// Debug logs a debug message
func (l *Logger) Debug(msg string, fields ...interface{}) {
	l.log(zerolog.DebugLevel, msg, fields...)
}

// Info logs an info message
func (l *Logger) Info(msg string, fields ...interface{}) {
	l.log(zerolog.InfoLevel, msg, fields...)
}

// Warn logs a warning message
func (l *Logger) Warn(msg string, fields ...interface{}) {
	l.log(zerolog.WarnLevel, msg, fields...)
}

// Error logs an error message
func (l *Logger) Error(msg string, fields ...interface{}) {
	l.log(zerolog.ErrorLevel, msg, fields...)
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(msg string, fields ...interface{}) {
	l.log(zerolog.FatalLevel, msg, fields...)
}

// Panic logs a panic message and panics
func (l *Logger) Panic(msg string, fields ...interface{}) {
	l.log(zerolog.PanicLevel, msg, fields...)
}

// log logs a message with the given level
func (l *Logger) log(level zerolog.Level, msg string, fields ...interface{}) {
	event := l.logger.WithLevel(level)
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			event = event.Interface(fields[i].(string), fields[i+1])
		}
	}
	event.Msg(msg)
}

// WithError creates a logger with an error field
func (l *Logger) WithError(err error) *Logger {
	return &Logger{
		logger: l.logger.With().Err(err).Logger(),
		config: l.config,
	}
}

// WithComponent creates a logger with a component field
func (l *Logger) WithComponent(component string) *Logger {
	return &Logger{
		logger: l.logger.With().Str("component", component).Logger(),
		config: l.config,
	}
}

// WithRequestID creates a logger with a request ID
func (l *Logger) WithRequestID(requestID string) *Logger {
	return &Logger{
		logger: l.logger.With().Str("request_id", requestID).Logger(),
		config: l.config,
	}
}

// WithUserID creates a logger with a user ID
func (l *Logger) WithUserID(userID string) *Logger {
	return &Logger{
		logger: l.logger.With().Str("user_id", userID).Logger(),
		config: l.config,
	}
}

// WithTraceID creates a logger with a trace ID
func (l *Logger) WithTraceID(traceID string) *Logger {
	return &Logger{
		logger: l.logger.With().Str("trace_id", traceID).Logger(),
		config: l.config,
	}
}

// ============================================================================
// Structured Logging Helpers
// ============================================================================

// LogError logs an error with structured fields
func LogError(logger *Logger, err error, msg string, fields ...interface{}) {
	event := logger.logger.Error().Err(err)
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			event = event.Interface(fields[i].(string), fields[i+1])
		}
	}
	event.Msg(msg)
}

// LogInfo logs an info message with structured fields
func LogInfo(logger *Logger, msg string, fields ...interface{}) {
	event := logger.logger.Info()
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			event = event.Interface(fields[i].(string), fields[i+1])
		}
	}
	event.Msg(msg)
}

// LogWarn logs a warning with structured fields
func LogWarn(logger *Logger, msg string, fields ...interface{}) {
	event := logger.logger.Warn()
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			event = event.Interface(fields[i].(string), fields[i+1])
		}
	}
	event.Msg(msg)
}

// LogDebug logs a debug message with structured fields
func LogDebug(logger *Logger, msg string, fields ...interface{}) {
	event := logger.logger.Debug()
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			event = event.Interface(fields[i].(string), fields[i+1])
		}
	}
	event.Msg(msg)
}

// ============================================================================
// Business Event Logging
// ============================================================================

// EventType represents a business event type
type EventType string

const (
	EventUserRegistered    EventType = "user_registered"
	EventUserLoggedIn      EventType = "user_logged_in"
	EventUserLoggedOut     EventType = "user_logged_out"
	EventOrderCreated      EventType = "order_created"
	EventOrderCompleted    EventType = "order_completed"
	EventOrderCancelled    EventType = "order_cancelled"
	EventPaymentInitiated  EventType = "payment_initiated"
	EventPaymentCompleted  EventType = "payment_completed"
	EventPaymentFailed     EventType = "payment_failed"
	EventDeliveryAssigned  EventType = "delivery_assigned"
	EventDeliveryCompleted EventType = "delivery_completed"
	EventError             EventType = "error"
)

// BusinessEvent represents a business event
type BusinessEvent struct {
	EventType  EventType              `json:"event_type"`
	Timestamp  time.Time              `json:"timestamp"`
	UserID     string                 `json:"user_id,omitempty"`
	EntityID   string                 `json:"entity_id,omitempty"`
	EntityType string                 `json:"entity_type,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// LogBusinessEvent logs a business event
func (l *Logger) LogBusinessEvent(event BusinessEvent) {
	event.Timestamp = time.Now()
	l.logger.Info().
		Str("event_type", string(event.EventType)).
		Str("user_id", event.UserID).
		Str("entity_id", event.EntityID).
		Str("entity_type", event.EntityType).
		Interface("metadata", event.Metadata).
		Time("timestamp", event.Timestamp).
		Msg("Business event")
}

// LogAuditEvent logs an audit event
func (l *Logger) LogAuditEvent(action, entityType, entityID, userID string, metadata map[string]interface{}) {
	l.logger.Info().
		Str("action", action).
		Str("entity_type", entityType).
		Str("entity_id", entityID).
		Str("user_id", userID).
		Interface("metadata", metadata).
		Time("timestamp", time.Now()).
		Msg("Audit event")
}

// LogSecurityEvent logs a security event
func (l *Logger) LogSecurityEvent(eventType, userID, ip, userAgent string, metadata map[string]interface{}) {
	l.logger.Warn().
		Str("event_type", eventType).
		Str("user_id", userID).
		Str("ip", ip).
		Str("user_agent", userAgent).
		Interface("metadata", metadata).
		Time("timestamp", time.Now()).
		Msg("Security event")
}

// LogPerformanceEvent logs a performance event
func (l *Logger) LogPerformanceEvent(operation string, duration time.Duration, metadata map[string]interface{}) {
	l.logger.Info().
		Str("operation", operation).
		Dur("duration", duration).
		Interface("metadata", metadata).
		Time("timestamp", time.Now()).
		Msg("Performance event")
}

// ============================================================================
// HTTP Request Logging
// ============================================================================

// LogHTTPRequest logs an HTTP request
func (l *Logger) LogHTTPRequest(method, path, clientIP, userAgent string, statusCode int, duration time.Duration, requestSize, responseSize int64) {
	level := l.logger.Info()
	if statusCode >= 400 {
		level = l.logger.Warn()
	}
	if statusCode >= 500 {
		level = l.logger.Error()
	}

	level.
		Str("method", method).
		Str("path", path).
		Str("client_ip", clientIP).
		Str("user_agent", userAgent).
		Int("status_code", statusCode).
		Dur("duration", duration).
		Int64("request_size", requestSize).
		Int64("response_size", responseSize).
		Time("timestamp", time.Now()).
		Msg("HTTP request")
}

// ============================================================================
// Database Query Logging
// ============================================================================

// LogDBQuery logs a database query
func (l *Logger) LogDBQuery(query string, duration time.Duration, rowsAffected int64, err error) {
	level := l.logger.Debug()
	if err != nil {
		level = l.logger.Error().Err(err)
	}

	level.
		Str("query", query).
		Dur("duration", duration).
		Int64("rows_affected", rowsAffected).
		Time("timestamp", time.Now()).
		Msg("Database query")
}

// ============================================================================
// Cache Logging
// ============================================================================

// LogCacheHit logs a cache hit
func (l *Logger) LogCacheHit(key, cacheType string) {
	l.logger.Debug().
		Str("key", key).
		Str("cache_type", cacheType).
		Time("timestamp", time.Now()).
		Msg("Cache hit")
}

// LogCacheMiss logs a cache miss
func (l *Logger) LogCacheMiss(key, cacheType string) {
	l.logger.Debug().
		Str("key", key).
		Str("cache_type", cacheType).
		Time("timestamp", time.Now()).
		Msg("Cache miss")
}

// LogCacheError logs a cache error
func (l *Logger) LogCacheError(key, cacheType string, err error) {
	l.logger.Error().Err(err).
		Str("key", key).
		Str("cache_type", cacheType).
		Time("timestamp", time.Now()).
		Msg("Cache error")
}

// ============================================================================
// Kafka Logging
// ============================================================================

// LogKafkaProduce logs a Kafka produce event
func (l *Logger) LogKafkaProduce(topic, key string, size int, duration time.Duration, err error) {
	level := l.logger.Debug()
	if err != nil {
		level = l.logger.Error().Err(err)
	}

	level.
		Str("topic", topic).
		Str("key", key).
		Int("size", size).
		Dur("duration", duration).
		Time("timestamp", time.Now()).
		Msg("Kafka produce")
}

// LogKafkaConsume logs a Kafka consume event
func (l *Logger) LogKafkaConsume(topic, groupID, key string, size int, duration time.Duration, err error) {
	level := l.logger.Debug()
	if err != nil {
		level = l.logger.Error().Err(err)
	}

	level.
		Str("topic", topic).
		Str("group_id", groupID).
		Str("key", key).
		Int("size", size).
		Dur("duration", duration).
		Time("timestamp", time.Now()).
		Msg("Kafka consume")
}

// ============================================================================
// Global Logger Functions
// ============================================================================

// SetGlobalLogger sets the global logger
func SetGlobalLogger(logger *Logger) {
	log.Logger = logger.logger
}

// GetGlobalLogger returns the global logger
func GetGlobalLogger() *Logger {
	return &Logger{logger: log.Logger}
}

// InitGlobal initializes the global logger with config
func InitGlobal(cfg Config) *Logger {
	logger := New(cfg)
	SetGlobalLogger(logger)
	return logger
}
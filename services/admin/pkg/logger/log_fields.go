package logger

import "log/slog"

type LogField struct { Key string; Value any }
func String(key, value string) LogField { return LogField{Key: key, Value: value} }
func Int(key string, value int) LogField { return LogField{Key: key, Value: value} }
func Int64(key string, value int64) LogField { return LogField{Key: key, Value: value} }
func Bool(key string, value bool) LogField { return LogField{Key: key, Value: value} }
func Float64(key string, value float64) LogField { return LogField{Key: key, Value: value} }
func Any(key string, value any) LogField { return LogField{Key: key, Value: value} }
func Err(err error) LogField { return LogField{Key: "error", Value: err} }

func ToSlogArgs(fields ...LogField) []any {
	args := make([]any, 0, len(fields)*2)
	for _, f := range fields { args = append(args, f.Key, f.Value) }
	return args
}
func ToSlogAttrs(fields ...LogField) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(fields))
	for _, f := range fields { attrs = append(attrs, slog.Any(f.Key, f.Value)) }
	return attrs
}

const (
	FieldTraceID = "trace_id"; FieldRequestID = "request_id"; FieldCorrelationID = "correlation_id"
	FieldService = "service"; FieldOperation = "operation"; FieldDurationMs = "duration_ms"
	FieldStatusCode = "status_code"; FieldRowsAffected = "rows_affected"; FieldRowsReturned = "rows_returned"
	FieldQueryName = "query_name"; FieldMethod = "method"; FieldPath = "path"
	FieldRoute = "route"; FieldUserID = "user_id"; FieldEntityID = "entity_id"
	FieldStatus = "status"; FieldEvent = "event"; FieldTimestamp = "timestamp"
)

var SensitiveKeys = map[string]bool{"password": true, "password_hash": true, "token": true, "token_hash": true, "access_token": true, "refresh_token": true, "authorization": true, "cookie": true, "session": true, "credit_card": true, "ssn": true, "secret": true, "api_key": true, "private_key": true}

func RedactValue(key string, value any) any { if SensitiveKey(key) { return "[REDACTED]" }; return value }
func SensitiveKey(s string) bool { return SensitiveKeys[stringsLower(s)] }
func stringsLower(s string) string { b := make([]byte, len(s)); for i := 0; i < len(s); i++ { c := s[i]; if c >= 'A' && c <= 'Z' { c += 32 }; b[i] = c }; return string(b) }

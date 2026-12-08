package logger

import "context"

// EnrichContext adds trace/request IDs to context.
func EnrichContext(ctx context.Context, traceID, requestID, correlationID, userID string) context.Context {
	if traceID != "" {
		ctx = context.WithValue(ctx, "trace_id", traceID)
	}
	if requestID != "" {
		ctx = context.WithValue(ctx, "request_id", requestID)
	}
	if correlationID != "" {
		ctx = context.WithValue(ctx, "correlation_id", correlationID)
	}
	if userID != "" {
		ctx = context.WithValue(ctx, "user_id", userID)
	}
	return ctx
}

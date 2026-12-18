package interceptor

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"github.com/bhukkad/platform/logger"
)

func LoggingInterceptor(log *logger.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		// Extract context info
		tc, _ := GetTenantContext(ctx)

		// Build enriched context
		ctx = logger.SetOperation(ctx, info.FullMethod)
		if tc != nil {
			ctx = logger.SetTenantID(ctx, tc.TenantID.String())
			if tc.UserID != uuid.Nil {
				ctx = logger.SetUserID(ctx, tc.UserID.String())
			}
		}

		// Log request
		reqLog := logger.FromContext(ctx, log)
		reqLog.DebugContext(ctx, "gRPC request started",
			"method", info.FullMethod,
		)

		// Execute handler
		resp, err := handler(ctx, req)

		// Log response
		duration := time.Since(start)
		st := status.Convert(err)

		logFields := []any{
			"method", info.FullMethod,
			"duration", duration.String(),
			"duration_ms", duration.Milliseconds(),
			"status_code", st.Code().String(),
		}

		if tc != nil {
			logFields = append(logFields, "tenant_id", tc.TenantID.String())
			if tc.UserID != uuid.Nil {
				logFields = append(logFields, "user_id", tc.UserID.String())
			}
		}

		if err != nil {
			logFields = append(logFields, "error", err.Error())
			reqLog.ErrorContext(ctx, "gRPC request failed", logFields...)
		} else {
			reqLog.DebugContext(ctx, "gRPC request completed", logFields...)
		}

		return resp, err
	}
}

func LoggingStreamInterceptor(log *logger.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		ctx := ss.Context()
		tc, _ := GetTenantContext(ctx)

		// Build enriched context
		ctx = logger.SetOperation(ctx, info.FullMethod)
		if tc != nil {
			ctx = logger.SetTenantID(ctx, tc.TenantID.String())
			if tc.UserID != uuid.Nil {
				ctx = logger.SetUserID(ctx, tc.UserID.String())
			}
		}

		// Wrap stream with enriched context
		wrapped := &wrappedStream{ServerStream: ss, ctx: ctx}

		// Log stream start
		reqLog := logger.FromContext(ctx, log)
		reqLog.DebugContext(ctx, "gRPC stream started",
			"method", info.FullMethod,
			"is_client_stream", info.IsClientStream,
			"is_server_stream", info.IsServerStream,
		)

		err := handler(srv, wrapped)

		duration := time.Since(start)
		logFields := []any{
			"method", info.FullMethod,
			"duration", duration.String(),
			"duration_ms", duration.Milliseconds(),
			"is_client_stream", info.IsClientStream,
			"is_server_stream", info.IsServerStream,
		}

		if tc != nil {
			logFields = append(logFields, "tenant_id", tc.TenantID.String())
		}

		if err != nil {
			st := status.Convert(err)
			logFields = append(logFields,
				"status_code", st.Code().String(),
				"error", err.Error(),
			)
			reqLog.ErrorContext(ctx, "gRPC stream failed", logFields...)
		} else {
			reqLog.DebugContext(ctx, "gRPC stream completed", logFields...)
		}

		return err
	}
}

// Client-side logging interceptor
func ClientLoggingInterceptor(log *logger.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		// Extract trace context from context
		traceID := logger.GetTraceID(ctx)
		requestID := logger.GetRequestID(ctx)

		// Build enriched context
		ctx = logger.SetOperation(ctx, method)
		if traceID != "" {
			ctx = logger.SetTraceID(ctx, traceID)
		}
		if requestID != "" {
			ctx = logger.SetRequestID(ctx, requestID)
		}

		err := invoker(ctx, method, req, reply, cc, opts...)
		duration := time.Since(start)

		logFields := []any{
			"method", method,
			"duration", duration.String(),
			"duration_ms", duration.Milliseconds(),
		}

		if traceID != "" {
			logFields = append(logFields, "trace_id", traceID)
		}
		if requestID != "" {
			logFields = append(logFields, "request_id", requestID)
		}

		reqLog := logger.FromContext(ctx, log)
		if err != nil {
			st := status.Convert(err)
			logFields = append(logFields,
				"status_code", st.Code().String(),
				"error", err.Error(),
			)
			reqLog.ErrorContext(ctx, "gRPC client call failed", logFields...)
		} else {
			reqLog.DebugContext(ctx, "gRPC client call completed", logFields...)
		}

		return err
	}
}
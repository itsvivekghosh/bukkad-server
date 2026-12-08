package interceptor

import (
	"context"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"

	"go.uber.org/zap"
	"github.com/bhukkad/platform/observability/logging"
)

func LoggingInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		// Extract context info
		tc, _ := GetTenantContext(ctx)
		fields := []zap.Field{
			zap.String("method", info.FullMethod),
		}

		if tc != nil {
			fields = append(fields, zap.String("tenant_id", tc.TenantID.String()))
			if tc.UserID != uuid.Nil {
				fields = append(fields, zap.String("user_id", tc.UserID.String()))
			}
		}

		if traceID := logging.GetTraceID(ctx); traceID != "" {
			fields = append(fields, zap.String("trace_id", traceID))
		}

		// Log request
		logger.Debug("gRPC request started", fields...)

		// Execute handler
		resp, err := handler(ctx, req)

		// Log response
		duration := time.Since(start)
		st := status.Convert(err)

		fields = append(fields,
			zap.Duration("duration", duration),
			zap.String("status_code", st.Code().String()),
		)

		if err != nil {
			fields = append(fields, zap.Error(err))
			logger.Error("gRPC request failed", fields...)
		} else {
			logger.Debug("gRPC request completed", fields...)
		}

		return resp, err
	}
}

func LoggingStreamInterceptor(logger *zap.Logger) grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		start := time.Now()

		ctx := ss.Context()
		tc, _ := GetTenantContext(ctx)
		fields := []zap.Field{
			zap.String("method", info.FullMethod),
			zap.Bool("is_client_stream", info.IsClientStream),
			zap.Bool("is_server_stream", info.IsServerStream),
		}

		if tc != nil {
			fields = append(fields, zap.String("tenant_id", tc.TenantID.String()))
		}

		logger.Debug("gRPC stream started", fields...)

		err := handler(srv, ss)

		duration := time.Since(start)
		fields = append(fields,
			zap.Duration("duration", duration),
		)

		if err != nil {
			st := status.Convert(err)
			fields = append(fields,
				zap.String("status_code", st.Code().String()),
				zap.Error(err),
			)
			logger.Error("gRPC stream failed", fields...)
		} else {
			logger.Debug("gRPC stream completed", fields...)
		}

		return err
	}
}

// Client-side logging interceptor
func ClientLoggingInterceptor(logger *zap.Logger) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		duration := time.Since(start)

		fields := []zap.Field{
			zap.String("method", method),
			zap.Duration("duration", duration),
		}

		if err != nil {
			st := status.Convert(err)
			fields = append(fields,
				zap.String("status_code", st.Code().String()),
				zap.Error(err),
			)
			logger.Error("gRPC client call failed", fields...)
		} else {
			logger.Debug("gRPC client call completed", fields...)
		}

		return err
	}
}
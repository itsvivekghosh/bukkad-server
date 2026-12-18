package interceptor

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/bhukkad/platform/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestLogger() *logger.Logger {
	return logger.New(logger.Config{
		Level:       logger.LevelDebug,
		Format:      "json",
		Output:      "stdout",
		ServiceName: "test-service",
	})
}

func TestLoggingInterceptor(t *testing.T) {
	log := newTestLogger()

	interceptor := LoggingInterceptor(log)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return "response", nil
	}

	resp, err := interceptor(context.Background(), "request", &grpc.UnaryServerInfo{FullMethod: "/test.Method"}, handler)

	require.NoError(t, err)
	assert.Equal(t, "response", resp)
}

func TestLoggingInterceptor_Error(t *testing.T) {
	log := newTestLogger()

	interceptor := LoggingInterceptor(log)

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, status.Error(codes.Internal, "internal error")
	}

	resp, err := interceptor(context.Background(), "request", &grpc.UnaryServerInfo{FullMethod: "/test.Method"}, handler)

	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestClientLoggingInterceptor(t *testing.T) {
	log := newTestLogger()

	interceptor := ClientLoggingInterceptor(log)

	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		return nil
	})

	require.NoError(t, err)
}

func TestClientLoggingInterceptor_Error(t *testing.T) {
	log := newTestLogger()

	interceptor := ClientLoggingInterceptor(log)

	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		return status.Error(codes.Internal, "internal error")
	})

	require.Error(t, err)
	assert.Equal(t, codes.Internal, status.Code(err))
}
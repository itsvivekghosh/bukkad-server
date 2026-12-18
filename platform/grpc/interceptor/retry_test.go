package interceptor

import (
	"context"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryInterceptor_Success(t *testing.T) {
	callCount := 0
	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		if callCount < 3 {
			return status.Error(codes.Unavailable, "temporary error")
		}
		return nil
	}

	interceptor := RetryInterceptor(3, 10*time.Millisecond)
	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, invoker)

	require.NoError(t, err)
	assert.Equal(t, 3, callCount)
}

func TestRetryInterceptor_SuccessFirstTry(t *testing.T) {
	callCount := 0
	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		return nil
	}

	interceptor := RetryInterceptor(3, 10*time.Millisecond)
	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, invoker)

	require.NoError(t, err)
	assert.Equal(t, 1, callCount)
}

func TestRetryInterceptor_NonRetryableError(t *testing.T) {
	callCount := 0
	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		return status.Error(codes.InvalidArgument, "invalid argument")
	}

	interceptor := RetryInterceptor(3, 10*time.Millisecond)
	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, invoker)

	require.Error(t, err)
	assert.Equal(t, 1, callCount)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestRetryInterceptor_NonRetryableNotFound(t *testing.T) {
	callCount := 0
	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		return status.Error(codes.NotFound, "not found")
	}

	interceptor := RetryInterceptor(3, 10*time.Millisecond)
	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, invoker)

	require.Error(t, err)
	assert.Equal(t, 1, callCount)
	assert.Equal(t, codes.NotFound, status.Code(err))
}

func TestRetryInterceptor_MaxRetriesExceeded(t *testing.T) {
	callCount := 0
	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		return status.Error(codes.Unavailable, "service unavailable")
	}

	interceptor := RetryInterceptor(2, 10*time.Millisecond)
	err := interceptor(context.Background(), "/test.Method", nil, nil, nil, invoker)

	require.Error(t, err)
	assert.Equal(t, 3, callCount) // initial + 2 retries
	assert.Equal(t, codes.Unavailable, status.Code(err))
}

func TestRetryInterceptor_ContextCancelled(t *testing.T) {
	callCount := 0
	ctx, cancel := context.WithCancel(context.Background())

	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		return status.Error(codes.Unavailable, "service unavailable")
	}

	interceptor := RetryInterceptor(3, 10*time.Millisecond)

	// Cancel after a short delay
	go func() {
		time.Sleep(5 * time.Millisecond)
		cancel()
	}()

	err := interceptor(ctx, "/test.Method", nil, nil, nil, invoker)

	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}

func TestRetryStreamInterceptor_Success(t *testing.T) {
	callCount := 0
	streamer := func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		callCount++
		if callCount < 2 {
			return nil, status.Error(codes.Unavailable, "temporary error")
		}
		return nil, nil
	}

	interceptor := RetryStreamInterceptor(3, 10*time.Millisecond)
	_, err := interceptor(context.Background(), nil, nil, "/test.Method", streamer)

	require.NoError(t, err)
	assert.Equal(t, 2, callCount)
}

func TestRetryStreamInterceptor_NonRetryableError(t *testing.T) {
	callCount := 0
	streamer := func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		callCount++
		return nil, status.Error(codes.InvalidArgument, "invalid argument")
	}

	interceptor := RetryStreamInterceptor(3, 10*time.Millisecond)
	_, err := interceptor(context.Background(), nil, nil, "/test.Method", streamer)

	require.Error(t, err)
	assert.Equal(t, 1, callCount)
	assert.Equal(t, codes.InvalidArgument, status.Code(err))
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"unavailable", status.Error(codes.Unavailable, "unavailable"), true},
		{"resource exhausted", status.Error(codes.ResourceExhausted, "quota exceeded"), true},
		{"deadline exceeded", status.Error(codes.DeadlineExceeded, "deadline"), true},
		{"internal", status.Error(codes.Internal, "internal error"), true},
		{"aborted", status.Error(codes.Aborted, "aborted"), true},
		{"invalid argument", status.Error(codes.InvalidArgument, "invalid"), false},
		{"not found", status.Error(codes.NotFound, "not found"), false},
		{"permission denied", status.Error(codes.PermissionDenied, "denied"), false},
		{"nil error", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsRetryable(tt.err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRetryableCodes(t *testing.T) {
	// Test that all expected codes are in the map
	expectedCodes := []codes.Code{
		codes.Unavailable,
		codes.ResourceExhausted,
		codes.DeadlineExceeded,
		codes.Internal,
		codes.Aborted,
	}

	for _, code := range expectedCodes {
		assert.True(t, RetryableCodes[code], "code %v should be retryable", code)
	}

	// Non-retryable codes
	nonRetryableCodes := []codes.Code{
		codes.InvalidArgument,
		codes.NotFound,
		codes.PermissionDenied,
		codes.Unauthenticated,
		codes.FailedPrecondition,
	}

	for _, code := range nonRetryableCodes {
		assert.False(t, RetryableCodes[code], "code %v should not be retryable", code)
	}
}

func TestRetryInterceptor_Jitter(t *testing.T) {
	callCount := 0
	invoker := func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, opts ...grpc.CallOption) error {
		callCount++
		return status.Error(codes.Unavailable, "service unavailable")
	}

	interceptor := RetryInterceptor(3, 10*time.Millisecond)
	interceptor(context.Background(), "/test.Method", nil, nil, nil, invoker)

	// We can't easily test jitter without mocking time, but we can verify
	// the function completes without panicking
	// maxRetries=3 means initial + 3 retries = 4 total attempts
	assert.Equal(t, 4, callCount)
}
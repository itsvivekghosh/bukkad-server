package interceptor

import (
	"context"
	"math/rand"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func RetryInterceptor(maxRetries int, baseDelay time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		var lastErr error
		for attempt := 0; attempt <= maxRetries; attempt++ {
			err := invoker(ctx, method, req, reply, cc, opts...)
			if err == nil {
				return nil
			}

			// Don't retry on non-retryable errors
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument, codes.NotFound, codes.AlreadyExists,
					codes.PermissionDenied, codes.Unauthenticated, codes.FailedPrecondition:
					return err // Non-retryable
				}
			}

			lastErr = err
			if attempt < maxRetries {
				delay := baseDelay * time.Duration(1<<attempt)
				// Add jitter: ±25%
				jitter := time.Duration(rand.Int63n(int64(delay / 4)))
				if rand.Intn(2) == 0 {
					jitter = -jitter
				}
				delay += jitter

				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(delay):
				}
			}
		}
		return lastErr
	}
}

func RetryStreamInterceptor(maxRetries int, baseDelay time.Duration) grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		var lastErr error
		for attempt := 0; attempt <= maxRetries; attempt++ {
			stream, err := streamer(ctx, desc, cc, method, opts...)
			if err == nil {
				return stream, nil
			}

			// Don't retry on non-retryable errors
			if st, ok := status.FromError(err); ok {
				switch st.Code() {
				case codes.InvalidArgument, codes.NotFound, codes.AlreadyExists,
					codes.PermissionDenied, codes.Unauthenticated, codes.FailedPrecondition:
					return nil, err
				}
			}

			lastErr = err
			if attempt < maxRetries {
				delay := baseDelay * time.Duration(1<<attempt)
				jitter := time.Duration(rand.Int63n(int64(delay / 4)))
				if rand.Intn(2) == 0 {
					jitter = -jitter
				}
				delay += jitter

				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(delay):
				}
			}
		}
		return nil, lastErr
	}
}

// RetryableCodes defines which gRPC codes are retryable
var RetryableCodes = map[codes.Code]bool{
	codes.Unavailable:      true,
	codes.ResourceExhausted: true,
	codes.DeadlineExceeded:  true,
	codes.Internal:          true,
	codes.Aborted:           true,
}

func IsRetryable(err error) bool {
	if st, ok := status.FromError(err); ok {
		return RetryableCodes[st.Code()]
	}
	return false
}
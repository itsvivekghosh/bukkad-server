package retry

import (
	"context"
	"errors"
	"net"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestEligible(t *testing.T) {
	connErr := &net.OpError{Err: syscall.ECONNREFUSED}
	canceled := context.Canceled

	tests := []struct {
		name       string
		method     string
		statusCode int
		err        error
		attempt    int
		maxRetries int
		want       bool
	}{
		{"GET retry on 503", "GET", 503, nil, 0, 2, true},
		{"GET retry on 502", "GET", 502, nil, 0, 2, true},
		{"GET retry on 504", "GET", 504, nil, 1, 2, true},
		{"GET no retry on 200", "GET", 200, nil, 0, 2, false},
		{"GET no retry on 500", "GET", 500, nil, 0, 2, false},
		{"POST never retried on 503", "POST", 503, nil, 0, 2, false},
		{"DELETE retried on 503", "DELETE", 503, nil, 0, 2, true},
		{"PUT retried on 502", "PUT", 502, nil, 0, 2, true},
		{"GET retry on connection refused", "GET", 0, connErr, 0, 2, true},
		{"GET no retry on canceled ctx", "GET", 0, canceled, 0, 2, false},
		{"attempts exhausted", "GET", 503, nil, 2, 2, false},
		{"retries disabled", "GET", 503, nil, 0, 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Eligible(tc.method, tc.statusCode, tc.err, tc.attempt, tc.maxRetries))
		})
	}
}

func TestIsRetryableError(t *testing.T) {
	assert.True(t, IsRetryableError(syscall.ECONNRESET))
	assert.False(t, IsRetryableError(context.DeadlineExceeded))
	assert.False(t, IsRetryableError(context.Canceled))
	assert.False(t, IsRetryableError(nil))
	assert.False(t, IsRetryableError(errors.New("boom")))
}

func TestBackoff(t *testing.T) {
	p := Policy{InitialBackoff: 100 * time.Millisecond, MaxBackoff: 2 * time.Second, Multiplier: 2}
	assert.Equal(t, 100*time.Millisecond, Backoff(p, 0))
	assert.Equal(t, 200*time.Millisecond, Backoff(p, 1))
	assert.Equal(t, 400*time.Millisecond, Backoff(p, 2))
	assert.Equal(t, 2*time.Second, Backoff(p, 10), "backoff is capped at MaxBackoff")
}
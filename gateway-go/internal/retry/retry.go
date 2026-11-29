package retry

import (
	"context"
	"errors"
	"io"
	"net"
	"syscall"
	"time"
)

// Policy controls retry behaviour for idempotent upstream calls.
type Policy struct {
	Enabled        bool
	MaxRetries     int
	InitialBackoff time.Duration
	MaxBackoff     time.Duration
	Multiplier     float64
}

// DefaultPolicy returns a sensible default retry policy.
func DefaultPolicy() Policy {
	return Policy{
		Enabled:        true,
		MaxRetries:     2,
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     2 * time.Second,
		Multiplier:     2.0,
	}
}

// IsIdempotent reports whether the HTTP method is safe to retry.
func IsIdempotent(method string) bool {
	switch method {
	case "GET", "HEAD", "PUT", "DELETE", "OPTIONS", "TRACE":
		return true
	default:
		return false
	}
}

// IsRetryableStatus reports whether the status code represents a transient
// upstream failure that is safe to retry.
func IsRetryableStatus(code int) bool {
	switch code {
	case 502, 503, 504:
		return true
	default:
		return false
	}
}

// IsRetryableError reports whether err represents a transient transport error.
// Context cancellation and deadline errors are never retried.
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	if errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EPIPE) ||
		errors.Is(err, syscall.ETIMEDOUT) {
		return true
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return true
	}
	return false
}

// Eligible decides whether another attempt should be made.
//
// attempt is the zero-based index of the attempt that just completed.
// statusCode is 0 when no response was received. err is nil when a response
// was received.
func Eligible(method string, statusCode int, err error, attempt, maxRetries int) bool {
	if maxRetries <= 0 || attempt >= maxRetries {
		return false
	}
	if !IsIdempotent(method) {
		return false
	}
	if err != nil {
		return IsRetryableError(err)
	}
	return IsRetryableStatus(statusCode)
}

// Backoff returns the delay before the next attempt (zero-based attempt index).
func Backoff(p Policy, attempt int) time.Duration {
	if p.InitialBackoff <= 0 {
		p.InitialBackoff = 100 * time.Millisecond
	}
	mult := p.Multiplier
	if mult < 1 {
		mult = 2
	}
	delay := float64(p.InitialBackoff)
	for i := 0; i < attempt; i++ {
		delay *= mult
		if p.MaxBackoff > 0 && delay >= float64(p.MaxBackoff) {
			return p.MaxBackoff
		}
	}
	if p.MaxBackoff > 0 && delay > float64(p.MaxBackoff) {
		delay = float64(p.MaxBackoff)
	}
	return time.Duration(delay)
}
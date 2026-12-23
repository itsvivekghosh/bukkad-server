package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/bhukkad/platform/resilience"
)

// RetryableHTTPRoundTripper wraps an http.RoundTripper with exponential backoff
// retry for transient failures (5xx responses, connection errors, timeouts).
type RetryableHTTPRoundTripper struct {
	baseRT http.RoundTripper
	cfg    resilience.RetryConfig
}

// NewRetryableHTTPRoundTripper creates a RoundTripper with retry logic.
// Default config: 3 retries, 100ms base delay, 5s max delay, jitter enabled.
func NewRetryableHTTPRoundTripper(baseRT http.RoundTripper, cfg resilience.RetryConfig) *RetryableHTTPRoundTripper {
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.BaseDelay == 0 {
		cfg.BaseDelay = 100 * time.Millisecond
	}
	if cfg.MaxDelay == 0 {
		cfg.MaxDelay = 5 * time.Second
	}
	if !cfg.Jitter {
		cfg.Jitter = true
	}
	if cfg.Retryable == nil {
		cfg.Retryable = defaultRetryable
	}
	return &RetryableHTTPRoundTripper{baseRT: baseRT, cfg: cfg}
}

// defaultRetryable returns true for transient errors that should be retried.
func defaultRetryable(err error) bool {
	if err == nil {
		return false
	}
	// Context cancelled/deadline exceeded should not be retried
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	// Connection refused, timeout, etc. are retryable
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	// Check for HTTP 5xx responses
	var urlErr *urlError
	if errors.As(err, &urlErr) {
		return true
	}
	return false
}

type urlError struct{}

func (e *urlError) Error() string { return "url error" }

// RoundTrip executes the request with retry on transient failures.
func (r *RetryableHTTPRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	var (
		resp *http.Response
		err  error
	)

	retryFn := func() error {
		// Clone the request for each attempt (body may have been consumed)
		reqClone := req.Clone(req.Context())
		resp, err = r.baseRT.RoundTrip(reqClone)
		if err != nil {
			return err
		}

		// Retry on 5xx responses (except 501 Not Implemented)
		if resp.StatusCode >= 500 && resp.StatusCode != 501 {
			resp.Body.Close()
			return errors.New("server error: " + resp.Status)
		}

		return nil
	}

	if err := resilience.Retry(req.Context(), r.cfg, retryFn); err != nil {
		// Return the last response if we have one, otherwise the error
		if resp != nil {
			return resp, nil
		}
		return nil, err
	}

	return resp, nil
}

// Ensure RetryableHTTPRoundTripper implements http.RoundTripper
var _ http.RoundTripper = (*RetryableHTTPRoundTripper)(nil)
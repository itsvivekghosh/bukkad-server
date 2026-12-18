package http

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/bhukkad/platform/logger"
	"go.opentelemetry.io/otel/propagation"
)

// ErrBodyTooLarge is returned when a response body exceeds the caller's cap.
var ErrBodyTooLarge = errors.New("response body too large")

// ReadBounded reads r fully but fails with ErrBodyTooLarge past maxBytes.
func ReadBounded(r io.Reader, maxBytes int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > maxBytes {
		return nil, ErrBodyTooLarge
	}
	return body, nil
}

// DoBounded executes req with the shared pooled client, a timeout derived
// from ctx (timeout>0 imposes one), trace-context + correlation-ID
// propagation, and a bounded response read. It returns the body, status
// code and headers; the response body is always closed internally.
func DoBounded(ctx context.Context, req *http.Request, timeout time.Duration, maxBytes int64) ([]byte, int, http.Header, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	propagation.TraceContext{}.Inject(ctx, propagation.HeaderCarrier(req.Header))
	if req.Header.Get("X-Request-ID") == "" {
		if rid := logger.GetCorrelationID(ctx); rid != "" {
			req.Header.Set("X-Request-ID", rid)
		}
	}
	client := GetHTTPClient()
	defer PutHTTPClient(client)
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		return nil, 0, nil, err
	}
	defer resp.Body.Close()
	body, err := ReadBounded(resp.Body, maxBytes)
	if err != nil {
		return nil, resp.StatusCode, resp.Header, err
	}
	return body, resp.StatusCode, resp.Header, nil
}

// ServiceAuthHeader returns a Bearer header preferring a dedicated service
// token from envVar, falling back to the caller's Authorization header
// (legacy behaviour) when no service token is configured.
func ServiceAuthHeader(envVar, fallback string) string {
	if tok := os.Getenv(envVar); tok != "" {
		return "Bearer " + tok
	}
	return fallback
}

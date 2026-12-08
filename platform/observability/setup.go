package observability

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// fiberResponseWriter adapts *fiber.Ctx to http.ResponseWriter.
type fiberResponseWriter struct {
	c       *fiber.Ctx
	written bool
}

func (w *fiberResponseWriter) Header() http.Header {
	h := make(http.Header)
	w.c.Response().Header.VisitAll(func(k, v []byte) {
		h.Set(string(k), string(v))
	})
	return h
}

func (w *fiberResponseWriter) Write(p []byte) (int, error) {
	if !w.written {
		w.written = true
	}
	return w.c.Response().BodyWriter().Write(p)
}

func (w *fiberResponseWriter) WriteHeader(code int) {
	w.c.Status(code)
}

// sampleRateFromEnv returns a bounded sample rate from OTEL_SAMPLE_RATE.
// Default is 0.1 (10%) — safe for high-throughput production. A value of 1.0
// at 100K TPS would overwhelm the collector.
func sampleRateFromEnv() float64 {
	v := os.Getenv("OTEL_SAMPLE_RATE")
	if v == "" {
		return 0.1
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f < 0 || f > 1 {
		return 0.1
	}
	return f
}

// SetupObservability initializes tracing and returns a shutdown function.
// Sample rate is read from OTEL_SAMPLE_RATE (default 0.1).
func SetupObservability(serviceName string, otlpEndpoint string) (*tracing.TracerProvider, func(), error) {
	return SetupObservabilityWithSampleRate(serviceName, otlpEndpoint, sampleRateFromEnv())
}

// SetupObservabilityWithSampleRate initializes tracing with an explicit sample rate.
func SetupObservabilityWithSampleRate(serviceName string, otlpEndpoint string, sampleRate float64) (*tracing.TracerProvider, func(), error) {
	if sampleRate < 0 || sampleRate > 1 {
		sampleRate = 0.1
	}
	tp, err := tracing.InitTracer(tracing.TracerConfig{
		ServiceName:    serviceName,
		ServiceVersion: "1.0.0",
		Environment:    "production",
		OTLPEndpoint:   otlpEndpoint,
		SampleRate:     sampleRate,
	})
	if err != nil {
		return nil, nil, err
	}

	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = tp.Shutdown(ctx)
	}

	return tp, shutdown, nil
}

// MetricsHandler returns an HTTP handler for Prometheus metrics.
func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

// FiberMetricsHandler returns a Fiber handler for Prometheus metrics.
func FiberMetricsHandler() fiber.Handler {
	h := promhttp.Handler()
	return func(c *fiber.Ctx) error {
		w := &fiberResponseWriter{c: c}
		// Build a real request so promhttp does not receive nil (avoids panic).
		req, err := http.NewRequest(http.MethodGet, c.OriginalURL(), nil)
		if err != nil {
			return c.Status(http.StatusInternalServerError).SendString("failed to build request")
		}
		h.ServeHTTP(w, req.WithContext(c.Context()))
		return nil
	}
}
package metrics

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricsMiddlewareRecordsDuration(t *testing.T) {
	app := fiber.New()
	app.Use(MetricsMiddleware("test-svc", 10000))
	app.Get("/ping", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"ok": true}) })

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/ping", nil))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("request failed: %v status=%v", err, resp.StatusCode)
	}
	mfs, gerr := prometheus.DefaultGatherer.Gather()
	if gerr != nil {
		t.Fatalf("gather: %v", gerr)
	}
	found := false
	for _, mf := range mfs {
		if mf.GetName() == "http_server_request_duration_seconds" && len(mf.GetMetric()) > 0 {
			found = true
		}
	}
	if !found {
		t.Fatalf("http_server_request_duration_seconds has no series after request")
	}
}

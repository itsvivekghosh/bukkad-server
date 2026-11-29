package gateway

import (
	"fmt"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

// TestGatewayLoadSmoke is a lightweight in-process load smoke test.
func TestGatewayLoadSmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping load smoke in short mode")
	}

	app := fiber.New()
	app.Get("/api/v1/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	const goroutines = 50
	const perG = 20
	var success int64
	var fail int64

	var wg sync.WaitGroup
	start := time.Now()
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perG; j++ {
				resp, err := app.Test(httptest.NewRequest("GET", "/api/v1/health", nil))
				if err == nil && resp.StatusCode == 200 {
					atomic.AddInt64(&success, 1)
				} else {
					atomic.AddInt64(&fail, 1)
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)

	total := success + fail
	rps := float64(total) / elapsed.Seconds()
	fmt.Printf("load smoke: total=%d success=%d fail=%d rps=%.0f elapsed=%s\n", total, success, fail, rps, elapsed)
	if success == 0 {
		t.Fatal("no successful requests")
	}
}
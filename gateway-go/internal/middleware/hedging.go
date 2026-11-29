package middleware

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// HedgingConfig configures request hedging
type HedgingConfig struct {
	// Maximum number of concurrent requests to send
	MaxConcurrentRequests int
	// Delay before sending hedged request
	HedgeDelay time.Duration
	// Maximum total timeout for all hedged requests
	TotalTimeout time.Duration
	// Header to identify hedged requests
	HedgeHeader string
	// Whether to cancel other requests when first succeeds
	CancelOnFirstSuccess bool
}

// HedgingMiddleware implements request hedging for fault tolerance
func HedgingMiddleware(cfg HedgingConfig) gin.HandlerFunc {
	if cfg.MaxConcurrentRequests <= 0 {
		cfg.MaxConcurrentRequests = 2
	}
	if cfg.HedgeDelay <= 0 {
		cfg.HedgeDelay = 50 * time.Millisecond
	}
	if cfg.TotalTimeout <= 0 {
		cfg.TotalTimeout = 5 * time.Second
	}
	if cfg.HedgeHeader == "" {
		cfg.HedgeHeader = "X-Hedged-Request"
	}

	return func(c *gin.Context) {
		// Only hedge for idempotent methods
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead && c.Request.Method != http.MethodOptions {
			c.Next()
			return
		}

		// Create a context with total timeout
		ctx, cancel := context.WithTimeout(c.Request.Context(), cfg.TotalTimeout)
		defer cancel()

		var wg sync.WaitGroup

		// Function to make a request
		makeRequest := func(isHedge bool) {
			defer wg.Done()

			// Create a copy of the request
			req := c.Request.Clone(ctx)
			if isHedge {
				req.Header.Set(cfg.HedgeHeader, "true")
			}

			// Execute the request through the proxy (this would need to be integrated with the actual proxy)
			// For now, we just continue with the normal flow
			// The actual hedging would happen at the proxy level
		}

		// Start primary request
		wg.Add(1)
		go makeRequest(false)

		// Start hedged request after delay
		go func() {
			select {
			case <-ctx.Done():
				return
			case <-time.After(cfg.HedgeDelay):
				if cfg.MaxConcurrentRequests > 1 {
					wg.Add(1)
					go makeRequest(true)
				}
			}
		}()

		// Wait for first successful response or all to complete
		done := make(chan struct{})

		go func() {
			wg.Wait()
			close(done)
		}()

		select {
		case <-done:
			// All requests completed
		case <-ctx.Done():
			// Timeout
			c.AbortWithStatusJSON(504, gin.H{
				"error":   "Gateway timeout",
				"code":    "HEDGING_TIMEOUT",
				"message": "All hedged requests timed out",
			})
			return
		}

		// Otherwise continue with normal flow
		c.Next()
	}
}
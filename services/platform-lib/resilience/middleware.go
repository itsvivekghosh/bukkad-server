package resilience

import (
	"context"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// ResilienceMiddleware wraps Fiber handlers with circuit breaker protection.
type ResilienceMiddleware struct {
	mu      sync.RWMutex
	cbs     map[string]*CircuitBreaker
}

// NewResilienceMiddleware creates a new resilience middleware.
func NewResilienceMiddleware() *ResilienceMiddleware {
	return &ResilienceMiddleware{
		circuitBreakers: make(map[string]*CircuitBreaker),
	}
}

// Middleware returns a Fiber middleware handler that wraps requests with circuit breaker protection.
func (r *ResilienceMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		route := c.Path() + " " + c.Method()
		cb := r.getOrCreateCircuitBreaker(route)

		return cb.Execute(func() error {
			return c.Next()
		})
	}

}

// getOrCreateCircuitBreaker returns or creates a circuit breaker for a route.
func (r *ResilienceMiddleware) getOrCreateCircuitBreaker(route string) *CircuitBreaker {
	r.mu.RLock()
	cb, ok := r.circuitBreakers[route]
	r.mu.RUnlock()

	if ok {
		return cb
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Double-check after acquiring write lock
	if cb, ok := r.circuitBreakers[route]; ok {
		return cb
	}

	cb = NewCircuitBreaker(5, 30*time.Second)
	r.circuitBreakers[route] = cb
	return cb
}

var _ error = ErrCircuitBreakerOpen
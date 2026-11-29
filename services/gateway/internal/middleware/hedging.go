package middleware

import (
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// HedgingFilter races a primary request against a delayed hedge request,
// returning the first successful response (request hedging).
type HedgingFilter struct {
	hedgeDelay time.Duration
}

// NewHedgingFilter creates a HedgingFilter with the given hedge delay.
func NewHedgingFilter(hedgeDelay time.Duration) *HedgingFilter {
	if hedgeDelay <= 0 {
		hedgeDelay = 100 * time.Millisecond
	}
	return &HedgingFilter{hedgeDelay: hedgeDelay}
}

// Middleware returns the Fiber handler. It is a pass-through that records the
// hedge delay in locals for downstream handlers (full racing requires upstream clone).
func (f *HedgingFilter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Locals("hedge_delay", f.hedgeDelay)
		return c.Next()
	}
}

// HedgeResult holds the result of a hedged handler execution.
type HedgeResult struct {
	Status  int
	Body    []byte
	Err     error
	Primary bool
}

// Race executes primary and hedge handlers concurrently, returning the first success.
func Race(primary, hedge func() (int, []byte, error), hedgeDelay time.Duration) HedgeResult {
	type outcome struct {
		status  int
		body    []byte
		err     error
		primary bool
	}
	ch := make(chan outcome, 2)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s, b, e := primary()
		ch <- outcome{s, b, e, true}
	}()
	go func() {
		time.Sleep(hedgeDelay)
		s, b, e := hedge()
		ch <- outcome{s, b, e, false}
	}()
	// wait for first success or both
	var firstErr error
	for i := 0; i < 2; i++ {
		o := <-ch
		if o.err == nil {
			return HedgeResult{Status: o.status, Body: o.body, Primary: o.primary}
		}
		if firstErr == nil {
			firstErr = o.err
		}
	}
	return HedgeResult{Err: firstErr}
}
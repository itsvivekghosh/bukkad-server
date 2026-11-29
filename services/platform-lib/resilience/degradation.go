package resilience

import "errors"

// ErrServiceUnavailable is returned when all fallbacks fail.
var ErrServiceUnavailable = errors.New("service unavailable")

// FallbackFunc represents a fallback function.
type FallbackFunc func() (interface{}, error)

// GracefulDegradation wraps a primary function with fallback logic.
type GracefulDegradation struct {
	primary     func() (interface{}, error)
	fallbacks   []func() (interface{}, error)
}

// NewGracefulDegradation creates a new graceful degradation handler.
func NewGracefulDegradation(primary func() (interface{}, error), fallbacks ...func() (interface{}, error)) *GracefulDegradation {
	return &GracefulDegradation{
		primary:   primary,
		fallbacks: fallbacks,
	}
}

// Execute executes the primary function, falling back to fallbacks on failure.
func (g *GracefulDegradation) Execute() (interface{}, error) {
	result, err := g.primary()
	if err == nil {
		return result, nil
	}

	for _, fallback := range g.fallbacks {
		result, err := fallback()
		if err == nil {
			return result, nil
		}
	}

	return nil, ErrServiceUnavailable
}

// ExecuteError is like Execute but returns error directly without wrapping.
func (g *GracefulDegradation) ExecuteError(f func() error) error {
	if err := f(); err == nil {
		return nil
	}

	for _, f := range g.fallbacks {
		if err := f(); err == nil {
			return nil
		}
	}
	return ErrServiceUnavailable
}
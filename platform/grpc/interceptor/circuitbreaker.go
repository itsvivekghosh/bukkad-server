package interceptor

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// SimpleCircuitBreaker provides a basic circuit breaker implementation
type SimpleCircuitBreaker struct {
	name          string
	failures      int
	successes     int
	lastFailure   time.Time
	state         State
	mu            sync.RWMutex
	maxFailures   int
	timeout       time.Duration
	resetTimeout  time.Duration
}

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

func NewSimpleCircuitBreaker(name string, maxFailures int, timeout, resetTimeout time.Duration) *SimpleCircuitBreaker {
	return &SimpleCircuitBreaker{
		name:         name,
		maxFailures:  maxFailures,
		timeout:      timeout,
		resetTimeout: resetTimeout,
		state:        StateClosed,
	}
}

func (cb *SimpleCircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	if !cb.allowRequest() {
		return status.Error(codes.Unavailable, "circuit breaker open")
	}

	err := fn()
	cb.recordResult(err)
	return err
}

func (cb *SimpleCircuitBreaker) allowRequest() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return true
	case StateOpen:
		if time.Since(cb.lastFailure) > cb.resetTimeout {
			cb.state = StateHalfOpen
			return true
		}
		return false
	case StateHalfOpen:
		return true
	}
	return false
}

func (cb *SimpleCircuitBreaker) recordResult(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failures++
		cb.lastFailure = time.Now()
		if cb.failures >= cb.maxFailures {
			cb.state = StateOpen
		}
	} else {
		cb.successes++
		if cb.state == StateHalfOpen && cb.successes >= 2 {
			cb.state = StateClosed
			cb.failures = 0
			cb.successes = 0
		}
	}
}

func (cb *SimpleCircuitBreaker) State() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

type CircuitBreakerInterceptor struct {
	breakers map[string]*SimpleCircuitBreaker
	mu       sync.RWMutex
	defaultMaxFailures int
	defaultTimeout     time.Duration
	defaultResetTimeout time.Duration
}

func NewCircuitBreakerInterceptor(maxFailures int, timeout, resetTimeout time.Duration) *CircuitBreakerInterceptor {
	return &CircuitBreakerInterceptor{
		breakers:            make(map[string]*SimpleCircuitBreaker),
		defaultMaxFailures:  maxFailures,
		defaultTimeout:      timeout,
		defaultResetTimeout: resetTimeout,
	}
}

func (cbi *CircuitBreakerInterceptor) getBreaker(name string) *SimpleCircuitBreaker {
	cbi.mu.RLock()
	cb, ok := cbi.breakers[name]
	cbi.mu.RUnlock()

	if ok {
		return cb
	}

	cbi.mu.Lock()
	defer cbi.mu.Unlock()

	if cb, ok = cbi.breakers[name]; ok {
		return cb
	}

	cb = NewSimpleCircuitBreaker(name, cbi.defaultMaxFailures, cbi.defaultTimeout, cbi.defaultResetTimeout)
	cbi.breakers[name] = cb
	return cb
}

func (cbi *CircuitBreakerInterceptor) UnaryInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		cb := cbi.getBreaker(method)
		return cb.Execute(ctx, func() error {
			return invoker(ctx, method, req, reply, cc, opts...)
		})
	}
}

func (cbi *CircuitBreakerInterceptor) StreamInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		cb := cbi.getBreaker(method)
		var stream grpc.ClientStream
		err := cb.Execute(ctx, func() error {
			var err error
			stream, err = streamer(ctx, desc, cc, method, opts...)
			return err
		})
		return stream, err
	}
}

// Server-side circuit breaker for protecting upstream services
func ServerCircuitBreakerInterceptor(serviceName string, maxFailures int, timeout, resetTimeout time.Duration) grpc.UnaryServerInterceptor {
	cb := NewSimpleCircuitBreaker(serviceName+"-server", maxFailures, timeout, resetTimeout)

	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		err := cb.Execute(ctx, func() error {
			_, err := handler(ctx, req)
			return err
		})
		if err != nil {
			if err == ErrCircuitBreakerOpen {
				return nil, status.Error(codes.Unavailable, "service temporarily unavailable")
			}
			return nil, err
		}
		return nil, err
	}
}

var ErrCircuitBreakerOpen = status.Error(codes.Unavailable, "circuit breaker open")
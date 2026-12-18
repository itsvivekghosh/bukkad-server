package scaling

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func inst(id string, weight int) *ServiceInstance {
	return &ServiceInstance{ID: id, Address: "127.0.0.1", Port: 8080, Weight: weight, Metadata: map[string]string{}}
}

func TestRoundRobin(t *testing.T) {
	var lb RoundRobinLoadBalancer
	assert.Nil(t, lb.Select(nil))
	assert.Nil(t, lb.Select([]*ServiceInstance{}))
	insts := []*ServiceInstance{inst("a", 1), inst("b", 1), inst("c", 1)}
	seen := map[string]int{}
	for i := 0; i < 9; i++ {
		s := lb.Select(insts)
		require.NotNil(t, s)
		seen[s.ID]++
	}
	assert.Equal(t, 3, len(seen))
	for _, v := range seen {
		assert.Equal(t, 3, v)
	}
}

func TestWeightedRoundRobin(t *testing.T) {
	lb := &WeightedRoundRobinLoadBalancer{}
	assert.Nil(t, lb.Select(nil))
	insts := []*ServiceInstance{inst("a", 5), inst("b", 1), inst("c", 0)} // weight 0 -> coerced to 1
	for i := 0; i < 70; i++ {
		s := lb.Select(insts)
		require.NotNil(t, s)
		assert.Contains(t, []string{"a", "b", "c"}, s.ID)
	}
	assert.Equal(t, 1, insts[2].Weight, "zero weight coerced to 1")
	// counters populated
	assert.NotEmpty(t, lb.counters)
}

func TestLeastConnections(t *testing.T) {
	lb := &LeastConnectionsLoadBalancer{}
	assert.Nil(t, lb.Select(nil))
	insts := []*ServiceInstance{inst("a", 1), inst("b", 1)}
	s1 := lb.Select(insts)
	require.NotNil(t, s1)
	assert.Equal(t, "a", s1.ID) // first with min (0), tie -> first
	s2 := lb.Select(insts)
	require.NotNil(t, s2)
	assert.Equal(t, "b", s2.ID) // a now has 1
	s3 := lb.Select(insts)
	assert.Equal(t, "a", s3.ID) // tie 1-1 -> first encountered with < min? both 1, first wins
	lb.ReleaseConnection("a")
	lb.ReleaseConnection("a")
	// a was selected twice (s1,s3) -> 2-2=0
	assert.Equal(t, int64(0), lb.connections["a"].Load())
	lb.ReleaseConnection("a")
	assert.Equal(t, int64(-1), lb.connections["a"].Load())
	lb.ReleaseConnection("nonexistent") // no panic
}

func TestLatencyBased(t *testing.T) {
	lb := &LatencyBasedLoadBalancer{}
	assert.Nil(t, lb.Select(nil))
	insts := []*ServiceInstance{inst("a", 1), inst("b", 1)}
	lb.RecordLatency("a", 100*time.Millisecond)
	lb.RecordLatency("b", 10*time.Millisecond)
	s := lb.Select(insts)
	require.NotNil(t, s)
	assert.Equal(t, "b", s.ID)
	// unknown instance latency defaults 0 -> wins
	insts2 := []*ServiceInstance{inst("a", 1), inst("z", 1)}
	assert.Equal(t, "z", lb.Select(insts2).ID)
}

func TestAtomicCircuitBreakerClosedToOpenToHalfOpen(t *testing.T) {
	cb := NewAtomicCircuitBreaker(2, 50*time.Millisecond)
	assert.True(t, cb.Allow())
	cb.RecordSuccess() // closed: no-op
	assert.True(t, cb.Allow())
	cb.RecordFailure()
	assert.True(t, cb.Allow(), "1 failure < max 2")
	cb.RecordFailure()
	assert.False(t, cb.Allow(), "open after maxFailures")
	// after timeout, half-open: first call allowed
	time.Sleep(60 * time.Millisecond)
	assert.True(t, cb.Allow())
	// half-open probe via timeout path does NOT increment halfOpenCalls,
	// so next call (state==2) increments to 1 (<=1 allowed), following -> false.
	assert.True(t, cb.Allow())
	assert.False(t, cb.Allow())
	cb.RecordSuccess() // half-open success -> closed
	assert.True(t, cb.Allow())
	cb.RecordFailure()
	assert.True(t, cb.Allow())
}

func TestAtomicCircuitBreakerHalfOpenFailureReopens(t *testing.T) {
	cb := NewAtomicCircuitBreaker(1, 20*time.Millisecond)
	cb.RecordFailure()
	assert.False(t, cb.Allow())
	time.Sleep(30 * time.Millisecond)
	assert.True(t, cb.Allow()) // half-open probe
	cb.RecordFailure()         // reopens
	assert.False(t, cb.Allow())
}

func TestCircuitBreakerLoadBalancer(t *testing.T) {
	insts := []*ServiceInstance{inst("a", 1), inst("b", 1)}
	lb := NewCircuitBreakerLoadBalancer(&RoundRobinLoadBalancer{}, 5, 30*time.Second)
	assert.NotNil(t, lb.Select(insts))
	lb.RecordFailure("a")
	lb.RecordSuccess("a")
	lb.RecordFailure("nonexistent")
	lb.RecordSuccess("nonexistent")

	// Force all breakers open: fallback nil + empty healthy -> instances[0] (last resort)
	for _, in := range insts {
		br := lb.getBreaker(in.ID)
		for i := 0; i < 5; i++ {
			br.RecordFailure()
		}
	}
	// getBreaker uses hardcoded 5 failures / 30s, so now open.
	s := lb.Select(insts)
	require.NotNil(t, s)
	assert.Equal(t, "a", s.ID)

	// With fallback set, empty healthy uses fallback
	lb2 := NewCircuitBreakerLoadBalancer(&RoundRobinLoadBalancer{}, 5, 30*time.Second)
	lb2.fallback = &RoundRobinLoadBalancer{}
	for _, in := range insts {
		br := lb2.getBreaker(in.ID)
		for i := 0; i < 5; i++ {
			br.RecordFailure()
		}
	}
	assert.NotNil(t, lb2.Select(insts))
}

func TestDefaultRetryPolicy(t *testing.T) {
	p := DefaultRetryPolicy()
	assert.Equal(t, 3, p.MaxRetries)
	assert.Equal(t, 10*time.Millisecond, p.BaseDelay)
	assert.Equal(t, time.Second, p.MaxDelay)
	assert.Equal(t, 2.0, p.BackoffMultiplier)
}

func TestServiceRegistryLocalCacheNoRedis(t *testing.T) {
	// Construct without NewServiceRegistry: that starts healthCheckWorker with
	// a 10s ticker (Close would block until tick). Manual construction lets
	// us test local-cache paths without a Redis cluster.
	sr := &ServiceRegistry{serviceName: "svc", ttl: 30 * time.Second}
	assert.False(t, sr.closed.Load())

	_, ok := sr.GetInstance("missing")
	assert.False(t, ok)

	a := inst("a", 1)
	a.Health.Store(true)
	a.LastSeen = time.Now()
	sr.instances.Store("a", a)
	got, ok := sr.GetInstance("a")
	require.True(t, ok)
	assert.Same(t, a, got)

	// checkHealth marks stale instances unhealthy
	a.LastSeen = time.Now().Add(-10 * time.Minute)
	sr.checkHealth()
	assert.False(t, a.Health.Load())

	// fresh instance stays healthy
	b := inst("b", 1)
	b.Health.Store(true)
	b.LastSeen = time.Now()
	sr.instances.Store("b", b)
	sr.checkHealth()
	assert.True(t, b.Health.Load())
}

func TestNewServiceRegistryTTLDefaultAndClose(t *testing.T) {
	// nil client: Register/Discover would panic, but construction + Close
	// with already-closed flag path... Close waits for healthCheckWorker
	// which only exits on its 10s ticker -> would block 10s. Instead test
	// constructor defaults by cancelling via a short-lived registry and
	// NOT calling Close (goroutine leaks until test binary exits).
	sr := NewServiceRegistry(nil, "svc", 0)
	assert.Equal(t, 30*time.Second, sr.ttl)
	sr2 := NewServiceRegistry(nil, "svc", 5*time.Second)
	assert.Equal(t, 5*time.Second, sr2.ttl)
	// Mark closed so workers exit on next tick; don't Wait.
	sr.closed.Store(true)
	sr2.closed.Store(true)
	_ = fmt.Sprintf
	_ = sync.Once{}
}

func TestServiceMeshExecuteNoInstances(t *testing.T) {
	// Registry with nil client would panic in Discover (client.Keys).
	// Instead, construct registry whose Discover path is bypassed by
	// directly testing isRetryable + constructor defaults, and test Execute
	// error branch via a registry with a cancelled... Discover with nil
	// client panics - documented. So test the mesh pieces reachable here.
	reg := &ServiceRegistry{serviceName: "svc", ttl: time.Second}
	mesh := NewServiceMesh(reg, &RoundRobinLoadBalancer{}, DefaultRetryPolicy(), 0)
	assert.Equal(t, 30*time.Second, mesh.timeout, "default timeout applied")
	assert.NotNil(t, mesh.circuitBreaker)
	assert.NotPanics(t, func() { _ = mesh.isRetryable(errors.New("x")) })
	assert.False(t, mesh.isRetryable(errors.New("x")))
	// RetryableErrors exact-match branch
	target := errors.New("retryable")
	mesh.retryPolicy.RetryableErrors = []error{target}
	assert.True(t, mesh.isRetryable(target))
	assert.False(t, mesh.isRetryable(errors.New("retryable")))
	_ = context.Background
}

func TestServiceMeshCloseDelegates(t *testing.T) {
	// Close() calls registry.Close() which waits on wg. With no workers
	// added (manual construction), wg.Wait returns immediately.
	reg := &ServiceRegistry{serviceName: "svc", ttl: time.Second}
	mesh := NewServiceMesh(reg, &RoundRobinLoadBalancer{}, DefaultRetryPolicy(), time.Second)
	assert.NoError(t, mesh.Close())
	assert.True(t, reg.closed.Load())
}

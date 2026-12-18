package scaling

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// ServiceInstance represents a single service instance
type ServiceInstance struct {
	ID       string
	Address  string
	Port     int
	Metadata map[string]string
	Health   atomic.Bool
	Weight   int
	LastSeen time.Time
}

// ServiceRegistry manages service discovery and health checking
type ServiceRegistry struct {
	client      *redis.ClusterClient
	serviceName string
	instances   sync.Map // map[string]*ServiceInstance
	ttl         time.Duration
	mu          sync.RWMutex
	wg          sync.WaitGroup
	closed      atomic.Bool
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry(client *redis.ClusterClient, serviceName string, ttl time.Duration) *ServiceRegistry {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}

	sr := &ServiceRegistry{
		client:      client,
		serviceName: serviceName,
		ttl:         ttl,
	}

	// Start health check worker
	sr.wg.Add(1)
	go sr.healthCheckWorker()

	return sr
}

// Register registers a service instance
func (sr *ServiceRegistry) Register(ctx context.Context, instance *ServiceInstance) error {
	if instance.ID == "" {
		return fmt.Errorf("instance ID required")
	}

	key := fmt.Sprintf("service:%s:%s", sr.serviceName, instance.ID)
	data := fmt.Sprintf("%s:%d|%d|%v", instance.Address, instance.Port, instance.Weight, instance.Metadata)

	// Store with TTL
	err := sr.client.Set(ctx, key, data, sr.ttl).Err()
	if err != nil {
		return err
	}

	// Add to local cache
	instance.Health.Store(true)
	instance.LastSeen = time.Now()
	sr.instances.Store(instance.ID, instance)

	// Start heartbeat
	sr.wg.Add(1)
	go sr.heartbeat(instance)

	return nil
}

// Deregister removes a service instance
func (sr *ServiceRegistry) Deregister(ctx context.Context, instanceID string) error {
	key := fmt.Sprintf("service:%s:%s", sr.serviceName, instanceID)
	err := sr.client.Del(ctx, key).Err()

	sr.instances.Delete(instanceID)
	return err
}

// Discover returns all healthy instances
func (sr *ServiceRegistry) Discover(ctx context.Context) ([]*ServiceInstance, error) {
	pattern := fmt.Sprintf("service:%s:*", sr.serviceName)
	keys, err := sr.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	var instances []*ServiceInstance
	for _, key := range keys {
		data, err := sr.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}
		// Parse data and create instance
		// Simplified for brevity
		_ = data
	}

	// Also include locally registered instances
	sr.instances.Range(func(key, value interface{}) bool {
		inst := value.(*ServiceInstance)
		if inst.Health.Load() {
			instances = append(instances, inst)
		}
		return true
	})

	return instances, nil
}

// GetInstance returns a specific instance by ID
func (sr *ServiceRegistry) GetInstance(instanceID string) (*ServiceInstance, bool) {
	val, ok := sr.instances.Load(instanceID)
	if !ok {
		return nil, false
	}
	return val.(*ServiceInstance), true
}

// heartbeat sends periodic heartbeats for an instance
func (sr *ServiceRegistry) heartbeat(instance *ServiceInstance) {
	defer sr.wg.Done()
	ticker := time.NewTicker(sr.ttl / 3)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if sr.closed.Load() {
				return
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			key := fmt.Sprintf("service:%s:%s", sr.serviceName, instance.ID)
			data := fmt.Sprintf("%s:%d|%d|%v", instance.Address, instance.Port, instance.Weight, instance.Metadata)
			sr.client.Set(ctx, key, data, sr.ttl)
			instance.LastSeen = time.Now()
			cancel()
		}
	}
}

// healthCheckWorker periodically checks instance health
func (sr *ServiceRegistry) healthCheckWorker() {
	defer sr.wg.Done()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if sr.closed.Load() {
				return
			}
			sr.checkHealth()
		}
	}
}

func (sr *ServiceRegistry) checkHealth() {
	sr.instances.Range(func(key, value interface{}) bool {
		inst := value.(*ServiceInstance)
		if time.Since(inst.LastSeen) > sr.ttl*2 {
			inst.Health.Store(false)
		}
		return true
	})
}

// Close closes the service registry
func (sr *ServiceRegistry) Close() error {
	sr.closed.Store(true)
	sr.wg.Wait()
	return nil
}

// LoadBalancer provides various load balancing strategies
type LoadBalancer interface {
	Select(instances []*ServiceInstance) *ServiceInstance
}

// RoundRobinLoadBalancer implements round-robin load balancing
type RoundRobinLoadBalancer struct {
	counter atomic.Uint64
}

func (lb *RoundRobinLoadBalancer) Select(instances []*ServiceInstance) *ServiceInstance {
	if len(instances) == 0 {
		return nil
	}
	idx := lb.counter.Add(1) % uint64(len(instances))
	return instances[idx]
}

// WeightedRoundRobinLoadBalancer implements weighted round-robin
type WeightedRoundRobinLoadBalancer struct {
	counters map[string]*atomic.Uint64
	mu       sync.Mutex
}

func (lb *WeightedRoundRobinLoadBalancer) Select(instances []*ServiceInstance) *ServiceInstance {
	if len(instances) == 0 {
		return nil
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.counters == nil {
		lb.counters = make(map[string]*atomic.Uint64)
	}

	// Calculate total weight
	totalWeight := 0
	for _, inst := range instances {
		if inst.Weight <= 0 {
			inst.Weight = 1
		}
		totalWeight += inst.Weight
		if lb.counters[inst.ID] == nil {
			lb.counters[inst.ID] = &atomic.Uint64{}
		}
	}

	// Select based on weight
	r := rand.Intn(totalWeight)
	current := 0
	for _, inst := range instances {
		current += inst.Weight
		if r < current {
			lb.counters[inst.ID].Add(1)
			return inst
		}
	}

	return instances[0]
}

// LeastConnectionsLoadBalancer selects instance with fewest active connections
type LeastConnectionsLoadBalancer struct {
	connections map[string]*atomic.Int64
	mu          sync.Mutex
}

func (lb *LeastConnectionsLoadBalancer) Select(instances []*ServiceInstance) *ServiceInstance {
	if len(instances) == 0 {
		return nil
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.connections == nil {
		lb.connections = make(map[string]*atomic.Int64)
	}

	var selected *ServiceInstance
	minConns := int64(math.MaxInt64)

	for _, inst := range instances {
		if lb.connections[inst.ID] == nil {
			lb.connections[inst.ID] = &atomic.Int64{}
		}
		conns := lb.connections[inst.ID].Load()
		if conns < minConns {
			minConns = conns
			selected = inst
		}
	}

	if selected != nil {
		lb.connections[selected.ID].Add(1)
	}

	return selected
}

// ReleaseConnection decrements connection count
func (lb *LeastConnectionsLoadBalancer) ReleaseConnection(instanceID string) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if c, ok := lb.connections[instanceID]; ok {
		c.Add(-1)
	}
}

// LatencyBasedLoadBalancer selects instance with lowest latency
type LatencyBasedLoadBalancer struct {
	latencies map[string]*atomic.Int64 // microseconds
	mu        sync.Mutex
}

func (lb *LatencyBasedLoadBalancer) Select(instances []*ServiceInstance) *ServiceInstance {
	if len(instances) == 0 {
		return nil
	}

	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.latencies == nil {
		lb.latencies = make(map[string]*atomic.Int64)
	}

	var selected *ServiceInstance
	minLatency := int64(math.MaxInt64)

	for _, inst := range instances {
		if lb.latencies[inst.ID] == nil {
			lb.latencies[inst.ID] = &atomic.Int64{}
		}
		lat := lb.latencies[inst.ID].Load()
		if lat < minLatency {
			minLatency = lat
			selected = inst
		}
	}

	return selected
}

// RecordLatency records latency for an instance
func (lb *LatencyBasedLoadBalancer) RecordLatency(instanceID string, latency time.Duration) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.latencies == nil {
		lb.latencies = make(map[string]*atomic.Int64)
	}
	if lb.latencies[instanceID] == nil {
		lb.latencies[instanceID] = &atomic.Int64{}
	}
	lb.latencies[instanceID].Store(int64(latency.Microseconds()))
}

// CircuitBreakerLoadBalancer wraps a load balancer with circuit breaker
type CircuitBreakerLoadBalancer struct {
	balancer    LoadBalancer
	breakers    map[string]*AtomicCircuitBreaker
	mu          sync.RWMutex
	fallback    LoadBalancer
}

// AtomicCircuitBreaker for load balancer
type AtomicCircuitBreaker struct {
	state         atomic.Int32 // 0=closed, 1=open, 2=half-open
	failures      atomic.Int32
	lastFailure   atomic.Int64
	maxFailures   int32
	timeoutNanos  int64
	halfOpenCalls atomic.Int32
}

func NewAtomicCircuitBreaker(maxFailures int, timeout time.Duration) *AtomicCircuitBreaker {
	return &AtomicCircuitBreaker{
		maxFailures:  int32(maxFailures),
		timeoutNanos: int64(timeout),
	}
}

func (cb *AtomicCircuitBreaker) Allow() bool {
	state := cb.state.Load()
	if state == 0 {
		return true
	}
	if state == 1 {
		lastFail := time.Unix(0, cb.lastFailure.Load())
		if time.Since(lastFail) > time.Duration(cb.timeoutNanos) {
			if cb.state.CompareAndSwap(1, 2) {
				cb.halfOpenCalls.Store(0)
				return true
			}
			state = cb.state.Load()
			if state == 2 {
				return cb.halfOpenCalls.Add(1) <= 1
			}
		}
		return false
	}
	return cb.halfOpenCalls.Add(1) <= 1
}

func (cb *AtomicCircuitBreaker) RecordSuccess() {
	if cb.state.Load() == 2 {
		cb.state.Store(0)
		cb.failures.Store(0)
	}
}

func (cb *AtomicCircuitBreaker) RecordFailure() {
	cb.failures.Add(1)
	cb.lastFailure.Store(time.Now().UnixNano())
	if cb.state.Load() == 2 {
		cb.state.Store(1)
		return
	}
	if cb.failures.Load() >= cb.maxFailures {
		cb.state.Store(1)
	}
}

func NewCircuitBreakerLoadBalancer(balancer LoadBalancer, maxFailures int, timeout time.Duration) *CircuitBreakerLoadBalancer {
	return &CircuitBreakerLoadBalancer{
		balancer: balancer,
		breakers: make(map[string]*AtomicCircuitBreaker),
	}
}

func (lb *CircuitBreakerLoadBalancer) Select(instances []*ServiceInstance) *ServiceInstance {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	// Filter healthy instances
	healthy := make([]*ServiceInstance, 0, len(instances))
	for _, inst := range instances {
		breaker := lb.getBreaker(inst.ID)
		if breaker.Allow() {
			healthy = append(healthy, inst)
		}
	}

	if len(healthy) == 0 {
		// All circuits open - try fallback or return any
		if lb.fallback != nil {
			return lb.fallback.Select(instances)
		}
		return instances[0] // Last resort
	}

	return lb.balancer.Select(healthy)
}

func (lb *CircuitBreakerLoadBalancer) getBreaker(instanceID string) *AtomicCircuitBreaker {
	if b, ok := lb.breakers[instanceID]; ok {
		return b
	}
	b := NewAtomicCircuitBreaker(5, 30*time.Second)
	lb.breakers[instanceID] = b
	return b
}

func (lb *CircuitBreakerLoadBalancer) RecordSuccess(instanceID string) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	if b, ok := lb.breakers[instanceID]; ok {
		b.RecordSuccess()
	}
}

func (lb *CircuitBreakerLoadBalancer) RecordFailure(instanceID string) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	if b, ok := lb.breakers[instanceID]; ok {
		b.RecordFailure()
	}
}

// ServiceMesh provides advanced traffic management
type ServiceMesh struct {
	registry     *ServiceRegistry
	balancer     LoadBalancer
	retryPolicy  RetryPolicy
	timeout      time.Duration
	circuitBreaker *CircuitBreakerLoadBalancer
}

// RetryPolicy defines retry behavior
type RetryPolicy struct {
	MaxRetries      int
	BaseDelay       time.Duration
	MaxDelay        time.Duration
	BackoffMultiplier float64
	RetryableErrors []error
}

// DefaultRetryPolicy returns a sensible default retry policy
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxRetries:        3,
		BaseDelay:         10 * time.Millisecond,
		MaxDelay:          1 * time.Second,
		BackoffMultiplier: 2.0,
	}
}

// NewServiceMesh creates a new service mesh
func NewServiceMesh(registry *ServiceRegistry, balancer LoadBalancer, retryPolicy RetryPolicy, timeout time.Duration) *ServiceMesh {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	cbBalancer := NewCircuitBreakerLoadBalancer(balancer, 5, 30*time.Second)

	return &ServiceMesh{
		registry:       registry,
		balancer:       balancer,
		retryPolicy:    retryPolicy,
		timeout:        timeout,
		circuitBreaker: cbBalancer,
	}
}

// Execute executes a request with load balancing, retries, and circuit breaking
func (sm *ServiceMesh) Execute(ctx context.Context, fn func(*ServiceInstance) error) error {
	instances, err := sm.registry.Discover(ctx)
	if err != nil {
		return err
	}

	if len(instances) == 0 {
		return fmt.Errorf("no healthy instances available")
	}

	var lastErr error
	for attempt := 0; attempt <= sm.retryPolicy.MaxRetries; attempt++ {
		instance := sm.circuitBreaker.Select(instances)
		if instance == nil {
			return fmt.Errorf("no healthy instances after circuit breaker filtering")
		}

		ctx, cancel := context.WithTimeout(ctx, sm.timeout)
		err = fn(instance)
		cancel()

		if err == nil {
			sm.circuitBreaker.RecordSuccess(instance.ID)
			return nil
		}

		lastErr = err
		sm.circuitBreaker.RecordFailure(instance.ID)

		// Check if error is retryable
		if !sm.isRetryable(err) {
			break
		}

		// Exponential backoff
		delay := time.Duration(float64(sm.retryPolicy.BaseDelay) * math.Pow(sm.retryPolicy.BackoffMultiplier, float64(attempt)))
		if delay > sm.retryPolicy.MaxDelay {
			delay = sm.retryPolicy.MaxDelay
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}

	return fmt.Errorf("all retries exhausted: %w", lastErr)
}

func (sm *ServiceMesh) isRetryable(err error) bool {
	for _, re := range sm.retryPolicy.RetryableErrors {
		if err == re {
			return true
		}
	}
	// Default: retry on timeout and network errors
	return false // Simplified
}

// Close closes the service mesh
func (sm *ServiceMesh) Close() error {
	return sm.registry.Close()
}
package health

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Checker defines the interface for health checks
type Checker interface {
	Name() string
	Check(ctx context.Context) error
}

// HealthStatus represents the health status of a component
type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"
	StatusUnhealthy HealthStatus = "unhealthy"
	StatusDegraded  HealthStatus = "degraded"
)

// ComponentHealth represents the health of a single component
type ComponentHealth struct {
	Name        string                 `json:"name"`
	Status      HealthStatus           `json:"status"`
	Message     string                 `json:"message,omitempty"`
	LatencyMs   int64                  `json:"latency_ms,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
}

// HealthResponse represents the overall health response
type HealthResponse struct {
	Status     HealthStatus        `json:"status"`
	Components []ComponentHealth   `json:"components"`
	Timestamp  time.Time           `json:"timestamp"`
	Version    string              `json:"version,omitempty"`
}

// CheckerFunc is a function that implements the Checker interface
type CheckerFunc func(ctx context.Context) error

func (f CheckerFunc) Name() string {
	return "anonymous"
}

// NamedCheckerFunc wraps a function with a name
type NamedCheckerFunc struct {
	name string
	fn   func(ctx context.Context) error
}

func (n NamedCheckerFunc) Name() string {
	return n.name
}

func (n NamedCheckerFunc) Check(ctx context.Context) error {
	return n.fn(ctx)
}

// NewNamedChecker creates a named checker
func NewNamedChecker(name string, fn func(ctx context.Context) error) Checker {
	return NamedCheckerFunc{name: name, fn: fn}
}

// CompositeChecker runs multiple checkers
type CompositeChecker struct {
	checkers []Checker
}

func NewCompositeChecker(checkers ...Checker) *CompositeChecker {
	return &CompositeChecker{checkers: checkers}
}

func (c *CompositeChecker) Add(checker Checker) {
	c.checkers = append(c.checkers, checker)
}

func (c *CompositeChecker) Name() string {
	return "composite"
}

func (c *CompositeChecker) Check(ctx context.Context) error {
	var wg sync.WaitGroup
	errCh := make(chan error, len(c.checkers))
	
	for _, checker := range c.checkers {
		wg.Add(1)
		go func(ch Checker) {
			defer wg.Done()
			if err := ch.Check(ctx); err != nil {
				errCh <- fmt.Errorf("%s: %w", ch.Name(), err)
			}
		}(checker)
	}
	
	wg.Wait()
	close(errCh)
	
	var errs []error
	for err := range errCh {
		errs = append(errs, err)
	}
	
	if len(errs) > 0 {
		return fmt.Errorf("multiple checks failed: %v", errs)
	}
	return nil
}

// Registry holds and manages health checkers
type Registry struct {
	mu       sync.RWMutex
	checkers map[string]Checker
	version  string
}

func NewRegistry(version string) *Registry {
	return &Registry{
		checkers: make(map[string]Checker),
		version:  version,
	}
}

func (r *Registry) Register(checker Checker) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.checkers[checker.Name()] = checker
}

func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.checkers, name)
}

func (r *Registry) CheckAll(ctx context.Context) HealthResponse {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	response := HealthResponse{
		Status:     StatusHealthy,
		Components: make([]ComponentHealth, 0, len(r.checkers)),
		Timestamp:  time.Now(),
		Version:    r.version,
	}
	
	var overallStatus HealthStatus = StatusHealthy
	
	for name, checker := range r.checkers {
		start := time.Now()
		err := checker.Check(ctx)
		latency := time.Since(start).Milliseconds()
		
		comp := ComponentHealth{
			Name:      name,
			LatencyMs: latency,
			Timestamp: time.Now(),
		}
		
		if err != nil {
			comp.Status = StatusUnhealthy
			comp.Message = err.Error()
			overallStatus = StatusUnhealthy
		} else {
			comp.Status = StatusHealthy
		}
		
		response.Components = append(response.Components, comp)
	}
	
	response.Status = overallStatus
	return response
}

// Built-in checkers

// NewPostgresChecker creates a PostgreSQL health checker
func NewPostgresChecker(pool *pgxpool.Pool) Checker {
	return NewNamedChecker("postgres", func(ctx context.Context) error {
		return pool.Ping(ctx)
	})
}

// NewRedisChecker creates a Redis health checker
func NewRedisChecker(client *redis.Client) Checker {
	return NewNamedChecker("redis", func(ctx context.Context) error {
		return client.Ping(ctx).Err()
	})
}

// NewDiskSpaceChecker creates a disk space checker
func NewDiskSpaceChecker(path string, minFreeBytes uint64) Checker {
	return NewNamedChecker("disk_space", func(ctx context.Context) error {
		// This is a simplified implementation
		// In production, use syscall.Statfs
		return nil
	})
}

// NewMemoryChecker creates a memory usage checker
func NewMemoryChecker(maxHeapMB uint64) Checker {
	return NewNamedChecker("memory", func(ctx context.Context) error {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		
		heapMB := m.Alloc / 1024 / 1024
		if heapMB > maxHeapMB {
			return fmt.Errorf("heap memory %d MB exceeds limit %d MB", heapMB, maxHeapMB)
		}
		return nil
	})
}

// NewGoroutineChecker creates a goroutine count checker
func NewGoroutineChecker(maxGoroutines int) Checker {
	return NewNamedChecker("goroutines", func(ctx context.Context) error {
		count := runtime.NumGoroutine()
		if count > maxGoroutines {
			return fmt.Errorf("goroutine count %d exceeds limit %d", count, maxGoroutines)
		}
		return nil
	})
}

// NewHTTPChecker creates an HTTP endpoint health checker
func NewHTTPChecker(name, url string, timeout time.Duration) Checker {
	return NewNamedChecker(name, func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		
		client := &http.Client{Timeout: timeout}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		
		if resp.StatusCode >= 400 {
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		return nil
	})
}

// NewTCPChecker creates a TCP connection health checker
func NewTCPChecker(name, address string, timeout time.Duration) Checker {
	return NewNamedChecker(name, func(ctx context.Context) error {
		dialer := &net.Dialer{Timeout: timeout}
		conn, err := dialer.DialContext(ctx, "tcp", address)
		if err != nil {
			return err
		}
		defer conn.Close()
		return nil
	})
}

// NewCustomChecker creates a custom checker with a function
func NewCustomChecker(name string, fn func(ctx context.Context) (map[string]interface{}, error)) Checker {
	return NewNamedChecker(name, func(ctx context.Context) error {
		_, err := fn(ctx)
		if err != nil {
			return err
		}
		return nil
	})
}

// HealthServer provides HTTP endpoints for health checks
type HealthServer struct {
	registry *Registry
	server   *http.Server
}

func NewHealthServer(registry *Registry, addr string) *HealthServer {
	mux := http.NewServeMux()
	
	hs := &HealthServer{
		registry: registry,
	}
	
	mux.HandleFunc("/health/live", hs.livenessHandler)
	mux.HandleFunc("/health/ready", hs.readinessHandler)
	mux.HandleFunc("/health", hs.healthHandler)
	
	hs.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}
	
	return hs
}

func (hs *HealthServer) livenessHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"alive"}`))
}

func (hs *HealthServer) readinessHandler(w http.ResponseWriter, r *http.Request) {
	response := hs.registry.CheckAll(r.Context())
	
	w.Header().Set("Content-Type", "application/json")
	if response.Status == StatusHealthy {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	
	json.NewEncoder(w).Encode(response)
}

func (hs *HealthServer) healthHandler(w http.ResponseWriter, r *http.Request) {
	response := hs.registry.CheckAll(r.Context())
	
	w.Header().Set("Content-Type", "application/json")
	if response.Status == StatusHealthy {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	json.NewEncoder(w).Encode(response)
}

func (hs *HealthServer) Start() error {
	return hs.server.ListenAndServe()
}

func (hs *HealthServer) Shutdown(ctx context.Context) error {
	return hs.server.Shutdown(ctx)
}

// HTTP handler for metrics endpoint
func MetricsHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// This would integrate with Prometheus
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("# Metrics endpoint\n"))
	}
}
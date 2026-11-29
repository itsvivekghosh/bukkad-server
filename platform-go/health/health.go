package health

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/bhukkad/platform-go/v2/database"
	"github.com/redis/go-redis/v9"
)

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
	Details     map[string]interface{} `json:"details,omitempty"`
	LastChecked time.Time              `json:"last_checked"`
	Latency     time.Duration          `json:"latency_ms"`
}

// HealthResponse represents the overall health response
type HealthResponse struct {
	Status     HealthStatus        `json:"status"`
	Timestamp  time.Time           `json:"timestamp"`
	Components []ComponentHealth   `json:"components"`
	Version    string              `json:"version,omitempty"`
	Uptime     time.Duration       `json:"uptime,omitempty"`
}

// HealthChecker defines the interface for health checks
type HealthChecker interface {
	Name() string
	Check(ctx context.Context) ComponentHealth
}

// Checker manages health checks for multiple components
type Checker struct {
	mu            sync.RWMutex
	checkers      map[string]HealthChecker
	startTime     time.Time
	version       string
	defaultTimeout time.Duration
}

// NewChecker creates a new health checker
func NewChecker(version string) *Checker {
	return &Checker{
		checkers:       make(map[string]HealthChecker),
		startTime:      time.Now(),
		version:        version,
		defaultTimeout: 5 * time.Second,
	}
}

// Register adds a health checker
func (c *Checker) Register(checker HealthChecker) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.checkers[checker.Name()] = checker
}

// Unregister removes a health checker
func (c *Checker) Unregister(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.checkers, name)
}

// Check runs all health checks
func (c *Checker) Check(ctx context.Context) HealthResponse {
	c.mu.RLock()
	checkers := make(map[string]HealthChecker, len(c.checkers))
	for k, v := range c.checkers {
		checkers[k] = v
	}
	c.mu.RUnlock()

	response := HealthResponse{
		Status:    StatusHealthy,
		Timestamp: time.Now(),
		Version:   c.version,
		Uptime:    time.Since(c.startTime),
	}

	// Run checks in parallel
	var wg sync.WaitGroup
	results := make(chan ComponentHealth, len(checkers))

	for name, checker := range checkers {
		wg.Add(1)
		go func(name string, checker HealthChecker) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(context.Background(), c.defaultTimeout)
			defer cancel()

			start := time.Now()
			health := checker.Check(ctx)
			health.Name = name
			health.Latency = time.Since(start)
			health.LastChecked = time.Now()
			results <- health
		}(name, checker)
	}

	wg.Wait()
	close(results)

	for health := range results {
		response.Components = append(response.Components, health)
		if health.Status == StatusUnhealthy {
			response.Status = StatusUnhealthy
		} else if health.Status == StatusDegraded && response.Status == StatusHealthy {
			response.Status = StatusDegraded
		}
	}

	return response
}

// GetOverallStatus returns the overall health status
func (c *Checker) GetOverallStatus(ctx context.Context) HealthStatus {
	response := c.Check(ctx)
	return response.Status
}

// DatabaseChecker checks database connectivity
type DatabaseChecker struct {
	name string
	db   *database.Pool
}

func NewDatabaseChecker(name string, db *database.Pool) *DatabaseChecker {
	return &DatabaseChecker{
		name: name,
		db:   db,
	}
}

func (c *DatabaseChecker) Name() string {
	return c.name
}

func (c *DatabaseChecker) Check(ctx context.Context) ComponentHealth {
	start := time.Now()
	err := c.db.HealthCheck(ctx)
	latency := time.Since(start)

	if err != nil {
		return ComponentHealth{
			Name:        c.name,
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Database health check failed: %v", err),
			Latency:     latency,
			LastChecked: time.Now(),
		}
	}

	return ComponentHealth{
		Name:        c.name,
		Status:      StatusHealthy,
		Message:     "Database connection healthy",
		Latency:     latency,
		LastChecked: time.Now(),
	}
}

// RedisChecker checks Redis connectivity
type RedisChecker struct {
	name  string
	client *redis.Client
}

func NewRedisChecker(name string, client *redis.Client) *RedisChecker {
	return &RedisChecker{
		name:  name,
		client: client,
	}
}

func (c *RedisChecker) Name() string {
	return c.name
}

func (c *RedisChecker) Check(ctx context.Context) ComponentHealth {
	start := time.Now()
	
	err := c.client.Ping(ctx)
	latency := time.Since(start)

	if err != nil {
		return ComponentHealth{
			Name:        c.name,
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Redis health check failed: %v", err),
			Latency:     latency,
			LastChecked: time.Now(),
		}
	}

	return ComponentHealth{
		Name:        c.name,
		Status:      StatusHealthy,
		Message:     "Redis connection healthy",
		Latency:     latency,
		LastChecked: time.Now(),
	}
}

// HTTPChecker checks an HTTP endpoint
type HTTPChecker struct {
	name   string
	url    string
	client *http.Client
}

func NewHTTPChecker(name, url string, timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{
		name: name,
		url:  url,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *HTTPChecker) Name() string {
	return c.name
}

func (c *HTTPChecker) Check(ctx context.Context) ComponentHealth {
	start := time.Now()
	
	req, err := http.NewRequestWithContext(ctx, "GET", c.url, nil)
	if err != nil {
		return ComponentHealth{
			Name:        c.name,
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("Failed to create request: %v", err),
			Latency:     time.Since(start),
			LastChecked: time.Now(),
		}
	}

	resp, err := http.DefaultClient.Do(req)
	latency := time.Since(start)

	if err != nil {
		return ComponentHealth{
			Name:        c.name,
			Status:      StatusUnhealthy,
			Message:     fmt.Sprintf("HTTP check failed: %v", err),
			Latency:     latency,
			LastChecked: time.Now(),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return ComponentHealth{
			Name:        c.name,
			Status:      StatusHealthy,
			Message:     fmt.Sprintf("HTTP %d OK", resp.StatusCode),
			Latency:     latency,
			LastChecked: time.Now(),
		}
	}

	return ComponentHealth{
		Name:        c.name,
		Status:      StatusDegraded,
		Message:     fmt.Sprintf("HTTP %d", resp.StatusCode),
		Latency:     latency,
		LastChecked: time.Now(),
	}
}

// CompositeChecker runs multiple checkers and aggregates results
type CompositeChecker struct {
	name     string
	checkers []HealthChecker
}

func NewCompositeChecker(name string, checkers ...HealthChecker) *CompositeChecker {
	return &CompositeChecker{
		name:     name,
		checkers: checkers,
	}
}

func (c *CompositeChecker) Name() string {
	return c.name
}

func (c *CompositeChecker) Check(ctx context.Context) ComponentHealth {
	var wg sync.WaitGroup
	results := make(chan ComponentHealth, len(c.checkers))

	for _, checker := range c.checkers {
		wg.Add(1)
		go func(checker HealthChecker) {
			defer wg.Done()
			health := checker.Check(ctx)
			results <- health
		}(checker)
	}

	wg.Wait()
	close(results)

	var statuses []HealthStatus
	for health := range results {
		statuses = append(statuses, health.Status)
	}

	overallStatus := StatusHealthy
	for _, status := range statuses {
		if status == StatusUnhealthy {
			overallStatus = StatusUnhealthy
			break
		} else if status == StatusDegraded && overallStatus == StatusHealthy {
			overallStatus = StatusDegraded
		}
	}

	return ComponentHealth{
		Name:        c.name,
		Status:      overallStatus,
		Message:     fmt.Sprintf("Composite check completed (%d checks)", len(statuses)),
		LastChecked: time.Now(),
	}
}
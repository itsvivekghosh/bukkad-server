package metrics

import (
	"sync"
	"time"
)

// Metric represents a metric data point.
type Metric struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Labels    map[string]string `json:"labels,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	Type      string            `json:"type"` // counter, gauge, histogram
}

// Collector collects metrics.
type Collector interface {
	Record(name string, value float64, labels map[string]string)
	Counter(name string, labels map[string]string) Counter
	Gauge(name string, labels map[string]string) Gauge
	Histogram(name string, labels map[string]string, buckets []float64) Histogram
}

// Counter is a cumulative metric.
type Counter interface {
	Inc(value float64)
	Add(value float64)
}

// Gauge is a metric that can go up and down.
type Gauge interface {
	Set(value float64)
	Inc(value float64)
	Dec(value float64)
}

// Histogram is a metric that samples values.
type Histogram interface {
	Observe(value float64)
}

// Registry is a metrics registry.
type Registry struct {
	metrics map[string]Metric
	mu      sync.RWMutex
}

// NewRegistry creates a new metrics registry.
func NewRegistry() *Registry {
	return &Registry{
		metrics: make(map[string]Metric),
	}
}

// Record records a metric value.
func (r *Registry) Record(name string, value float64, labels map[string]string) {
	r.mu.Lock()
	r.metrics[name] = Metric{
		Name:      name,
		Value:     value,
		Labels:    labels,
		Timestamp: time.Now(),
		Type:      "gauge",
	}
	r.mu.Unlock()
}

// Counter creates or returns a counter metric.
func (r *Registry) Counter(name string, labels map[string]string) Counter {
	return &registryCounter{registry: r, name: name, labels: labels}
}

// Gauge creates or returns a gauge metric.
func (r *Registry) Gauge(name string, labels map[string]string) Gauge {
	return &registryGauge{registry: r, name: name, labels: labels}
}

// Histogram creates or returns a histogram metric.
func (r *Registry) Histogram(name string, labels map[string]string, buckets []float64) Histogram {
	return &registryHistogram{registry: r, name: name, labels: labels, buckets: buckets}
}

// registryCounter implements Counter.
type registryCounter struct {
	registry *Registry
	name     string
	labels   map[string]string
	value    float64
	mu       sync.Mutex
}

func (c *registryCounter) Inc(value float64) {
	c.mu.Lock()
	c.value += value
	c.mu.Unlock()
	c.registry.Record(c.name, c.value, c.labels)
}

func (c *registryCounter) Add(value float64) {
	c.mu.Lock()
	c.value += value
	c.mu.Unlock()
	c.registry.Record(c.name, c.value, c.labels)
}

// registryGauge implements Gauge.
type registryGauge struct {
	registry *Registry
	name     string
	labels   map[string]string
	value    float64
	mu       sync.Mutex
}

func (c *registryGauge) Set(value float64) {
	c.mu.Lock()
	c.value = value
	c.mu.Unlock()
	c.registry.Record(c.name, c.value, c.labels)
}

func (c *registryGauge) Inc(value float64) {
	c.mu.Lock()
	c.value += value
	c.mu.Unlock()
	c.registry.Record(c.name, c.value, c.labels)
}

func (c *registryGauge) Dec(value float64) {
	c.mu.Lock()
	c.value -= value
	c.mu.Unlock()
	c.registry.Record(c.name, c.value, c.labels)
}

// registryHistogram implements Histogram.
type registryHistogram struct {
	registry *Registry
	name     string
	labels   map[string]string
	buckets  []float64
	mu       sync.Mutex
	count    int64
	sum      float64
}

func (c *registryHistogram) Observe(value float64) {
	c.mu.Lock()
	c.count++
	c.sum += value
	c.mu.Unlock()
	c.registry.Record(c.name, c.sum, c.labels)
}
package metrics

import (
	"strings"
	"sync"
	"time"
)

// SLOConfig defines a service-level objective for one (service, endpoint) pair.
type SLOConfig struct {
	Service  string
	Endpoint string
	// Target is the required success ratio, e.g. 0.999 for 99.9%.
	Target float64
	// Window is retained for reporting; counters here are cumulative since start.
	Window time.Duration
}

type sloCounters struct {
	total  int64
	errors int64
}

// SLOTracker keeps lightweight in-process SLO counters and error-budget math.
// It complements Prometheus recording (see RecordToPrometheus usage in services):
// counters here drive budget/alert decisions without a metrics backend query.
type SLOTracker struct {
	mu       sync.Mutex
	configs  map[string]SLOConfig
	counters map[string]*sloCounters
}

func NewSLOTracker(configs ...SLOConfig) *SLOTracker {
	t := &SLOTracker{
		configs:  make(map[string]SLOConfig),
		counters: make(map[string]*sloCounters),
	}
	for _, c := range configs {
		t.configs[c.key()] = c
	}
	return t
}

func (c SLOConfig) key() string { return c.Service + ":" + c.Endpoint }

// RecordRequest records one request outcome for (service, endpoint).
func (t *SLOTracker) RecordRequest(service, endpoint string, latency time.Duration, failed bool) {
	_ = latency // latency SLOs are handled by histogram metrics; this tracker is error-budget focused.
	key := service + ":" + endpoint
	t.mu.Lock()
	defer t.mu.Unlock()
	ctr := t.counters[key]
	if ctr == nil {
		ctr = &sloCounters{}
		t.counters[key] = ctr
	}
	ctr.total++
	if failed {
		ctr.errors++
	}
}

// ErrorRate returns the observed error ratio for a pair (0 when no data).
func (t *SLOTracker) ErrorRate(service, endpoint string) float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	ctr := t.counters[service+":"+endpoint]
	if ctr == nil || ctr.total == 0 {
		return 0
	}
	return float64(ctr.errors) / float64(ctr.total)
}

// ErrorBudgetRemaining returns the fraction of the allowed error budget
// remaining in [0,1] (1 = untouched, 0 = exhausted). Returns 1 when the
// pair has no SLO config (unbounded) or no traffic yet.
func (t *SLOTracker) ErrorBudgetRemaining(service, endpoint string) float64 {
	key := service + ":" + endpoint
	t.mu.Lock()
	defer t.mu.Unlock()
	cfg, ok := t.configs[key]
	if !ok {
		cfg, ok = t.configs[service+":*"] // wildcard fallback
	}
	if !ok || cfg.Target <= 0 || cfg.Target >= 1 {
		return 1
	}
	ctr := t.counters[key]
	if ctr == nil || ctr.total == 0 {
		return 1
	}
	allowed := (1 - cfg.Target) * float64(ctr.total)
	if allowed <= 0 {
		return 1
	}
	remaining := 1 - float64(ctr.errors)/allowed
	if remaining < 0 {
		return 0
	}
	return remaining
}

// Snapshot returns per-pair counters and budgets for reporting endpoints.
func (t *SLOTracker) Snapshot() map[string]map[string]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make(map[string]map[string]interface{}, len(t.counters))
	for key, ctr := range t.counters {
		entry := map[string]interface{}{
			"total_requests": ctr.total,
			"total_errors":   ctr.errors,
		}
		cfg, ok := t.configs[key]
		if !ok {
			svc := strings.SplitN(key, ":", 2)[0]
			cfg, ok = t.configs[svc+":*"] // wildcard fallback
		}
		if ok {
			entry["target"] = cfg.Target
			// Compute budget inline (avoid re-locking via ErrorBudgetRemaining).
			if cfg.Target > 0 && cfg.Target < 1 && ctr.total > 0 {
				allowed := (1 - cfg.Target) * float64(ctr.total)
				remaining := 1 - float64(ctr.errors)/allowed
				if remaining < 0 {
					remaining = 0
				}
				entry["error_budget_remaining"] = remaining
			}
		}
		out[key] = entry
	}
	return out
}

// BudgetExhausted reports whether the error budget for a pair is used up.
func (t *SLOTracker) BudgetExhausted(service, endpoint string) bool {
	return t.ErrorBudgetRemaining(service, endpoint) <= 0
}

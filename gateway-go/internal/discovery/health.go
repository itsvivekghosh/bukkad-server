package discovery

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// ActiveCheckerConfig configures periodic active health probes.
type ActiveCheckerConfig struct {
	Interval           time.Duration
	Path               string
	Timeout            time.Duration
	UnhealthyThreshold int
	HealthyThreshold   int
}

// ActiveChecker periodically probes every discovered service and toggles its
// Healthy flag. A node is ejected after UnhealthyThreshold consecutive
// failures and restored after HealthyThreshold consecutive successes.
type ActiveChecker struct {
	sd     *ServiceDiscovery
	cfg    ActiveCheckerConfig
	client *http.Client
	stop   chan struct{}
	once   sync.Once
	wg     sync.WaitGroup

	mu        sync.Mutex
	failures  map[string]int
	successes map[string]int
}

// NewActiveChecker creates a health checker. Call Start to begin probing.
func NewActiveChecker(sd *ServiceDiscovery, cfg ActiveCheckerConfig) *ActiveChecker {
	if cfg.Interval <= 0 {
		cfg.Interval = 10 * time.Second
	}
	if cfg.Path == "" {
		cfg.Path = "/health"
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 2 * time.Second
	}
	if cfg.UnhealthyThreshold <= 0 {
		cfg.UnhealthyThreshold = 3
	}
	if cfg.HealthyThreshold <= 0 {
		cfg.HealthyThreshold = 1
	}
	return &ActiveChecker{
		sd:        sd,
		cfg:       cfg,
		client:    &http.Client{Timeout: cfg.Timeout},
		stop:      make(chan struct{}),
		failures:  make(map[string]int),
		successes: make(map[string]int),
	}
}

// Start launches the background probe loop. Safe to call once.
func (a *ActiveChecker) Start() {
	a.wg.Add(1)
	go a.loop()
}

// Stop terminates the probe loop and waits for it to exit.
func (a *ActiveChecker) Stop() {
	a.once.Do(func() { close(a.stop) })
	a.wg.Wait()
}

func (a *ActiveChecker) loop() {
	defer a.wg.Done()
	ticker := time.NewTicker(a.cfg.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-a.stop:
			return
		case <-ticker.C:
			a.CheckOnce(context.Background())
		}
	}
}

// CheckOnce probes every registered service once and updates health state.
func (a *ActiveChecker) CheckOnce(ctx context.Context) {
	for _, svc := range a.sd.GetAllServices() {
		key := svc.Name + ":" + svc.ID
		ok := a.probe(ctx, svc)
		a.record(key, ok)
	}
}

// probe performs a single HTTP health request against svc.
func (a *ActiveChecker) probe(ctx context.Context, svc *Service) bool {
	address := net.JoinHostPort(svc.Address, strconv.Itoa(svc.Port))
	url := "http://" + address + a.cfg.Path
	reqCtx, cancel := context.WithTimeout(ctx, a.cfg.Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

// record folds a probe result into the consecutive counters and applies the
// ejection / recovery decision.
func (a *ActiveChecker) record(key string, ok bool) {
	a.mu.Lock()
	if ok {
		a.successes[key]++
		a.failures[key] = 0
	} else {
		a.failures[key]++
		a.successes[key] = 0
	}
	failures := a.failures[key]
	successes := a.successes[key]
	a.mu.Unlock()

	healthy, eject := EvaluateHealth(failures, successes, a.cfg.UnhealthyThreshold, a.cfg.HealthyThreshold)
	switch {
	case eject:
		a.sd.setServiceHealth(key, false)
	case healthy:
		a.sd.setServiceHealth(key, true)
	}
}

// setServiceHealth updates the Healthy flag for a service identified by
// "name:id".
func (sd *ServiceDiscovery) setServiceHealth(key string, healthy bool) {
	sd.mu.Lock()
	defer sd.mu.Unlock()
	if svc, ok := sd.services[key]; ok {
		svc.Healthy = healthy
		svc.LastCheck = time.Now()
	}
}

// EvaluateHealth is the pure ejection/recovery decision used by ActiveChecker.
//
// It returns (healthy, eject):
//   - eject=true  -> the node has crossed the unhealthy threshold and must be
//     removed from rotation.
//   - healthy=true -> the node has crossed the healthy threshold and should be
//     restored.
//   - (false,false) -> no state change is warranted yet.
func EvaluateHealth(consecutiveFailures, consecutiveSuccesses, unhealthyThreshold, healthyThreshold int) (healthy bool, eject bool) {
	if unhealthyThreshold > 0 && consecutiveFailures >= unhealthyThreshold {
		return false, true
	}
	if healthyThreshold <= 0 || consecutiveSuccesses >= healthyThreshold {
		return true, false
	}
	return false, false
}
package service

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/bhukkad/gateway/internal/repository"
	platformhttp "github.com/bhukkad/platform/http"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type GatewayService struct {
	repo            repository.GatewayRepositoryInterface
	mu              sync.RWMutex
	proxies         map[string]*httputil.ReverseProxy
	healthCheckMu   sync.RWMutex
	healthCheckDone map[string]chan struct{}
	httpClient      *http.Client
	healthCheckWg   sync.WaitGroup
}

func NewGatewayService(repo repository.GatewayRepositoryInterface, opts ...GatewayServiceOption) *GatewayService {
	svc := &GatewayService{
		repo:            repo,
		proxies:         make(map[string]*httputil.ReverseProxy),
		healthCheckDone: make(map[string]chan struct{}),
		httpClient: platformhttp.GetHTTPClient(),
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

type GatewayServiceOption func(*GatewayService)

func WithHTTPClient(client *http.Client) GatewayServiceOption {
	return func(s *GatewayService) {
		s.httpClient = client
	}
}

func (s *GatewayService) RegisterService(ctx context.Context, name, urlStr, healthPath string, metadata map[string]string) (*models.ServiceInfo, error) {
	if name == "" || urlStr == "" {
		return nil, errors.New("name and url are required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	service := &models.Service{
		ID:           uuid.New(),
		Name:         name,
		URL:          urlStr,
		HealthPath:   healthPath,
		Metadata:     metadata,
		Status:       "healthy",
		RegisteredAt: time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.CreateService(ctx, service); err != nil {
		return nil, err
	}

	// Start health check for this service
	s.startHealthCheck(service)

	return toServiceInfo(service), nil
}

func (s *GatewayService) ListServices(ctx context.Context) ([]*models.ServiceInfo, error) {
	services, err := s.repo.ListServices(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*models.ServiceInfo, len(services))
	for i, svc := range services {
		result[i] = toServiceInfo(svc)
	}
	return result, nil
}

func (s *GatewayService) GetService(ctx context.Context, name string) (*models.ServiceInfo, error) {
	service, err := s.repo.GetServiceByName(ctx, name)
	if err != nil {
		return nil, err
	}
	return toServiceInfo(service), nil
}

func (s *GatewayService) DeregisterService(ctx context.Context, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Stop health check
	s.stopHealthCheck(name)

	// Remove proxy
	delete(s.proxies, name)

	return s.repo.DeleteService(ctx, name)
}

func (s *GatewayService) CreateRoute(ctx context.Context, req *models.RouteRequest) (*models.RouteInfo, error) {
	if req.ServiceName == "" || req.Path == "" || req.TargetURL == "" {
		return nil, errors.New("service_name, path, and target_url are required")
	}

	service, err := s.repo.GetServiceByName(ctx, req.ServiceName)
	if err != nil {
		return nil, errors.New("service not found")
	}

	route := &models.Route{
		ID:        uuid.New(),
		ServiceID: service.ID,
		Path:      req.Path,
		Method:    req.Method,
		TargetURL: req.TargetURL,
		Timeout:   req.Timeout,
		Retries:   req.Retries,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.CreateRoute(ctx, route); err != nil {
		return nil, err
	}
	return toRouteInfo(route), nil
}

func (s *GatewayService) ListRoutes(ctx context.Context) ([]*models.RouteInfo, error) {
	routes, err := s.repo.ListRoutes(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]*models.RouteInfo, len(routes))
	for i, r := range routes {
		result[i] = toRouteInfo(r)
	}
	return result, nil
}

func (s *GatewayService) GetRoute(ctx context.Context, id string) (*models.RouteInfo, error) {
	route, err := s.repo.GetRoute(ctx, id)
	if err != nil {
		return nil, err
	}
	return toRouteInfo(route), nil
}

func (s *GatewayService) UpdateRoute(ctx context.Context, id string, req *models.RouteRequest) (*models.RouteInfo, error) {
	route, err := s.repo.GetRoute(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Path != "" {
		route.Path = req.Path
	}
	if req.Method != "" {
		route.Method = req.Method
	}
	if req.TargetURL != "" {
		route.TargetURL = req.TargetURL
	}
	if req.Timeout > 0 {
		route.Timeout = req.Timeout
	}
	if req.Retries > 0 {
		route.Retries = req.Retries
	}
	route.UpdatedAt = time.Now()

	if err := s.repo.UpdateRoute(ctx, route); err != nil {
		return nil, err
	}
	return toRouteInfo(route), nil
}

func (s *GatewayService) DeleteRoute(ctx context.Context, id string) error {
	return s.repo.DeleteRoute(ctx, id)
}

func (s *GatewayService) GetServiceHealth(ctx context.Context, name string) (*models.HealthInfo, error) {
	service, err := s.repo.GetServiceByName(ctx, name)
	if err != nil {
		return nil, err
	}

	return &models.HealthInfo{
		ServiceName: name,
		Status:      service.Status,
		LastCheck:   time.Now(),
	}, nil
}

func (s *GatewayService) ProxyRequest(c *fiber.Ctx) error {
	serviceName := c.Params("service")
	if serviceName == "" {
		return c.Status(400).JSON(fiber.Map{"error": "service name required"})
	}

	// Get service info
	serviceInfo, err := s.GetService(c.Context(), serviceName)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "service not found"})
	}

	// Get or create proxy for this service
	proxy := s.getOrCreateProxy(serviceName, serviceInfo.URL)
	if proxy == nil {
		return c.Status(503).JSON(fiber.Map{"error": "service unavailable"})
	}

	// Build target URL
	targetURL := serviceInfo.URL
	path := c.Params("*")
	if path == "" {
		path = "/"
	}
	targetURL = strings.TrimRight(targetURL, "/") + path

	// Create a new HTTP request using standard library
	var bodyReader *bytes.Reader
	if len(c.Request().Body()) > 0 {
		bodyReader = bytes.NewReader(c.Request().Body())
	}
	req, err := http.NewRequestWithContext(c.Context(), string(c.Request().Header.Method()), targetURL, bodyReader)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create request"})
	}

	// Copy headers
	c.Request().Header.VisitAll(func(key, value []byte) {
		keyStr := string(key)
		// Skip hop-by-hop headers
		if keyStr == "Connection" || keyStr == "Proxy-Connection" || keyStr == "Keep-Alive" ||
			keyStr == "Transfer-Encoding" || keyStr == "Upgrade" || keyStr == "Host" {
			return
		}
		req.Header.Set(keyStr, string(value))
	})

	// Add forwarding headers
	req.Header.Set("X-Forwarded-For", c.IP())
	req.Header.Set("X-Forwarded-Host", c.Hostname())
	req.Header.Set("X-Forwarded-Proto", c.Protocol())

	// Forward auth headers
	if auth := c.Get("Authorization"); auth != "" {
		req.Header.Set("Authorization", auth)
	}
	if tenantID := c.Get("X-Tenant-ID"); tenantID != "" {
		req.Header.Set("X-Tenant-ID", tenantID)
	}
	if userID := c.Get("X-User-ID"); userID != "" {
		req.Header.Set("X-User-ID", userID)
	}

	// Execute proxy request
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "bad gateway"})
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Response().Header.Add(key, value)
		}
	}

	// Copy response body
	c.Response().SetStatusCode(resp.StatusCode)
	body := make([]byte, 0)
	buf := make([]byte, 4096)
	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			body = append(body, buf[:n]...)
		}
		if err != nil {
			break
		}
	}
	c.Response().SetBody(body)

	return nil
}

func (s *GatewayService) getOrCreateProxy(serviceName, targetURL string) *httputil.ReverseProxy {
	s.mu.RLock()
	proxy, exists := s.proxies[serviceName]
	s.mu.RUnlock()

	if exists {
		return proxy
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check
	if proxy, exists = s.proxies[serviceName]; exists {
		return proxy
	}

	target, err := url.Parse(targetURL)
	if err != nil {
		return nil
	}

	proxy = httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		// Log error but don't expose internals
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error": "bad gateway"}`))
	}

	s.proxies[serviceName] = proxy
	return proxy
}

// StartHealthChecks starts periodic health checks for every registered
// service. Existing rows loaded from the database don't get a health check
// goroutine just by being registered, so their status would stay stale
// (e.g. "unhealthy" after a restart) even when the service is up.
func (s *GatewayService) StartHealthChecks(ctx context.Context) error {
	services, err := s.repo.ListServices(ctx)
	if err != nil {
		return err
	}
	for i := range services {
		s.startHealthCheck(services[i])
	}
	return nil
}

func (s *GatewayService) startHealthCheck(service *models.Service) {
	if service.HealthPath == "" {
		return
	}

	s.healthCheckMu.Lock()
	if _, exists := s.healthCheckDone[service.Name]; exists {
		s.healthCheckMu.Unlock()
		return
	}
	done := make(chan struct{})
	s.healthCheckDone[service.Name] = done
	s.healthCheckMu.Unlock()

	s.healthCheckWg.Add(1)
	go func() {
		defer s.healthCheckWg.Done()

		// Initial health check
		s.checkServiceHealth(service.Name, service.URL, service.HealthPath)

		// Periodic health checks
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				select {
				case <-done:
					return
				default:
					s.checkServiceHealth(service.Name, service.URL, service.HealthPath)
				}
			}
		}
	}()
}

func (s *GatewayService) stopHealthCheck(serviceName string) {
	s.healthCheckMu.Lock()
	defer s.healthCheckMu.Unlock()

	if done, exists := s.healthCheckDone[serviceName]; exists {
		close(done)
		delete(s.healthCheckDone, serviceName)
	}
}

func (s *GatewayService) checkServiceHealth(name, baseURL, healthPath string) {
	if s.httpClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	healthURL := strings.TrimRight(baseURL, "/") + healthPath
	req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
	if err != nil {
		s.updateServiceStatus(name, "unhealthy")
		return
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		s.updateServiceStatus(name, "unhealthy")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		s.updateServiceStatus(name, "healthy")
	} else {
		s.updateServiceStatus(name, "degraded")
	}
}

func (s *GatewayService) updateServiceStatus(name, status string) {
	ctx := context.Background()
	service, err := s.repo.GetServiceByName(ctx, name)
	if err != nil {
		return
	}

	if service.Status == status {
		return
	}

	service.Status = status
	service.UpdatedAt = time.Now()
	_ = s.repo.UpdateService(ctx, service)
}

func toServiceInfo(s *models.Service) *models.ServiceInfo {
	return &models.ServiceInfo{
		ID:           s.ID.String(),
		Name:         s.Name,
		URL:          s.URL,
		HealthPath:   s.HealthPath,
		Metadata:     s.Metadata,
		Status:       s.Status,
		RegisteredAt: s.RegisteredAt.Format(time.RFC3339),
		UpdatedAt:    s.UpdatedAt.Format(time.RFC3339),
	}
}

func toRouteInfo(r *models.Route) *models.RouteInfo {
	return &models.RouteInfo{
		ID:        r.ID.String(),
		ServiceID: r.ServiceID.String(),
		Path:      r.Path,
		Method:    r.Method,
		TargetURL: r.TargetURL,
		Timeout:   r.Timeout,
		Retries:   r.Retries,
		CreatedAt: r.CreatedAt.Format(time.RFC3339),
		UpdatedAt: r.UpdatedAt.Format(time.RFC3339),
	}
}

// Close releases the HTTP client back to the platform pool.
func (s *GatewayService) Close() error {
	// Stop all health checks first to avoid using nil httpClient
	s.healthCheckMu.Lock()
	for name, done := range s.healthCheckDone {
		close(done)
		delete(s.healthCheckDone, name)
	}
	s.healthCheckMu.Unlock()

	// Wait for all health check goroutines to complete
	s.healthCheckWg.Wait()

	if s.httpClient != nil {
		platformhttp.PutHTTPClient(s.httpClient)
		s.httpClient = nil
	}
	return nil
}
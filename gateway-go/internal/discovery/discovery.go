package discovery

import (
	"context"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// Config holds service discovery configuration
type Config struct {
	Enabled         bool
	Registry        string // "consul", "etcd", "static"
	Addresses       []string
	RefreshInterval time.Duration
}

// Service represents a discovered service
type Service struct {
	Name      string
	ID        string
	Address   string
	Port      int
	Tags      []string
	Metadata  map[string]string
	Healthy   bool
	LastCheck time.Time
}

// ServiceDiscovery manages service discovery
type ServiceDiscovery struct {
	config    Config
	services  map[string]*Service
	mu        sync.RWMutex
	stopChan  chan struct{}
}

// New creates a new service discovery
func New(config Config) *ServiceDiscovery {
	sd := &ServiceDiscovery{
		config:   config,
		services: make(map[string]*Service),
		stopChan: make(chan struct{}),
	}

	if config.Enabled {
		go sd.refreshLoop()
	}

	return sd
}

// RegisterService registers a service
func (sd *ServiceDiscovery) RegisterService(service *Service) {
	sd.mu.Lock()
	defer sd.mu.Unlock()

	key := sd.getServiceKey(service.Name, service.ID)
	sd.services[key] = service
	sd.services[key].LastCheck = time.Now()
	sd.services[key].Healthy = true

	log.Info().
		Str("service", service.Name).
		Str("id", service.ID).
		Str("address", service.Address).
		Int("port", service.Port).
		Msg("Service registered")
}

// DeregisterService deregisters a service
func (sd *ServiceDiscovery) DeregisterService(name, id string) {
	sd.mu.Lock()
	defer sd.mu.Unlock()

	key := sd.getServiceKey(name, id)
	delete(sd.services, key)

	log.Info().
		Str("service", name).
		Str("id", id).
		Msg("Service deregistered")
}

// GetService gets a service by name
func (sd *ServiceDiscovery) GetService(name, id string) (*Service, error) {
	sd.mu.RLock()
	defer sd.mu.RUnlock()

	key := sd.getServiceKey(name, id)
	service, exists := sd.services[key]
	if !exists {
		return nil, nil
	}
	return service, nil
}

// GetAllServices returns all registered services
func (sd *ServiceDiscovery) GetAllServices() []*Service {
	sd.mu.RLock()
	defer sd.mu.RUnlock()

	services := make([]*Service, 0, len(sd.services))
	for _, service := range sd.services {
		services = append(services, service)
	}
	return services
}

// GetServicesByName returns all services with a given name
func (sd *ServiceDiscovery) GetServicesByName(name string) []*Service {
	sd.mu.RLock()
	defer sd.mu.RUnlock()

	var services []*Service
	for _, service := range sd.services {
		if service.Name == name {
			services = append(services, service)
		}
	}
	return services
}

// GetHealthyServices returns all healthy services with a given name
func (sd *ServiceDiscovery) GetHealthyServices(name string) []*Service {
	sd.mu.RLock()
	defer sd.mu.RUnlock()

	var services []*Service
	for _, service := range sd.services {
		if service.Name == name && service.Healthy {
			services = append(services, service)
		}
	}
	return services
}

// Refresh triggers a service discovery refresh
func (sd *ServiceDiscovery) Refresh() error {
	// In a real implementation, this would query Consul, etcd, etc.
	// For now, we just log the refresh
	log.Info().Msg("Service discovery refresh triggered")
	return nil
}

// refreshLoop periodically refreshes service discovery
func (sd *ServiceDiscovery) refreshLoop() {
	if !sd.config.Enabled {
		return
	}

	ticker := time.NewTicker(sd.config.RefreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-sd.stopChan:
			return
		case <-ticker.C:
			if err := sd.Refresh(); err != nil {
				log.Error().Err(err).Msg("Service discovery refresh failed")
			}
		}
	}
}

// Stop stops the service discovery
func (sd *ServiceDiscovery) Stop() {
	close(sd.stopChan)
}

// getServiceKey generates a unique key for a service
func (sd *ServiceDiscovery) getServiceKey(name, id string) string {
	return name + ":" + id
}

// HealthCheck checks the health of a service
func (sd *ServiceDiscovery) HealthCheck(ctx context.Context, name, id string) error {
	sd.mu.RLock()
	defer sd.mu.RUnlock()

	key := sd.getServiceKey(name, id)
	service, exists := sd.services[key]
	if !exists {
		return nil // Service not found, not an error
	}

	// In a real implementation, this would do an actual health check
	// For now, we just update the last check time
	service.LastCheck = time.Now()
	service.Healthy = true

	return nil
}
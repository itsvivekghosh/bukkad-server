package service

import (
	"context"
	"sync"
	"time"
)

// DeploymentStatus represents a deployment's status.
type DeploymentStatus string

const (
	DeploymentPending    DeploymentStatus = "PENDING"
	DeploymentInProgress DeploymentStatus = "IN_PROGRESS"
	DeploymentSucceeded  DeploymentStatus = "SUCCEEDED"
	DeploymentFailed     DeploymentStatus = "FAILED"
)

// Deployment represents a deployment record.
type Deployment struct {
	ID        string
	Service   string
	Version   string
	Status    DeploymentStatus
	CreatedAt time.Time
	UpdatedAt time.Time
}

// DeploymentCoordinator coordinates deployments across services.
type DeploymentCoordinator struct {
	mu          sync.RWMutex
	deployments map[string]*Deployment
}

// NewDeploymentCoordinator creates a new DeploymentCoordinator.
func NewDeploymentCoordinator() *DeploymentCoordinator {
	return &DeploymentCoordinator{deployments: make(map[string]*Deployment)}
}

// Create registers a new deployment.
func (c *DeploymentCoordinator) Create(ctx context.Context, service, version string) *Deployment {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := &Deployment{
		ID:        service + "-" + version,
		Service:   service,
		Version:   version,
		Status:    DeploymentPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	c.deployments[d.ID] = d
	return d
}

// UpdateStatus updates a deployment's status.
func (c *DeploymentCoordinator) UpdateStatus(ctx context.Context, id string, status DeploymentStatus) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	d, ok := c.deployments[id]
	if !ok {
		return &DeploymentError{msg: "deployment not found"}
	}
	d.Status = status
	d.UpdatedAt = time.Now()
	return nil
}

// Get returns a deployment by ID.
func (c *DeploymentCoordinator) Get(ctx context.Context, id string) (*Deployment, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	d, ok := c.deployments[id]
	return d, ok
}

// List returns all deployments.
func (c *DeploymentCoordinator) List(ctx context.Context) []*Deployment {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]*Deployment, 0, len(c.deployments))
	for _, d := range c.deployments {
		out = append(out, d)
	}
	return out
}

// DeploymentError is a deployment error.
type DeploymentError struct{ msg string }

func (e *DeploymentError) Error() string { return e.msg }

// AdminAwsService provides AWS-related admin operations (stub for local dev).
type AdminAwsService struct {
	region string
}

// NewAdminAwsService creates an AdminAwsService.
func NewAdminAwsService(region string) *AdminAwsService {
	if region == "" {
		region = "us-east-1"
	}
	return &AdminAwsService{region: region}
}

// Region returns the configured region.
func (s *AdminAwsService) Region() string { return s.region }

// DeployVersion records a deployment (stub; real impl would call ECS/Lambda).
func (s *AdminAwsService) DeployVersion(ctx context.Context, coordinator *DeploymentCoordinator, service, version string) (*Deployment, error) {
	d := coordinator.Create(ctx, service, version)
	if err := coordinator.UpdateStatus(ctx, d.ID, DeploymentSucceeded); err != nil {
		return nil, err
	}
	result, _ := coordinator.Get(ctx, d.ID)
	return result, nil
}
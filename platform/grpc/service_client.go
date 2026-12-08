package grpc

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/grpc/client"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
)

// ServiceClientFactory creates and manages gRPC clients for inter-service communication
type ServiceClientFactory struct {
	mu       sync.RWMutex
	clients  map[string]*grpc.ClientConn
	pools    map[string]*client.ClientPool
	config   *config.GRPCClientConfig
	dialOpts []grpc.DialOption
}

// GRPCClientConfig holds configuration for gRPC clients
type GRPCClientConfig struct {
	Services      map[string]ServiceEndpointConfig `yaml:"services"`
	DefaultDialOptions []grpc.DialOption           `yaml:"-"`
}

// ServiceEndpointConfig holds configuration for a service endpoint
type ServiceEndpointConfig struct {
	Target           string        `yaml:"target"`
	MaxConns         int           `yaml:"max_conns"`
	MinConns         int           `yaml:"min_conns"`
	HealthCheckInterval time.Duration `yaml:"health_check_interval"`
	IdleTimeout      time.Duration `yaml:"idle_timeout"`
	UsePool          bool          `yaml:"use_pool"`
}

// NewServiceClientFactory creates a new service client factory
func NewServiceClientFactory(cfg *config.GRPCClientConfig) (*ServiceClientFactory, error) {
	defaultOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(1024 * 1024 * 10),
			grpc.MaxCallSendMsgSize(1024 * 1024 * 10),
		),
	}

	if cfg == nil {
		cfg = &config.GRPCClientConfig{}
	}

	f := &ServiceClientFactory{
		clients: make(map[string]*grpc.ClientConn),
		pools:   make(map[string]*client.ClientPool),
		config:  cfg,
		dialOpts: append(defaultOpts, cfg.DefaultDialOptions...),
	}

	// Initialize service clients from config
	for name, svcCfg := range cfg.Services {
		if err := f.initializeService(name, svcCfg); err != nil {
			return nil, fmt.Errorf("failed to initialize service %s: %w", name, err)
		}
	}

	return f, nil
}

// initializeService initializes a gRPC client for a service
func (f *ServiceClientFactory) initializeService(name string, cfg config.ServiceEndpointConfig) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if cfg.UsePool {
		poolCfg := client.PoolConfig{
			Target:             cfg.Target,
			MaxConns:           cfg.MaxConns,
			MinConns:           cfg.MinConns,
			HealthCheckInterval: cfg.HealthCheckInterval,
			IdleTimeout:        cfg.IdleTimeout,
			DialOptions:        f.dialOpts,
		}

		pool, err := client.NewClientPool(poolCfg)
		if err != nil {
			return fmt.Errorf("failed to create client pool for %s: %w", name, err)
		}
		f.pools[name] = pool
	} else {
		conn, err := grpc.DialContext(context.Background(), cfg.Target, f.dialOpts...)
		if err != nil {
			return fmt.Errorf("failed to dial %s: %w", name, err)
		}
		f.clients[name] = conn
	}

	return nil
}

// GetConn returns a gRPC connection for the given service
func (f *ServiceClientFactory) GetConn(ctx context.Context, serviceName string) (*grpc.ClientConn, error) {
	f.mu.RLock()
	pool, hasPool := f.pools[serviceName]
	conn, hasConn := f.clients[serviceName]
	f.mu.RUnlock()

	if hasPool {
		return pool.Get(ctx)
	}
	if hasConn {
		return conn, nil
	}

	return nil, fmt.Errorf("service %s not configured", serviceName)
}

// GetClientConn is an alias for GetConn for backward compatibility
func (f *ServiceClientFactory) GetClientConn(ctx context.Context, serviceName string) (*grpc.ClientConn, error) {
	return f.GetConn(ctx, serviceName)
}

// PutConn returns a connection to the pool
func (f *ServiceClientFactory) PutConn(serviceName string, conn *grpc.ClientConn) {
	f.mu.RLock()
	pool, ok := f.pools[serviceName]
	f.mu.RUnlock()

	if ok {
		pool.Put(conn)
	}
}

// Close closes all connections and pools
func (f *ServiceClientFactory) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	var errs []error

	for name, pool := range f.pools {
		if err := pool.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close pool for %s: %w", name, err))
		}
	}

	for name, conn := range f.clients {
		if err := conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close connection for %s: %w", name, err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing connections: %v", errs)
	}

	return nil
}

// ServiceClients provides typed gRPC clients for each service
type ServiceClients struct {
	Auth      AuthClient
	Tenant    TenantClient
	Catalog   CatalogClient
	Commerce  CommerceClient
	Admin     AdminClient
	Engagement EngagementClient
	Identity  IdentityClient
	Notification NotificationClient
	Gateway   GatewayClient
}

// AuthClient provides gRPC client for auth service
type AuthClient struct {
	conn *grpc.ClientConn
}

// NewAuthClient creates a new auth service client
func NewAuthClient(conn *grpc.ClientConn) *AuthClient {
	return &AuthClient{conn: conn}
}

// TenantClient provides gRPC client for tenant service
type TenantClient struct {
	conn *grpc.ClientConn
}

// NewTenantClient creates a new tenant service client
func NewTenantClient(conn *grpc.ClientConn) *TenantClient {
	return &TenantClient{conn: conn}
}

// CatalogClient provides gRPC client for catalog service
type CatalogClient struct {
	conn *grpc.ClientConn
}

// NewCatalogClient creates a new catalog service client
func NewCatalogClient(conn *grpc.ClientConn) *CatalogClient {
	return &CatalogClient{conn: conn}
}

// CommerceClient provides gRPC client for commerce service
type CommerceClient struct {
	conn *grpc.ClientConn
}

// NewCommerceClient creates a new commerce service client
func NewCommerceClient(conn *grpc.ClientConn) *CommerceClient {
	return &CommerceClient{conn: conn}
}

// AdminClient provides gRPC client for admin service
type AdminClient struct {
	conn *grpc.ClientConn
}

// NewAdminClient creates a new admin service client
func NewAdminClient(conn *grpc.ClientConn) *AdminClient {
	return &AdminClient{conn: conn}
}

// EngagementClient provides gRPC client for engagement service
type EngagementClient struct {
	conn *grpc.ClientConn
}

// NewEngagementClient creates a new engagement service client
func NewEngagementClient(conn *grpc.ClientConn) *EngagementClient {
	return &EngagementClient{conn: conn}
}

// IdentityClient provides gRPC client for identity service
type IdentityClient struct {
	conn *grpc.ClientConn
}

// NewIdentityClient creates a new identity service client
func NewIdentityClient(conn *grpc.ClientConn) *IdentityClient {
	return &IdentityClient{conn: conn}
}

// NotificationClient provides gRPC client for notification service
type NotificationClient struct {
	conn *grpc.ClientConn
}

// NewNotificationClient creates a new notification service client
func NewNotificationClient(conn *grpc.ClientConn) *NotificationClient {
	return &NotificationClient{conn: conn}
}

// GatewayClient provides gRPC client for gateway service
type GatewayClient struct {
	conn *grpc.ClientConn
}

// NewGatewayClient creates a new gateway service client
func NewGatewayClient(conn *grpc.ClientConn) *GatewayClient {
	return &GatewayClient{conn: conn}
}

// NewServiceClients creates typed clients for all services
func (f *ServiceClientFactory) NewServiceClients(ctx context.Context) (*ServiceClients, error) {
	clients := &ServiceClients{}

	// Auth client
	if conn, err := f.GetConn(ctx, "auth"); err == nil {
		clients.Auth = *NewAuthClient(conn)
	}

	// Tenant client
	if conn, err := f.GetConn(ctx, "tenant"); err == nil {
		clients.Tenant = *NewTenantClient(conn)
	}

	// Catalog client
	if conn, err := f.GetConn(ctx, "catalog"); err == nil {
		clients.Catalog = *NewCatalogClient(conn)
	}

	// Commerce client
	if conn, err := f.GetConn(ctx, "commerce"); err == nil {
		clients.Commerce = *NewCommerceClient(conn)
	}

	// Admin client
	if conn, err := f.GetConn(ctx, "admin"); err == nil {
		clients.Admin = *NewAdminClient(conn)
	}

	// Engagement client
	if conn, err := f.GetConn(ctx, "engagement"); err == nil {
		clients.Engagement = *NewEngagementClient(conn)
	}

	// Identity client
	if conn, err := f.GetConn(ctx, "identity"); err == nil {
		clients.Identity = *NewIdentityClient(conn)
	}

	// Notification client
	if conn, err := f.GetConn(ctx, "notification"); err == nil {
		clients.Notification = *NewNotificationClient(conn)
	}

	// Gateway client
	if conn, err := f.GetConn(ctx, "gateway"); err == nil {
		clients.Gateway = *NewGatewayClient(conn)
	}

	return clients, nil
}
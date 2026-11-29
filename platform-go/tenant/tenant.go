package tenant

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

type Tenant struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Domain      string            `json:"domain"`
	Subdomain   string            `json:"subdomain"`
	Status      string            `json:"status"`
	Settings    map[string]string `json:"settings"`
	Features    map[string]bool   `json:"features"`
	Limits      map[string]int    `json:"limits"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
}

type TenantManager interface {
	Create(ctx context.Context, tenant *Tenant) error
	Get(ctx context.Context, id string) (*Tenant, error)
	GetByDomain(ctx context.Context, domain string) (*Tenant, error)
	GetBySubdomain(ctx context.Context, subdomain string) (*Tenant, error)
	Update(ctx context.Context, tenant *Tenant) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter TenantFilter) ([]*Tenant, int64, error)
	Exists(ctx context.Context, id string) (bool, error)
}

type TenantFilter struct {
	Status    string
	Domain    string
	Subdomain string
	Page      int
	PageSize  int
}

type LocalTenantManager struct {
	tenants    map[string]*Tenant
	domains    map[string]string
	subdomains map[string]string
	mu         sync.RWMutex
}

func NewLocalTenantManager() *LocalTenantManager {
	return &LocalTenantManager{
		tenants:    make(map[string]*Tenant),
		domains:    make(map[string]string),
		subdomains: make(map[string]string),
	}
}

func (m *LocalTenantManager) Create(ctx context.Context, tenant *Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if tenant.ID == "" {
		tenant.ID = uuid.New().String()
	}

	if _, ok := m.tenants[tenant.ID]; ok {
		return fmt.Errorf("tenant already exists: %s", tenant.ID)
	}

	if tenant.Domain != "" {
		if _, ok := m.domains[tenant.Domain]; ok {
			return fmt.Errorf("domain already exists: %s", tenant.Domain)
		}
		m.domains[tenant.Domain] = tenant.ID
	}

	if tenant.Subdomain != "" {
		if _, ok := m.subdomains[tenant.Subdomain]; ok {
			return fmt.Errorf("subdomain already exists: %s", tenant.Subdomain)
		}
		m.subdomains[tenant.Subdomain] = tenant.ID
	}

	if tenant.Settings == nil {
		tenant.Settings = make(map[string]string)
	}
	if tenant.Features == nil {
		tenant.Features = make(map[string]bool)
	}
	if tenant.Limits == nil {
		tenant.Limits = make(map[string]int)
	}

	m.tenants[tenant.ID] = tenant
	return nil
}

func (m *LocalTenantManager) Get(ctx context.Context, id string) (*Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tenant, ok := m.tenants[id]
	if !ok {
		return nil, fmt.Errorf("tenant not found: %s", id)
	}
	return tenant, nil
}

func (m *LocalTenantManager) GetByDomain(ctx context.Context, domain string) (*Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantID, ok := m.domains[domain]
	if !ok {
		return nil, fmt.Errorf("tenant not found for domain: %s", domain)
	}

	tenant, ok := m.tenants[tenantID]
	if !ok {
		return nil, fmt.Errorf("tenant not found for domain: %s", domain)
	}
	return tenant, nil
}

func (m *LocalTenantManager) GetBySubdomain(ctx context.Context, subdomain string) (*Tenant, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantID, ok := m.subdomains[subdomain]
	if !ok {
		return nil, fmt.Errorf("tenant not found for subdomain: %s", subdomain)
	}

	tenant, ok := m.tenants[tenantID]
	if !ok {
		return nil, fmt.Errorf("tenant not found for subdomain: %s", subdomain)
	}
	return tenant, nil
}

func (m *LocalTenantManager) Update(ctx context.Context, tenant *Tenant) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, ok := m.tenants[tenant.ID]
	if !ok {
		return fmt.Errorf("tenant not found: %s", tenant.ID)
	}

	if existing.Domain != tenant.Domain {
		if tenant.Domain != "" {
			if _, ok := m.domains[tenant.Domain]; ok {
				return fmt.Errorf("domain already exists: %s", tenant.Domain)
			}
			delete(m.domains, existing.Domain)
			if tenant.Domain != "" {
				m.domains[tenant.Domain] = tenant.ID
			}
		}
	}

	if existing.Subdomain != tenant.Subdomain {
		if tenant.Subdomain != "" {
			if _, ok := m.subdomains[tenant.Subdomain]; ok {
				return fmt.Errorf("subdomain already exists: %s", tenant.Subdomain)
			}
			delete(m.subdomains, existing.Subdomain)
			if tenant.Subdomain != "" {
				m.subdomains[tenant.Subdomain] = tenant.ID
			}
		}
	}

	tenant.UpdatedAt = "now"
	m.tenants[tenant.ID] = tenant
	return nil
}

func (m *LocalTenantManager) Delete(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, ok := m.tenants[id]
	if !ok {
		return fmt.Errorf("tenant not found: %s", id)
	}

	if t.Domain != "" {
		delete(m.domains, t.Domain)
	}
	if t.Subdomain != "" {
		delete(m.subdomains, t.Subdomain)
	}

	delete(m.tenants, id)
	return nil
}

func (m *LocalTenantManager) List(ctx context.Context, filter TenantFilter) ([]*Tenant, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var tenants []*Tenant
	for _, tenant := range m.tenants {
		if filter.Status != "" && tenant.Status != filter.Status {
			continue
		}
		if filter.Domain != "" && tenant.Domain != filter.Domain {
			continue
		}
		if filter.Subdomain != "" && tenant.Subdomain != filter.Subdomain {
			continue
		}
		tenants = append(tenants, tenant)
	}

	total := int64(len(tenants))

	start := (filter.Page - 1) * filter.PageSize
	end := start + filter.PageSize
	if start >= len(tenants) {
		return []*Tenant{}, total, nil
	}
	if end > len(tenants) {
		end = len(tenants)
	}

	return tenants[start:end], total, nil
}

func (m *LocalTenantManager) Exists(ctx context.Context, id string) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.tenants[id]
	return ok, nil
}

type TenantContextKey string

const TenantContextKeyValue TenantContextKey = "tenant"

func GetTenantFromContext(ctx context.Context) (*Tenant, bool) {
	tenant, ok := ctx.Value(TenantContextKeyValue).(*Tenant)
	return tenant, ok
}

func SetTenantInContext(ctx context.Context, tenant *Tenant) context.Context {
	return context.WithValue(ctx, TenantContextKeyValue, tenant)
}

type TenantResolver interface {
	ResolveTenant(ctx context.Context, request interface{}) (*Tenant, error)
}

type DomainTenantResolver struct {
	manager TenantManager
}

func NewDomainTenantResolver(manager TenantManager) *DomainTenantResolver {
	return &DomainTenantResolver{manager: manager}
}

func (r *DomainTenantResolver) ResolveTenant(ctx context.Context, request interface{}) (*Tenant, error) {
	return nil, fmt.Errorf("not implemented")
}

type SubdomainTenantResolver struct {
	manager TenantManager
}

func NewSubdomainTenantResolver(manager TenantManager) *SubdomainTenantResolver {
	return &SubdomainTenantResolver{manager: manager}
}

func (r *SubdomainTenantResolver) ResolveTenant(ctx context.Context, request interface{}) (*Tenant, error) {
	return nil, fmt.Errorf("not implemented")
}

type HeaderTenantResolver struct {
	manager    TenantManager
	headerName string
}

func NewHeaderTenantResolver(manager TenantManager, headerName string) *HeaderTenantResolver {
	return &HeaderTenantResolver{manager: manager, headerName: headerName}
}

func (r *HeaderTenantResolver) ResolveTenant(ctx context.Context, request interface{}) (*Tenant, error) {
	return nil, fmt.Errorf("not implemented")
}

type TenantMiddleware struct {
	resolver TenantResolver
}

func NewTenantMiddleware(resolver TenantResolver) *TenantMiddleware {
	return &TenantMiddleware{resolver: resolver}
}

func (m *TenantMiddleware) Middleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tenant, err := m.resolver.ResolveTenant(r.Context(), r)
			if err != nil {
				http.Error(w, "Tenant resolution failed", http.StatusBadRequest)
				return
			}

			ctx := context.WithValue(r.Context(), TenantContextKeyValue, tenant)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type TenantAware interface {
	SetTenant(tenant *Tenant)
	GetTenant() *Tenant
}

type TenantScopedService struct {
	tenant *Tenant
}

func (s *TenantScopedService) SetTenant(tenant *Tenant) {
	s.tenant = tenant
}

func (s *TenantScopedService) GetTenant() *Tenant {
	return s.tenant
}

func GetTenantID(ctx context.Context) (string, error) {
	tenant, ok := GetTenantFromContext(ctx)
	if !ok || tenant == nil {
		return "", fmt.Errorf("tenant not found in context")
	}
	return tenant.ID, nil
}

func MustGetTenantID(ctx context.Context) string {
	id, err := GetTenantID(ctx)
	if err != nil {
		panic(err)
	}
	return id
}

type TenantFeatureFlags struct {
	flags map[string]bool
}

func NewTenantFeatureFlags(tenant *Tenant) *TenantFeatureFlags {
	flags := make(map[string]bool)
	if tenant.Features != nil {
		for k, v := range tenant.Features {
			flags[k] = v
		}
	}
	return &TenantFeatureFlags{flags: flags}
}

func (f *TenantFeatureFlags) IsEnabled(feature string) bool {
	return f.flags[feature]
}

func (f *TenantFeatureFlags) GetLimit(limit string) int {
	return 0
}

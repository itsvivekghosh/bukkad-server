package service

import (
	"context"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

// MockCustomerRepository for testing
type MockCustomerRepository struct {
	customers map[int64]*entity.Customer
	byEmail   map[string]*entity.Customer
	nextID    int64
}

func NewMockCustomerRepository() *MockCustomerRepository {
	return &MockCustomerRepository{
		customers: make(map[int64]*entity.Customer),
		byEmail:   make(map[string]*entity.Customer),
	}
}

func (r *MockCustomerRepository) Create(ctx context.Context, c *entity.Customer) error {
	r.nextID++
	c.ID = r.nextID
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() { c.CreatedAt = now }
	c.UpdatedAt = now
	r.customers[c.ID] = c
	r.byEmail[c.Email] = c
	return nil
}

func (r *MockCustomerRepository) FindByID(ctx context.Context, id int64) (*entity.Customer, error) {
	if c, ok := r.customers[id]; ok {
		return c, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockCustomerRepository) FindByEmail(ctx context.Context, email string) (*entity.Customer, error) {
	if c, ok := r.byEmail[email]; ok {
		return c, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockCustomerRepository) FindByEmailAndIsActiveTrue(ctx context.Context, email string) (*entity.Customer, error) {
	if c, ok := r.byEmail[email]; ok && c.IsActive {
		return c, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockCustomerRepository) FindByReferralCode(ctx context.Context, code string) (*entity.Customer, error) {
	for _, c := range r.customers {
		if c.ReferralCode == code {
			return c, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *MockCustomerRepository) Update(ctx context.Context, c *entity.Customer) error {
	if _, ok := r.customers[c.ID]; !ok {
		return repository.ErrNotFound
	}
	c.UpdatedAt = time.Now().UTC()
	r.customers[c.ID] = c
	r.byEmail[c.Email] = c
	return nil
}

func (r *MockCustomerRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	_, ok := r.byEmail[email]
	return ok, nil
}

func (r *MockCustomerRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	_, ok := r.customers[id]
	return ok, nil
}

// MockRefreshTokenRepository for testing
type MockRefreshTokenRepository struct {
	tokens   map[string]*entity.RefreshToken
	byFamily map[string][]*entity.RefreshToken
	nextID   int64
}

func NewMockRefreshTokenRepository() *MockRefreshTokenRepository {
	return &MockRefreshTokenRepository{
		tokens:   make(map[string]*entity.RefreshToken),
		byFamily: make(map[string][]*entity.RefreshToken),
	}
}

func (r *MockRefreshTokenRepository) Create(ctx context.Context, rt *entity.RefreshToken) error {
	r.nextID++
	if rt.ID == "" {
		rt.ID = string(rune(r.nextID))
	}
	now := time.Now().UTC()
	if rt.CreatedAt.IsZero() { rt.CreatedAt = now }
	r.tokens[rt.TokenHash] = rt
	r.byFamily[rt.FamilyID] = append(r.byFamily[rt.FamilyID], rt)
	return nil
}

func (r *MockRefreshTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*entity.RefreshToken, error) {
	if rt, ok := r.tokens[hash]; ok {
		return rt, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockRefreshTokenRepository) FindByFamilyID(ctx context.Context, familyID string) ([]*entity.RefreshToken, error) {
	if tokens, ok := r.byFamily[familyID]; ok {
		result := make([]*entity.RefreshToken, len(tokens))
		copy(result, tokens)
		return result, nil
	}
	return nil, nil
}

func (r *MockRefreshTokenRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.RefreshToken, error) {
	var result []*entity.RefreshToken
	for _, rt := range r.tokens {
		if rt.CustomerID == customerID {
			result = append(result, rt)
		}
	}
	return result, nil
}

func (r *MockRefreshTokenRepository) RevokeIfLive(ctx context.Context, hash string, now time.Time) (int64, error) {
	if rt, ok := r.tokens[hash]; ok {
		if rt.RevokedAt == nil && now.Before(rt.ExpiresAt) {
			rt.RevokedAt = &now
			return 1, nil
		}
	}
	return 0, nil
}

func (r *MockRefreshTokenRepository) RevokeAllByFamily(ctx context.Context, familyID string, now time.Time) (int64, error) {
	var count int64
	for _, rt := range r.byFamily[familyID] {
		if rt.RevokedAt == nil && now.Before(rt.ExpiresAt) {
			rt.RevokedAt = &now
			count++
		}
	}
	return count, nil
}

func (r *MockRefreshTokenRepository) RevokeAllByCustomer(ctx context.Context, customerID int64, now time.Time) (int64, error) {
	var count int64
	for _, rt := range r.tokens {
		if rt.CustomerID == customerID && rt.RevokedAt == nil && now.Before(rt.ExpiresAt) {
			rt.RevokedAt = &now
			count++
		}
	}
	return count, nil
}

// MockPasswordResetTokenRepository for testing
type MockPasswordResetTokenRepository struct {
	tokens map[string]*entity.PasswordResetToken
	nextID int64
}

func NewMockPasswordResetTokenRepository() *MockPasswordResetTokenRepository {
	return &MockPasswordResetTokenRepository{
		tokens: make(map[string]*entity.PasswordResetToken),
	}
}

func (r *MockPasswordResetTokenRepository) Create(ctx context.Context, prt *entity.PasswordResetToken) error {
	r.nextID++
	prt.ID = r.nextID
	now := time.Now().UTC()
	if prt.CreatedAt.IsZero() { prt.CreatedAt = now }
	r.tokens[prt.TokenHash] = prt
	return nil
}

func (r *MockPasswordResetTokenRepository) FindByTokenHash(ctx context.Context, hash string) (*entity.PasswordResetToken, error) {
	if prt, ok := r.tokens[hash]; ok {
		return prt, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockPasswordResetTokenRepository) MarkUsed(ctx context.Context, hash string) error {
	if prt, ok := r.tokens[hash]; ok {
		prt.Used = true
		return nil
	}
	return repository.ErrNotFound
}

func (r *MockPasswordResetTokenRepository) FindValidByHash(ctx context.Context, hash string) (*entity.PasswordResetToken, error) {
	if prt, ok := r.tokens[hash]; ok && !prt.Used && time.Now().UTC().Before(prt.ExpiresAt) {
		return prt, nil
	}
	return nil, repository.ErrNotFound
}

// MockUserRepository for testing (returns entity.User)
type MockUserRepository struct {
	users  map[int64]*entity.User
	byEmail map[string]*entity.User
	nextID int64
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:   make(map[int64]*entity.User),
		byEmail: make(map[string]*entity.User),
	}
}

func (r *MockUserRepository) Create(ctx context.Context, u *entity.User) error {
	r.nextID++
	u.ID = r.nextID
	now := time.Now().UTC()
	if u.CreatedAt.IsZero() { u.CreatedAt = now }
	u.UpdatedAt = now
	r.users[u.ID] = u
	r.byEmail[u.Email] = u
	return nil
}

func (r *MockUserRepository) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	if u, ok := r.users[id]; ok {
		return u, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockUserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	if u, ok := r.byEmail[email]; ok {
		return u, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockUserRepository) Update(ctx context.Context, u *entity.User) error {
	if _, ok := r.users[u.ID]; !ok {
		return repository.ErrNotFound
	}
	u.UpdatedAt = time.Now().UTC()
	r.users[u.ID] = u
	r.byEmail[u.Email] = u
	return nil
}

func (r *MockUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	_, ok := r.byEmail[email]
	return ok, nil
}

func (r *MockUserRepository) List(ctx context.Context, offset, limit int) ([]*entity.User, error) {
	var out []*entity.User
	for _, u := range r.users {
		out = append(out, u)
	}
	return out, nil
}

// MockAdminRepository for testing (returns entity.Admin)
type MockAdminRepository struct {
	admins  map[int64]*entity.Admin
	byEmail map[string]*entity.Admin
	nextID  int64
}

func NewMockAdminRepository() *MockAdminRepository {
	return &MockAdminRepository{
		admins:  make(map[int64]*entity.Admin),
		byEmail: make(map[string]*entity.Admin),
	}
}

func (r *MockAdminRepository) Create(ctx context.Context, a *entity.Admin) error {
	r.nextID++
	a.ID = r.nextID
	now := time.Now().UTC()
	if a.CreatedAt.IsZero() { a.CreatedAt = now }
	a.UpdatedAt = now
	r.admins[a.ID] = a
	r.byEmail[a.Email] = a
	return nil
}

func (r *MockAdminRepository) FindByID(ctx context.Context, id int64) (*entity.Admin, error) {
	if a, ok := r.admins[id]; ok {
		return a, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockAdminRepository) FindByEmail(ctx context.Context, email string) (*entity.Admin, error) {
	if a, ok := r.byEmail[email]; ok {
		return a, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockAdminRepository) Update(ctx context.Context, a *entity.Admin) error {
	if _, ok := r.admins[a.ID]; !ok {
		return repository.ErrNotFound
	}
	a.UpdatedAt = time.Now().UTC()
	r.admins[a.ID] = a
	r.byEmail[a.Email] = a
	return nil
}

func (r *MockAdminRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	_, ok := r.byEmail[email]
	return ok, nil
}

// MockTenantRepository for testing
type MockTenantRepository struct {
	tenants map[int64]*entity.Tenant
	byDomain map[string]*entity.Tenant
	nextID   int64
}

func NewMockTenantRepository() *MockTenantRepository {
	return &MockTenantRepository{
		tenants:  make(map[int64]*entity.Tenant),
		byDomain: make(map[string]*entity.Tenant),
	}
}

func (r *MockTenantRepository) Create(ctx context.Context, t *entity.Tenant) error {
	r.nextID++
	t.ID = r.nextID
	now := time.Now().UTC()
	if t.CreatedAt.IsZero() { t.CreatedAt = now }
	t.UpdatedAt = now
	r.tenants[t.ID] = t
	r.byDomain[t.Domain] = t
	return nil
}

func (r *MockTenantRepository) FindByID(ctx context.Context, id int64) (*entity.Tenant, error) {
	if t, ok := r.tenants[id]; ok {
		return t, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockTenantRepository) FindByDomain(ctx context.Context, domain string) (*entity.Tenant, error) {
	if t, ok := r.byDomain[domain]; ok {
		return t, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockTenantRepository) List(ctx context.Context, offset, limit int) ([]*entity.Tenant, error) {
	var result []*entity.Tenant
	count := 0
	for _, t := range r.tenants {
		if count >= offset && len(result) < limit {
			result = append(result, t)
		}
		count++
	}
	if len(result) == 0 {
		return nil, nil
	}
	return result, nil
}

func (r *MockTenantRepository) Update(ctx context.Context, t *entity.Tenant) error {
	if _, ok := r.tenants[t.ID]; !ok {
		return repository.ErrNotFound
	}
	t.UpdatedAt = time.Now().UTC()
	r.tenants[t.ID] = t
	r.byDomain[t.Domain] = t
	return nil
}

// MockMembershipPlanRepository for testing
type MockMembershipPlanRepository struct {
	plans map[int64]*entity.MembershipPlan
	nextID int64
}

func NewMockMembershipPlanRepository() *MockMembershipPlanRepository {
	return &MockMembershipPlanRepository{
		plans: make(map[int64]*entity.MembershipPlan),
	}
}

func (r *MockMembershipPlanRepository) Create(ctx context.Context, mp *entity.MembershipPlan) error {
	r.nextID++
	mp.ID = r.nextID
	now := time.Now().UTC()
	if mp.CreatedAt.IsZero() { mp.CreatedAt = now }
	mp.UpdatedAt = now
	r.plans[mp.ID] = mp
	return nil
}

func (r *MockMembershipPlanRepository) FindByID(ctx context.Context, id int64) (*entity.MembershipPlan, error) {
	if mp, ok := r.plans[id]; ok {
		return mp, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockMembershipPlanRepository) ListActive(ctx context.Context) ([]*entity.MembershipPlan, error) {
	var result []*entity.MembershipPlan
	for _, mp := range r.plans {
		if mp.IsActive {
			result = append(result, mp)
		}
	}
	if len(result) == 0 {
		return nil, nil
	}
	return result, nil
}

func (r *MockMembershipPlanRepository) Update(ctx context.Context, mp *entity.MembershipPlan) error {
	if _, ok := r.plans[mp.ID]; !ok {
		return repository.ErrNotFound
	}
	mp.UpdatedAt = time.Now().UTC()
	r.plans[mp.ID] = mp
	return nil
}

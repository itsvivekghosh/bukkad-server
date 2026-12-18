// Tenant service Page Object (CRUD, onboarding, domains, features, usage).
package pages

import (
	"context"
	"fmt"

	"bhukkad/e2e/framework"
)

// TenantPage is the POM for the Tenant service (:8081).
type TenantPage struct{ *BasePage }

func NewTenantPage(c *framework.HTTPClient) *TenantPage {
	return &TenantPage{NewBasePage(c, "tenant", "http://127.0.0.1:8081")}
}

func (p *TenantPage) Create(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants"), token).Body(body))
}
func (p *TenantPage) List(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants"), token))
}
func (p *TenantPage) GetByID(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/"+id), token))
}
func (p *TenantPage) GetBySlug(_ context.Context, token, slug string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/by-slug/"+slug), token))
}
func (p *TenantPage) GetByDomain(_ context.Context, token, domain string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/by-domain/"+domain), token))
}
func (p *TenantPage) GetByOwner(_ context.Context, token, ownerID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/owner/"+ownerID), token))
}
func (p *TenantPage) Update(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/tenants/"+id), token).Body(body))
}
func (p *TenantPage) Delete(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/tenants/"+id), token))
}
func (p *TenantPage) StartOnboarding(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants/onboarding"), token).Body(body))
}
func (p *TenantPage) OnboardingStep(_ context.Context, token, id, step string, data map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST(fmt.Sprintf("/api/v1/tenants/onboarding/%s/step", id)), token).Body(map[string]interface{}{"step": step, "data": data}))
}
func (p *TenantPage) OnboardingStatus(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/onboarding/"+id), token))
}
func (p *TenantPage) RequestDomain(_ context.Context, token, domain string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants/domains/request"), token).Body(map[string]string{"domain": domain}))
}
func (p *TenantPage) VerifyDomain(_ context.Context, token, domain string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants/domains/verify"), token).Body(map[string]string{"domain": domain}))
}
func (p *TenantPage) DomainStatus(_ context.Context, token, domain string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/domains/"+domain+"/status"), token))
}
func (p *TenantPage) FeatureFlags(_ context.Context, token, tenantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/"+tenantID+"/features"), token))
}
func (p *TenantPage) UpdateFeatureFlags(_ context.Context, token, tenantID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/tenants/"+tenantID+"/features"), token).Body(body))
}
func (p *TenantPage) FeatureFlag(_ context.Context, token, tenantID, flag string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/tenants/"+tenantID+"/features/"+flag), token))
}
func (p *TenantPage) OverrideFeatureFlag(_ context.Context, token, tenantID, flag string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT(fmt.Sprintf("/api/v1/tenants/%s/features/%s/override", tenantID, flag)), token).Body(body))
}
func (p *TenantPage) Usage(_ context.Context, token, tenantID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants/"+tenantID+"/usage"), token).Body(body))
}
func (p *TenantPage) GetQuota(_ context.Context, token, tenantID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants/"+tenantID+"/quota"), token))
}
func (p *TenantPage) SetQuota(_ context.Context, token, tenantID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/tenants/"+tenantID+"/quota"), token).Body(body))
}
func (p *TenantPage) AddRegion(_ context.Context, token, tenantID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/tenants/"+tenantID+"/regions"), token).Body(body))
}

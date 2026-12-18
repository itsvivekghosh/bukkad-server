// Admin service Page Object (dashboard, users, DLQ, moderation, GDPR, cities).
package pages

import (
	"context"
	"fmt"

	"bhukkad/e2e/framework"
)

// AdminPage is the POM for the Admin service (:8102).
type AdminPage struct{ *BasePage }

func NewAdminPage(c *framework.HTTPClient) *AdminPage {
	return &AdminPage{NewBasePage(c, "admin", "http://127.0.0.1:8102")}
}

func (p *AdminPage) Dashboard(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/dashboard"), token))
}
func (p *AdminPage) OperationsDashboard(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/operations-dashboard"), token))
}
func (p *AdminPage) Revenue(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/revenue"), token), params))
}
func (p *AdminPage) Analytics(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/analytics"), token), params))
}
func (p *AdminPage) ExportAnalytics(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/analytics/export"), token), params))
}
func (p *AdminPage) ListUsers(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/users"), token), params))
}
func (p *AdminPage) ActivateUser(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/users/"+id+"/activate"), token))
}
func (p *AdminPage) DeactivateUser(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/users/"+id+"/deactivate"), token))
}
func (p *AdminPage) VerifyOwner(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/owners/"+id+"/verify"), token))
}
func (p *AdminPage) VerifyAgent(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/agents/"+id+"/verify"), token))
}
func (p *AdminPage) ListRestaurants(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/restaurants"), token), params))
}
func (p *AdminPage) ApproveRestaurant(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/restaurants/"+id+"/approve"), token))
}
func (p *AdminPage) SuspendRestaurant(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/restaurants/"+id+"/suspend"), token))
}
func (p *AdminPage) SetCommission(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/restaurants/"+id+"/commission"), token).Body(body))
}
func (p *AdminPage) AdminOrders(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/orders"), token), params))
}
func (p *AdminPage) InternalAdminOrders(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/internal/admin/orders"), token))
}
func (p *AdminPage) FeatureFlags(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/feature-flags"), token))
}
func (p *AdminPage) UpdateFeatureFlags(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/feature-flags"), token).Body(body))
}
func (p *AdminPage) ListDLQ(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/dlq"), token), params))
}
func (p *AdminPage) DLQCount(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/dlq/count"), token))
}
func (p *AdminPage) ReprocessDLQ(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/dlq/reprocess"), token).Body(body))
}
func (p *AdminPage) ReprocessDLQBatch(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/dlq/reprocess/batch"), token).Body(body))
}
func (p *AdminPage) SkipDLQ(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.DELETE("/api/v1/admin/dlq/skip"), token), params))
}
func (p *AdminPage) Cities(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/cities"), token))
}
func (p *AdminPage) CreateCity(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/cities"), token).Body(body))
}
func (p *AdminPage) DeleteCity(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/admin/cities/"+id), token))
}
func (p *AdminPage) ReviewModeration(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/reviews/moderation"), token), params))
}
func (p *AdminPage) ModerateReview(_ context.Context, token, id, status string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/admin/reviews/"+id+"/moderate"), token).Query("status", status))
}
func (p *AdminPage) FraudEvents(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/admin/fraud-events"), token), params))
}
func (p *AdminPage) RunSettlements(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/settlements/run"), token))
}
func (p *AdminPage) SupportTickets(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/support/tickets"), token))
}
func (p *AdminPage) UpdateTicketStatus(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT(fmt.Sprintf("/api/v1/admin/support/tickets/%s/status", id)), token).Body(body))
}
func (p *AdminPage) EscalateTicket(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT(fmt.Sprintf("/api/v1/admin/support/tickets/%s/escalate", id)), token).Body(body))
}
func (p *AdminPage) GDPR_EXPORT(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/gdpr/export"), token).Body(body))
}
func (p *AdminPage) GDPRDelete(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/gdpr/delete"), token).Body(body))
}
func (p *AdminPage) TestNotification(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/admin/notifications/test"), token).Body(body))
}

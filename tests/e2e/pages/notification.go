// Notification service Page Object (send, batch, templates, preferences).
package pages

import (
	"context"

	"bhukkad/e2e/framework"
)

// NotificationPage is the POM for the Notification service (:8105).
type NotificationPage struct{ *BasePage }

func NewNotificationPage(c *framework.HTTPClient) *NotificationPage {
	return &NotificationPage{NewBasePage(c, "notification", "http://127.0.0.1:8105")}
}

func (p *NotificationPage) Send(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/notifications"), token).Body(body))
}
func (p *NotificationPage) Batch(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/notifications/batch"), token).Body(body))
}
func (p *NotificationPage) Get(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/notifications/"+id), token))
}
func (p *NotificationPage) List(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/notifications"), token), params))
}
func (p *NotificationPage) CreateTemplate(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/templates"), token).Body(body))
}
func (p *NotificationPage) GetTemplate(_ context.Context, token, name string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/templates/"+name), token))
}
func (p *NotificationPage) ListTemplates(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/templates"), token))
}
func (p *NotificationPage) UpdateTemplate(_ context.Context, token, name string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/templates/"+name), token).Body(body))
}
func (p *NotificationPage) DeleteTemplate(_ context.Context, token, name string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/templates/"+name), token))
}
func (p *NotificationPage) Test(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/notifications/test"), token).Body(body))
}
func (p *NotificationPage) Preferences(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/notification-preferences"), token))
}
func (p *NotificationPage) UpdatePreferences(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/notification-preferences"), token).Body(body))
}
func (p *NotificationPage) Unsubscribe(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/notification-preferences/unsubscribe"), token).Body(body))
}

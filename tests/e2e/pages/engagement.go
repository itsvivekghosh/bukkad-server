// Engagement service Page Object (social, chat, fraud, loyalty, surveys, support).
package pages

import (
	"context"

	"bhukkad/e2e/framework"
)

// EngagementPage is the POM for the Engagement service (:8104).
type EngagementPage struct{ *BasePage }

func NewEngagementPage(c *framework.HTTPClient) *EngagementPage {
	return &EngagementPage{NewBasePage(c, "engagement", "http://127.0.0.1:8104")}
}

// Social
func (p *EngagementPage) CreatePost(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/social/posts"), token).Body(body))
}
func (p *EngagementPage) GetPost(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/social/posts/"+id), token))
}
func (p *EngagementPage) LikePost(_ context.Context, token, postID, userID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/social/posts/"+postID+"/like"), token).Body(map[string]string{"user_id": userID}))
}
func (p *EngagementPage) UnlikePost(_ context.Context, token, postID, userID string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/social/posts/"+postID+"/like"), token).Body(map[string]string{"user_id": userID}))
}
func (p *EngagementPage) Comment(_ context.Context, token, postID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/social/posts/"+postID+"/comments"), token).Body(body))
}
func (p *EngagementPage) PostComments(_ context.Context, token, postID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/social/posts/"+postID+"/comments"), token))
}
func (p *EngagementPage) RestaurantPosts(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/social/posts/restaurant/"+restaurantID), token))
}
func (p *EngagementPage) UserPosts(_ context.Context, token, userID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/social/posts/user/"+userID), token))
}
func (p *EngagementPage) NearbyFeed(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/social/feed/nearby"), token), params))
}
func (p *EngagementPage) Feed(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/social/feed"), token))
}

// Chat
func (p *EngagementPage) CreateChatSession(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/chat/sessions"), token).Body(body))
}
func (p *EngagementPage) GetChatSession(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/chat/sessions/"+id), token))
}
func (p *EngagementPage) SendChatMessage(_ context.Context, token, sessionID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/chat/sessions/"+sessionID+"/messages"), token).Body(body))
}
func (p *EngagementPage) ChatMessages(_ context.Context, token, sessionID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/chat/sessions/"+sessionID+"/messages"), token))
}
func (p *EngagementPage) CloseChatSession(_ context.Context, token, id, reason string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/chat/sessions/"+id+"/close"), token).Body(map[string]string{"reason": reason}))
}

// Fraud
func (p *EngagementPage) ListFraudCases(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/fraud/cases"), token), params))
}
func (p *EngagementPage) GetFraudCase(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/fraud/cases/"+id), token))
}
func (p *EngagementPage) ReviewFraudCase(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/fraud/cases/"+id+"/review"), token).Body(body))
}
func (p *EngagementPage) FraudStats(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/fraud/stats"), token))
}
func (p *EngagementPage) FraudConfig(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/fraud/config"), token))
}

// Loyalty / referral
func (p *EngagementPage) LoyaltyPoints(_ context.Context, userID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/customers/loyalty-points").Query("user_id", userID))
}
func (p *EngagementPage) LoyaltyStatus(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/loyalty/status"), token))
}
func (p *EngagementPage) SubscribeLoyalty(_ context.Context, token, planID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/loyalty/subscribe"), token).Body(map[string]string{"plan_id": planID}))
}
func (p *EngagementPage) ApplyReferral(_ context.Context, token, code string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/referral/apply"), token).Body(map[string]string{"code": code}))
}
func (p *EngagementPage) GenerateReferral(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/referral/generate"), token))
}
func (p *EngagementPage) ReferralList(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/referral"), token))
}

// Surveys / live / support / growth / notifications test
func (p *EngagementPage) CreateSurvey(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/surveys"), token).Body(body))
}
func (p *EngagementPage) GetSurvey(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/surveys/" + id))
}
func (p *EngagementPage) SubmitSurvey(_ context.Context, surveyID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/surveys/" + surveyID + "/responses").Body(body))
}
func (p *EngagementPage) LiveOrderStatus(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/live/order/"+orderID+"/status"), token))
}
func (p *EngagementPage) LiveStreamMessages(_ context.Context, streamID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/live/stream/" + streamID + "/messages"))
}
func (p *EngagementPage) ListSupportTickets(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/support/tickets"), token))
}
func (p *EngagementPage) CreateSupportTicket(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/support/tickets"), token).Body(body))
}
func (p *EngagementPage) GrowthMetrics(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/growth/metrics"), token))
}
func (p *EngagementPage) TestNotification(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/notifications/test"), token).Body(body))
}

// Gateway service Page Object (edge proxy, health, cache, home, serviceability).
// Gateway methods deliberately take/return generic maps: the gateway is a
// proxy, so payload shapes belong to the downstream POMs, not here.
package pages

import (
	"context"
	"fmt"

	"bhukkad/e2e/framework"
)

// GatewayPage is the POM for the API Gateway (:8090).
type GatewayPage struct{ *BasePage }

func NewGatewayPage(c *framework.HTTPClient) *GatewayPage {
	return &GatewayPage{NewBasePage(c, "gateway", "http://127.0.0.1:8090")}
}

func (p *GatewayPage) Health(_ context.Context) *framework.Response { return p.Exec(p.GET("/health")) }
func (p *GatewayPage) HealthPing(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/health/ping"), token))
}
func (p *GatewayPage) ActuatorHealth(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/actuator/health"))
}
func (p *GatewayPage) PlatformStatus(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/platform/status"))
}
func (p *GatewayPage) PlatformCities(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/platform/cities"))
}
func (p *GatewayPage) Routes(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/gateway/routes"), token))
}
func (p *GatewayPage) CacheStats(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/cache/stats"), token))
}
func (p *GatewayPage) CacheHealth(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/cache/health"), token))
}
func (p *GatewayPage) ClearCache(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/cache/clear"), token))
}
func (p *GatewayPage) ClearCachePattern(_ context.Context, token, pattern string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/cache/clear/"+pattern), token))
}
func (p *GatewayPage) HomeFeed(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/home/feed"), token))
}
func (p *GatewayPage) HomeBanners(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/banners"))
}
func (p *GatewayPage) HomeCampaigns(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/campaigns"))
}
func (p *GatewayPage) HomeMembershipPlans(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/membership-plans"))
}
func (p *GatewayPage) HomeTrending(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/home/trending"))
}
func (p *GatewayPage) Search(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/search"), params))
}
func (p *GatewayPage) SearchSuggest(_ context.Context, prefix string) *framework.Response {
	return p.Exec(p.GET("/api/v1/search/suggest").Query("prefix", prefix))
}
func (p *GatewayPage) ServiceabilityCheck(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/serviceability/check"), params))
}
func (p *GatewayPage) DeliveryETA(_ context.Context, orderID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/delivery-truth/orders/" + orderID + "/eta"))
}

// Proxied auth / profile
func (p *GatewayPage) Register(_ context.Context, body map[string]interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/register").Body(body))
}
func (p *GatewayPage) Login(_ context.Context, body map[string]interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/login").Body(body))
}
func (p *GatewayPage) Refresh(_ context.Context, refresh string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/refresh").Body(map[string]string{"refresh_token": refresh}))
}
func (p *GatewayPage) Logout(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/auth/logout"), token))
}
func (p *GatewayPage) ForgotPassword(_ context.Context, email string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/forgot-password").Body(map[string]string{"email": email}))
}
func (p *GatewayPage) ResetPassword(_ context.Context, token, pwd string) *framework.Response {
	return p.Exec(p.POST("/api/v1/auth/reset-password").Body(map[string]string{"token": token, "password": pwd}))
}
func (p *GatewayPage) VerifyEmail(_ context.Context, token string) *framework.Response {
	return p.Exec(p.GET("/api/v1/auth/verify-email").Query("token", token))
}
func (p *GatewayPage) Profile(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/profile"), token))
}
func (p *GatewayPage) IdentityProfile(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/identity/customers/me"), token))
}
func (p *GatewayPage) AdminUsers(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/admin/users"), token))
}

// Proxied catalog / orders / payments / cart / reviews
func (p *GatewayPage) Restaurants(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/restaurants"), params))
}
func (p *GatewayPage) CreateOrder(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/orders/customer/create"), token).Body(body))
}
func (p *GatewayPage) MyOrders(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/orders/customer/my-orders"), token), params))
}
func (p *GatewayPage) TrackOrder(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/orders/customer/track/"+orderID), token))
}
func (p *GatewayPage) PaymentsForOrder(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/payments/orders/"+orderID), token))
}
func (p *GatewayPage) ValidateCoupon(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/coupons/validate"), token), params))
}
func (p *GatewayPage) CreateReview(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/reviews"), token).Body(body))
}
func (p *GatewayPage) MyReviews(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/reviews/my-reviews"), token))
}
func (p *GatewayPage) ReviewByOrder(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/reviews/order/"+orderID), token))
}
func (p *GatewayPage) DeleteReview(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/reviews/"+id), token))
}
func (p *GatewayPage) Cart(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/cart"), token))
}
func (p *GatewayPage) AddToCart(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/cart/add"), token).Body(body))
}
func (p *GatewayPage) UpdateCartItem(_ context.Context, token, itemID string, qty int) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/cart/items/"+itemID), token).Query("quantity", fmt.Sprint(qty)))
}
func (p *GatewayPage) ApplyCoupon(_ context.Context, token, code string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/cart/apply-coupon"), token).Query("couponCode", code))
}
func (p *GatewayPage) RemoveCartItem(_ context.Context, token, itemID string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/cart/items/"+itemID), token))
}
func (p *GatewayPage) ClearCart(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/cart/clear"), token))
}

// Proxied social / fraud / live / support / loyalty / delivery
func (p *GatewayPage) CreatePost(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/social/posts"), token).Body(body))
}
func (p *GatewayPage) GetPost(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/social/posts/"+id), token))
}
func (p *GatewayPage) LikePost(_ context.Context, token, postID, userID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/social/posts/"+postID+"/like"), token).Body(map[string]string{"user_id": userID}))
}
func (p *GatewayPage) CommentPost(_ context.Context, token, postID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/social/posts/"+postID+"/comments"), token).Body(body))
}
func (p *GatewayPage) NearbyFeed(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/social/feed/nearby"), token), params))
}
func (p *GatewayPage) FraudCases(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/fraud/cases"), token), params))
}
func (p *GatewayPage) FraudCase(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/fraud/cases/"+id), token))
}
func (p *GatewayPage) ReviewFraud(_ context.Context, token, id, status string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/fraud/cases/"+id+"/review"), token).Query("new_status", status))
}
func (p *GatewayPage) FraudStats(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/fraud/stats"), token))
}
func (p *GatewayPage) FraudConfig(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/fraud/config"), token))
}
func (p *GatewayPage) LiveOrder(_ context.Context, orderID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/live/order/" + orderID + "/status"))
}
func (p *GatewayPage) LiveMessages(_ context.Context, streamID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/live/stream/" + streamID + "/messages"))
}
func (p *GatewayPage) SupportTickets(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/support/tickets"), token))
}
func (p *GatewayPage) CreateSupportTicket(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/support/tickets"), token).Body(body))
}
func (p *GatewayPage) LoyaltyPoints(_ context.Context, token, userID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/loyalty-points"), token).Query("user_id", userID))
}
func (p *GatewayPage) SubscribeMembership(_ context.Context, token, planID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/membership/subscribe"), token).Body(map[string]string{"plan_id": planID}))
}
func (p *GatewayPage) MyDeliveries(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/deliveries/my-deliveries"), token), params))
}
func (p *GatewayPage) TrackDelivery(_ context.Context, orderID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/deliveries/track/" + orderID))
}
func (p *GatewayPage) SendNotification(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/notifications"), token).Body(body))
}

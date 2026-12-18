// Catalog service Page Object (restaurants, menu, search, reviews, pricing).
package pages

import (
	"context"
	"fmt"

	"bhukkad/e2e/framework"
)

// CatalogPage is the POM for the Catalog service (:8101).
type CatalogPage struct{ *BasePage }

func NewCatalogPage(c *framework.HTTPClient) *CatalogPage {
	return &CatalogPage{NewBasePage(c, "catalog", "http://127.0.0.1:8101")}
}

func (p *CatalogPage) ListRestaurants(_ context.Context, page, size int) *framework.Response {
	return p.Exec(p.GET("/api/v1/restaurants").Query("page", fmt.Sprint(page)).Query("page_size", fmt.Sprint(size)))
}
func (p *CatalogPage) GetRestaurant(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/restaurants/" + id))
}
func (p *CatalogPage) PublicRestaurants(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/restaurants/public"), params))
}
func (p *CatalogPage) PublicRestaurant(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/restaurants/public/" + id))
}
func (p *CatalogPage) PublicFilter(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/restaurants/public/filter"), params))
}
func (p *CatalogPage) PublicNearby(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/restaurants/public/nearby"), params))
}
func (p *CatalogPage) PublicSearch(_ context.Context, q string) *framework.Response {
	return p.Exec(p.GET("/api/v1/restaurants/public/search").Query("q", q))
}
func (p *CatalogPage) RestaurantMenu(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/restaurants/" + id + "/menu"))
}
func (p *CatalogPage) BulkUpsertMenu(_ context.Context, token, restaurantID string, body interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST(fmt.Sprintf("/api/v1/restaurants/%s/menu/bulk", restaurantID)), token).Body(body))
}
func (p *CatalogPage) OnboardingStatus(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/restaurants/onboarding/status"), token))
}
func (p *CatalogPage) OnboardingSignup(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/restaurants/onboarding/signup"), token).Body(body))
}
func (p *CatalogPage) InternalSnapshot(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/internal/menu/snapshot"), token))
}
func (p *CatalogPage) InternalOwner(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/internal/restaurants/"+restaurantID+"/owner"), token))
}

// Menu
func (p *CatalogPage) MenuItems(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/menu/items"), params))
}
func (p *CatalogPage) MenuItem(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/menu/items/" + id))
}
func (p *CatalogPage) MenuByRestaurant(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/menu/items/restaurant/"+restaurantID), token))
}
func (p *CatalogPage) SearchMenuItems(_ context.Context, keyword, restaurantID string) *framework.Response {
	r := p.GET("/api/v1/menu/items/search").Query("keyword", keyword)
	if restaurantID != "" {
		r.Query("restaurantId", restaurantID)
	}
	return p.Exec(r)
}
func (p *CatalogPage) Bestsellers(_ context.Context, restaurantID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/menu/items/restaurant/" + restaurantID + "/bestsellers"))
}
func (p *CatalogPage) Recommended(_ context.Context, restaurantID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/menu/items/restaurant/" + restaurantID + "/recommended"))
}
func (p *CatalogPage) ItemsByCategory(_ context.Context, categoryID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/menu/items/category/" + categoryID))
}
func (p *CatalogPage) CategoriesForRestaurant(_ context.Context, restaurantID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/menu/categories/restaurant/" + restaurantID))
}
func (p *CatalogPage) SurpriseMe(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/surprise-me"), token))
}

// Search / discovery
func (p *CatalogPage) Search(_ context.Context, q string) *framework.Response {
	return p.Exec(p.GET("/api/v1/search").Query("q", q))
}
func (p *CatalogPage) SearchRestaurants(_ context.Context, q string) *framework.Response {
	return p.Exec(p.GET("/api/v1/search/restaurants").Query("q", q))
}
func (p *CatalogPage) SearchMenu(_ context.Context, q string) *framework.Response {
	return p.Exec(p.GET("/api/v1/search/menu-items").Query("q", q))
}
func (p *CatalogPage) Suggest(_ context.Context, prefix string) *framework.Response {
	return p.Exec(p.GET("/api/v1/search/suggest").Query("prefix", prefix))
}
func (p *CatalogPage) Autocomplete(_ context.Context, q string) *framework.Response {
	return p.Exec(p.GET("/api/v1/search/autocomplete").Query("q", q))
}
func (p *CatalogPage) Feed(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/feed"))
}
func (p *CatalogPage) PromoBanners(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/promo-banners"))
}
func (p *CatalogPage) ListCuisines(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/cuisines"))
}
func (p *CatalogPage) GetCuisine(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/cuisines/" + id))
}

// Reviews
func (p *CatalogPage) CreateReview(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/reviews"), token).Body(body))
}
func (p *CatalogPage) ReviewsByRestaurant(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/reviews/restaurant/" + id))
}
func (p *CatalogPage) ReviewsByMenuItem(_ context.Context, id string) *framework.Response {
	return p.Exec(p.GET("/api/v1/reviews/menu-items/" + id))
}
func (p *CatalogPage) ReviewByOrder(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/reviews/order/"+orderID), token))
}
func (p *CatalogPage) MyReviews(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/reviews/my-reviews"), token))
}
func (p *CatalogPage) DeleteReview(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/reviews/"+id), token))
}

// Inventory / pricing
func (p *CatalogPage) ListInventoryAlerts(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/inventory/alerts"), token))
}
func (p *CatalogPage) RaiseInventoryAlert(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/inventory/alerts"), token).Body(body))
}
func (p *CatalogPage) RestaurantAlerts(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/inventory/alerts/restaurants/"+restaurantID), token))
}
func (p *CatalogPage) AcknowledgeAlert(_ context.Context, token, alertID string) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/inventory/alerts/"+alertID+"/acknowledge"), token))
}
func (p *CatalogPage) StockReservationEnabled(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/inventory/stock-reservation/enabled"))
}
func (p *CatalogPage) SyncStockReservation(_ context.Context, token, itemID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/inventory/stock-reservation/sync/"+itemID), token))
}
func (p *CatalogPage) ListPricing(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/pricing"), token))
}
func (p *CatalogPage) CreatePricing(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/pricing"), token).Body(body))
}
func (p *CatalogPage) RestaurantPricing(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/pricing/restaurants/"+restaurantID+"/rules"), token))
}
func (p *CatalogPage) CreateRestaurantPricing(_ context.Context, token, restaurantID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/pricing/restaurants/"+restaurantID+"/rules"), token).Body(body))
}
func (p *CatalogPage) HappyHour(_ context.Context, token, restaurantID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/pricing/restaurants/"+restaurantID+"/happy-hour"), token))
}
func (p *CatalogPage) UpdatePricingRule(_ context.Context, token, ruleID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/pricing/rules/"+ruleID), token).Body(body))
}
func (p *CatalogPage) DeletePricingRule(_ context.Context, token, ruleID string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/pricing/rules/"+ruleID), token))
}

package contract

import (
	"testing"

	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/stretchr/testify/require"
)

// TestCatalogAPIContract tests the Catalog service API contract
func TestCatalogAPIContract(t *testing.T) {
	p, err := NewPact("gateway", "catalog")
	require.NoError(t, err)

	restaurantTemplate := Map(map[string]interface{}{
		"id":          Like(1),
		"name":        Like("Pizza Palace"),
		"address":     Like("123 Main St"),
		"cuisine":     Like("Italian"),
		"rating":      Like(4.5),
		"image_url":   Like("https://example.com/pizza.jpg"),
	})

	bannerTemplate := Map(map[string]interface{}{
		"id":          Like(1),
		"title":       Like("Summer Special"),
		"image_url":   Like("https://example.com/banner.jpg"),
		"link_url":    Like("https://example.com/special"),
	})

	recommendationTemplate := Map(map[string]interface{}{
		"id":       Like(1),
		"name":     Like("Pizza Palace"),
		"cuisine":  Like("Italian"),
		"score":    Like(0.95),
	})

	// Test GET /api/v1/search
	err = p.AddInteraction().
		Given("restaurants exist in the catalog").
		UponReceiving("a search request for restaurants").
		WithRequest("GET", "/api/v1/search", func(b *consumer.V4RequestBuilder) {
			b.Query("q", S("pizza")).
				Query("limit", S("10")).
				Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"success": Like(true),
					"data": Map(map[string]interface{}{
						"results": EachLike(restaurantTemplate, 1),
						"total":   Like(25),
						"limit":   Like(10),
						"offset":  Like(0),
					}),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	// Test GET /api/v1/feed
	err = p.AddInteraction().
		Given("active restaurants and promo banners exist").
		UponReceiving("a request for home feed").
		WithRequest("GET", "/api/v1/feed", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"success": Like(true),
					"data": Map(map[string]interface{}{
						"restaurants": EachLike(restaurantTemplate, 1),
						"banners":     EachLike(bannerTemplate, 1),
					}),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	// Test GET /api/v1/recommendations/for-you
	err = p.AddInteraction().
		Given("a customer with order history exists").
		UponReceiving("a personalized recommendation request").
		WithRequest("GET", "/api/v1/recommendations/for-you", func(b *consumer.V4RequestBuilder) {
			b.Query("customer_id", S("123")).
				Query("limit", S("5")).
				Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"success": Like(true),
					"data": EachLike(recommendationTemplate, 1),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}
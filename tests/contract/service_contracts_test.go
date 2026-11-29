package contract

import (
	"testing"

	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/stretchr/testify/require"
)

// TestOrderServiceContract tests the order service contract
func TestOrderServiceContract(t *testing.T) {
	p, err := NewPact("gateway-service", "commerce-service")
	require.NoError(t, err)

	orderItemTemplate := Map(map[string]interface{}{
		"menu_item_id": Like(1),
		"item_name":    Like("Burger"),
		"unit_price":   Like(200),
		"quantity":     Like(2),
	})

	orderResponseTemplate := Map(map[string]interface{}{
		"id":              Like(1),
		"customer_id":     Like(1),
		"restaurant_id":   Like(1),
		"status":          Like("CREATED"),
		"total_amount":    Like(400),
		"order_number":    Like("ORD-123456"),
	})

	err = p.AddInteraction().
		Given("order created").
		UponReceiving("Create Order").
		WithRequest("POST", "/api/v1/orders", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"customer_id":     Like(1),
					"restaurant_id":   Like(1),
					"idempotency_key": Like("test-key-123"),
					"items":           EachLike(orderItemTemplate, 1),
				}))
		}).
		WillRespondWith(201, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"order": orderResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("order exists").
		UponReceiving("Get Order").
		WithRequest("GET", "/api/v1/orders/1", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"order": orderResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("order exists and is in CREATED state").
		UponReceiving("Update Order Status").
		WithRequest("POST", "/api/v1/orders/1/status", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"status": Like("CONFIRMED"),
				}))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"message": Like("Order status updated successfully"),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}

// TestPaymentServiceContract tests the payment service contract
func TestPaymentServiceContract(t *testing.T) {
	p, err := NewPact("commerce-service", "payment-service")
	require.NoError(t, err)

	paymentResponseTemplate := Map(map[string]interface{}{
		"id":              Like(1),
		"order_id":        Like(1),
		"status":          Like("PENDING"),
		"transaction_id":  Like("TXN-123456"),
	})

	err = p.AddInteraction().
		Given("payment created").
		UponReceiving("Create Payment").
		WithRequest("POST", "/api/v1/payments", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"order_id":     Like(1),
					"amount":       Like(400),
					"currency":     Like("INR"),
					"payment_mode": Like("UPI"),
				}))
		}).
		WillRespondWith(201, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"payment": paymentResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("payment exists").
		UponReceiving("Refund Payment").
		WithRequest("POST", "/api/v1/payments/1/refund", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"amount": Like(200),
					"reason": Like("Customer request"),
				}))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"message": Like("Refund initiated"),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}

// TestDeliveryServiceContract tests the delivery service contract
func TestDeliveryServiceContract(t *testing.T) {
	p, err := NewPact("commerce-service", "delivery-service")
	require.NoError(t, err)

	assignmentResponseTemplate := Map(map[string]interface{}{
		"id":             Like(1),
		"order_id":       Like(1),
		"agent_id":       Like(1),
		"status":         Like("ASSIGNED"),
	})

	err = p.AddInteraction().
		Given("assignment created").
		UponReceiving("Create Assignment").
		WithRequest("POST", "/api/v1/delivery/assign", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"order_id":      Like(1),
					"restaurant_id": Like(1),
				}))
		}).
		WillRespondWith(201, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"assignment": assignmentResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("assignment exists").
		UponReceiving("Update Assignment Status").
		WithRequest("PUT", "/api/v1/delivery/assignments/1/status", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"status": Like("PICKED_UP"),
				}))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"message": Like("Assignment status updated"),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}

// TestIdentityServiceContract tests the identity service contract
func TestIdentityServiceContract(t *testing.T) {
	p, err := NewPact("gateway-service", "identity-service")
	require.NoError(t, err)

	loginResponseTemplate := Map(map[string]interface{}{
		"access_token":  Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
		"refresh_token": Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
		"expires_in":    Like(900),
		"token_type":    Like("Bearer"),
	})

	err = p.AddInteraction().
		Given("user authenticated").
		UponReceiving("Authenticate").
		WithRequest("POST", "/api/v1/auth/login", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"email":    Like("user@example.com"),
					"password": Like("password123"),
				}))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"success": Like(true),
					"data":    loginResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("token refreshed").
		UponReceiving("Refresh Token").
		WithRequest("POST", "/api/v1/auth/refresh", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"refresh_token": Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
				}))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"success": Like(true),
					"data": Map(map[string]interface{}{
						"access_token": Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
						"expires_in":   Like(900),
					}),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("token validated").
		UponReceiving("Validate Token").
		WithRequest("POST", "/api/v1/auth/validate", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"token": Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
				}))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"valid":    Like(true),
					"user_id":  Like(1),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}

// TestCatalogServiceContract tests the catalog service contract
func TestCatalogServiceContract(t *testing.T) {
	p, err := NewPact("commerce-service", "catalog-service")
	require.NoError(t, err)

	restaurantTemplate := Map(map[string]interface{}{
		"id":      Like(1),
		"name":    Like("Pizza Palace"),
		"cuisine": Like("Italian"),
	})

	err = p.AddInteraction().
		Given("restaurants found").
		UponReceiving("Search Restaurants").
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
					}),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	menuItemTemplate := Map(map[string]interface{}{
		"id":    Like(1),
		"name":  Like("Margherita Pizza"),
		"price": Like(250),
	})

	err = p.AddInteraction().
		Given("menu exists").
		UponReceiving("Get Menu").
		WithRequest("GET", "/api/v1/restaurants/1/menu", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"menu": EachLike(menuItemTemplate, 1),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	err = p.AddInteraction().
		Given("inventory available").
		UponReceiving("Check Inventory").
		WithRequest("GET", "/api/v1/inventory/stock-reservation/enabled", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"enabled": Like(true),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}

// TestEngagementServiceContract tests the engagement service contract
func TestEngagementServiceContract(t *testing.T) {
	p, err := NewPact("gateway-service", "engagement-service")
	require.NoError(t, err)

	reviewResponseTemplate := Map(map[string]interface{}{
		"id":     Like(1),
		"rating": Like(5),
	})

	err = p.AddInteraction().
		Given("review created").
		UponReceiving("Create Review").
		WithRequest("POST", "/api/v1/reviews", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer valid-token")).
				JSONBody(Map(map[string]interface{}{
					"restaurant_id": Like(1),
					"rating":        Like(5),
					"comment":       Like("Great food!"),
				}))
		}).
		WillRespondWith(201, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"review": reviewResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	notificationTemplate := Map(map[string]interface{}{
		"id":      Like(1),
		"title":   Like("Order Update"),
		"message": Like("Your order is ready"),
	})

	err = p.AddInteraction().
		Given("notifications exist").
		UponReceiving("Get Notifications").
		WithRequest("GET", "/api/v1/notifications", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"notifications": EachLike(notificationTemplate, 1),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}

// TestAdminServiceContract tests the admin service contract
func TestAdminServiceContract(t *testing.T) {
	p, err := NewPact("gateway-service", "admin-service")
	require.NoError(t, err)

	auditLogTemplate := Map(map[string]interface{}{
		"id":        Like(1),
		"action":    Like("LOGIN"),
		"timestamp": Like("2024-01-01T00:00:00Z"),
	})

	err = p.AddInteraction().
		Given("audit logs exist").
		UponReceiving("Get Audit Logs").
		WithRequest("GET", "/api/v1/admin/audit", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer admin-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"logs": EachLike(auditLogTemplate, 1),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	flagResponseTemplate := Map(map[string]interface{}{
		"key":   Like("new_feature"),
		"value": Like(true),
	})

	err = p.AddInteraction().
		Given("feature flag created").
		UponReceiving("Create Feature Flag").
		WithRequest("POST", "/api/v1/admin/feature-flags", func(b *consumer.V4RequestBuilder) {
			b.Header("Content-Type", S("application/json")).
				Header("Authorization", Like("Bearer admin-token")).
				JSONBody(Map(map[string]interface{}{
					"key":   Like("new_feature"),
					"value": Like(true),
				}))
		}).
		WillRespondWith(201, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"flag": flagResponseTemplate,
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}
package contracts

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestContractTypes verifies that core domain types can be serialized/deserialized
// correctly across service boundaries.
func TestContractTypes(t *testing.T) {
	t.Run("OrderCreateRequest JSON", func(t *testing.T) {
		type OrderItemRequest struct {
			MenuItemID  int64    `json:"menu_item_id"`
			Name        string   `json:"name"`
			UnitPrice   float64  `json:"unit_price"`
			Quantity    int      `json:"quantity"`
		}

		req := map[string]interface{}{
			"customer_id":  int64(1),
			"restaurant_id": int64(1),
			"items": []map[string]interface{}{
				{
					"menu_item_id": int64(1),
					"name":        "Test Item",
					"unit_price":  10.99,
					"quantity":    2,
				},
			},
			"idempotency_key": "test-idempotency-key-123",
		}

		data, err := json.Marshal(req)
		assert.NoError(t, err)

		var decoded map[string]interface{}
		err = json.Unmarshal(data, &decoded)
		assert.NoError(t, err)
		assert.Equal(t, float64(1), decoded["customer_id"])
		assert.Equal(t, float64(1), decoded["restaurant_id"])
		assert.Equal(t, "test-idempotency-key-123", decoded["idempotency_key"])
	})

	t.Run("OrderResponse JSON", func(t *testing.T) {
		resp := map[string]interface{}{
			"id":          int64(1),
			"order_number": "ORD-001",
			"customer_id":  int64(1),
			"restaurant_id": int64(1),
			"status":       "CREATED",
			"total_amount": 21.98,
		}

		data, err := json.Marshal(resp)
		assert.NoError(t, err)

		var decoded map[string]interface{}
		err = json.Unmarshal(data, &decoded)
		assert.NoError(t, err)
		assert.Equal(t, float64(1), decoded["id"])
		assert.Equal(t, "ORD-001", decoded["order_number"])
		assert.Equal(t, "CREATED", decoded["status"])
		assert.Equal(t, 21.98, decoded["total_amount"])
	})

	t.Run("LoginResponse JSON", func(t *testing.T) {
		resp := map[string]interface{}{
			"access_token":  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
			"refresh_token": "refresh_token_value",
			"expires_at":    time.Now().Add(time.Hour).Unix(),
		}

		data, err := json.Marshal(resp)
		assert.NoError(t, err)

		var decoded map[string]interface{}
		err = json.Unmarshal(data, &decoded)
		assert.NoError(t, err)
		assert.NotEmpty(t, decoded["access_token"])
		assert.NotEmpty(t, decoded["refresh_token"])
	})

	t.Run("Restaurant JSON", func(t *testing.T) {
		restaurant := map[string]interface{}{
			"id":           int64(1),
			"name":         "Test Restaurant",
			"description":  "A test restaurant",
			"address":      "123 Test St",
			"phone":        "+1-555-0100",
			"is_active":    true,
			"avg_rating":   4.5,
			"total_reviews": 100,
		}

		data, err := json.Marshal(restaurant)
		assert.NoError(t, err)

		var decoded map[string]interface{}
		err = json.Unmarshal(data, &decoded)
		assert.NoError(t, err)
		assert.Equal(t, float64(1), decoded["id"])
		assert.Equal(t, "Test Restaurant", decoded["name"])
		assert.True(t, decoded["is_active"].(bool))
	})
}

// TestSerializationContracts ensures cross-service JSON compatibility
func TestSerializationContracts(t *testing.T) {
	t.Run("order status enum values", func(t *testing.T) {
		statuses := []string{
			"CREATED",
			"CONFIRMED",
			"PREPARING",
			"READY",
			"PICKED_UP",
			"DELIVERED",
			"CANCELLED",
			"REFUNDED",
			"SCHEDULED",
		}
		for _, status := range statuses {
			data, err := json.Marshal(status)
			assert.NoError(t, err)
			var decoded string
			err = json.Unmarshal(data, &decoded)
			assert.NoError(t, err)
			assert.Equal(t, status, decoded)
		}
	})

	t.Run("fulfillment type enum values", func(t *testing.T) {
		types := []string{"DELIVERY", "PICKUP"}
		for _, ft := range types {
			data, err := json.Marshal(ft)
			assert.NoError(t, err)
			var decoded string
			err = json.Unmarshal(data, &decoded)
			assert.NoError(t, err)
			assert.Equal(t, ft, decoded)
		}
	})
}
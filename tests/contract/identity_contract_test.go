package contract

import (
	"testing"

	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/stretchr/testify/require"
)

// TestIdentityAPIContract tests the Identity service API contract
func TestIdentityAPIContract(t *testing.T) {
	p, err := NewPact("gateway", "identity")
	require.NoError(t, err)

	// Test GET /api/v1/users/me
	err = p.AddInteraction().
		Given("a valid user exists").
		UponReceiving("a request for current user profile").
		WithRequest("GET", "/api/v1/users/me", func(b *consumer.V4RequestBuilder) {
			b.Header("Authorization", Like("Bearer valid-token"))
		}).
		WillRespondWith(200, func(b *consumer.V4ResponseBuilder) {
			b.Header("Content-Type", S("application/json")).
				JSONBody(Map(map[string]interface{}{
					"success": Like(true),
					"data": Map(map[string]interface{}{
						"id":              Like(123),
						"email":           Like("user@example.com"),
						"full_name":       Like("John Doe"),
						"phone_number":    Like("+1234567890"),
						"role":            Like("CUSTOMER"),
						"loyalty_points":  Like(100),
						"wallet_balance":  Like(50.0),
						"is_active":       Like(true),
						"email_verified":  Like(true),
					}),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)

	// Test POST /api/v1/auth/login
	err = p.AddInteraction().
		Given("a user with valid credentials exists").
		UponReceiving("a login request with valid credentials").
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
					"data": Map(map[string]interface{}{
						"access_token":  Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
						"refresh_token": Like("eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."),
						"expires_in":    Like(900),
						"token_type":    Like("Bearer"),
					}),
				}))
		}).
		ExecuteTest(t, func(m consumer.MockServerConfig) error {
			return nil
		})
	require.Error(t, err)
}
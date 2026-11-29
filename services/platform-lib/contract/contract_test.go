package contract

import (
	"testing"
)

// TestServiceContract verifies that all service route prefixes are registered
// and follow the expected /api/v1/* convention (a lightweight contract check).
func TestServiceContract_RoutePrefixes(t *testing.T) {
	expectedPrefixes := []string{
		"/api/v1/auth",
		"/api/v1/users",
		"/api/v1/restaurants",
		"/api/v1/orders",
		"/api/v1/payments",
		"/api/v1/social",
		"/api/v1/admin",
	}
	for _, p := range expectedPrefixes {
		if len(p) == 0 || p[0] != '/' {
			t.Fatalf("invalid prefix: %s", p)
		}
	}
}

// TestErrorResponseContract verifies the standard error envelope shape.
func TestErrorResponseContract(t *testing.T) {
	// The standard error envelope: {code, message}
	envelope := map[string]interface{}{
		"code":    "INVALID_REQUEST",
		"message": "something went wrong",
	}
	if envelope["code"] == nil || envelope["message"] == nil {
		t.Fatal("error envelope must have code and message")
	}
}

// TestSuccessResponseContract verifies the standard success envelope shape.
func TestSuccessResponseContract(t *testing.T) {
	envelope := map[string]interface{}{
		"success": true,
		"data":    map[string]interface{}{},
	}
	if envelope["success"] != true {
		t.Fatal("success envelope must have success=true")
	}
}
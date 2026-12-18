package routes

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Regression: gateway upstreams were hardcoded Kubernetes DNS names, making
// local/CI E2E impossible; they must be env-overridable with k8s defaults.
func TestUpstreamURL_EnvOverride(t *testing.T) {
	t.Setenv("IDENTITY_SERVICE_URL", "http://127.0.0.1:8107")
	assert.Equal(t, "http://127.0.0.1:8107", upstreamURL("IDENTITY_SERVICE_URL", "http://identity-service:8080"))
	assert.Equal(t, []string{"http://127.0.0.1:8107"}, serviceUpstreams("IDENTITY_SERVICE_URL", "http://identity-service:8080"))
}

func TestUpstreamURL_DefaultWhenUnset(t *testing.T) {
	t.Setenv("IDENTITY_SERVICE_URL", "")
	assert.Equal(t, "http://identity-service:8080", upstreamURL("IDENTITY_SERVICE_URL", "http://identity-service:8080"))
}

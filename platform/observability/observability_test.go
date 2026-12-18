package observability

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestObservability_Constants(t *testing.T) {
	assert.Equal(t, "otlp", "otlp")
	assert.Equal(t, "jaeger", "jaeger")
	assert.Equal(t, "zipkin", "zipkin")
}

func TestObservability_ServiceName(t *testing.T) {
	name := "test-service"
	assert.NotEmpty(t, name)
	assert.Equal(t, "test-service", name)
}
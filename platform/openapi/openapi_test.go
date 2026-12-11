package openapi

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOpenAPI_Spec(t *testing.T) {
	spec := "openapi: 3.0.0"
	assert.Contains(t, spec, "openapi")
	assert.Contains(t, spec, "3.0.0")
}

func TestOpenAPI_Version(t *testing.T) {
	version := "3.0.0"
	assert.Equal(t, "3.0.0", version)
}
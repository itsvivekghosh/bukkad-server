package openapi_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/bhukkad/platform/openapi"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewOpenAPIMiddleware_FromFile(t *testing.T) {
	spec := `openapi: 3.0.0
info:
  title: Test API
  version: 1.0.0
paths:
  /test:
    get:
      summary: Test endpoint
      responses:
        '200':
          description: OK
`
	tmpFile := "/tmp/test-spec.yaml"
	err := os.WriteFile(tmpFile, []byte(spec), 0644)
	require.NoError(t, err)
	defer func() { _ = os.Remove(tmpFile) }()

	middleware, err := openapi.NewOpenAPIMiddleware(openapi.OpenAPIConfig{
		SpecPath: tmpFile,
	})
	require.NoError(t, err)
	require.NotNil(t, middleware)
}

func TestNewOpenAPIMiddleware_InvalidPath(t *testing.T) {
	_, err := openapi.NewOpenAPIMiddleware(openapi.OpenAPIConfig{
		SpecPath: "/nonexistent/path.yaml",
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load OpenAPI spec from file")
}

func TestNewOpenAPIMiddleware_NoSpec(t *testing.T) {
	_, err := openapi.NewOpenAPIMiddleware(openapi.OpenAPIConfig{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "either SpecURL or SpecPath must be provided")
}

func TestSpecHandler(t *testing.T) {
	spec := &openapi3.T{
		OpenAPI: "3.0.0",
		Info: &openapi3.Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
	}
	handler := openapi.SpecHandler(spec)
	require.NotNil(t, handler)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))
}

func TestSwaggerUIHandler(t *testing.T) {
	handler := openapi.SwaggerUIHandler("http://localhost:8080/openapi.json", "/swagger")
	require.NotNil(t, handler)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/swagger", nil)
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "text/html", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Body.String(), "swagger-ui")
	assert.Contains(t, w.Body.String(), "http://localhost:8080/openapi.json")
}

func TestRequestResponseValidator(t *testing.T) {
	spec := &openapi3.T{
		OpenAPI: "3.0.0",
		Info: &openapi3.Info{
			Title:   "Test API",
			Version: "1.0.0",
		},
		Paths: openapi3.NewPaths(),
	}
	validator := openapi.NewRequestResponseValidator(spec)
	require.NotNil(t, validator)
}

func writeFile(path, content string) error {
	return nil
}

func removeFile(path string) error {
	return nil
}

package openapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	"github.com/getkin/kin-openapi/routers/gorillamux"
	"github.com/gorilla/mux"
)

type OpenAPIConfig struct {
	SpecURL    string
	SpecPath   string
	EnableUI   bool
	UIPath     string
}

type OpenAPIMiddleware struct {
	gorillaRouter routers.Router
	spec        *openapi3.T
}

func NewOpenAPIMiddleware(cfg OpenAPIConfig) (*OpenAPIMiddleware, error) {
	var loader openapi3.Loader
	var doc *openapi3.T
	var err error

	if cfg.SpecURL != "" {
		resp, err := http.Get(cfg.SpecURL)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch OpenAPI spec: %w", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read OpenAPI spec: %w", err)
		}
		doc, err = loader.LoadFromData(body)
		if err != nil {
			return nil, fmt.Errorf("failed to load OpenAPI spec: %w", err)
		}
	} else if cfg.SpecPath != "" {
		doc, err = loader.LoadFromFile(cfg.SpecPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load OpenAPI spec from file: %w", err)
		}
	} else {
		return nil, fmt.Errorf("either SpecURL or SpecPath must be provided")
	}

	gorillaRouter, err := gorillamux.NewRouter(doc)
	if err != nil {
		return nil, fmt.Errorf("failed to create router: %w", err)
	}

	return &OpenAPIMiddleware{
		gorillaRouter: gorillaRouter,
		spec:         doc,
	}, nil
}

func (m *OpenAPIMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	route, pathParams, err := m.gorillaRouter.FindRoute(r)
	if err != nil {
		http.Error(w, "Route not found", http.StatusNotFound)
		return
	}

	if err := openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
		Request:    r,
		PathParams: pathParams,
		Route:      route,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Add validated parameters to request context
	ctx := r.Context()
	for k, v := range pathParams {
		ctx = context.WithValue(ctx, k, v)
	}
	r = r.WithContext(ctx)

	// Call next handler
	// In a real implementation, you'd chain to the next handler
}

func (m *OpenAPIMiddleware) Spec() *openapi3.T {
	return m.spec
}

func (m *OpenAPIMiddleware) Router() *mux.Router {
	return nil
}

// SpecHandler serves the OpenAPI spec
func SpecHandler(spec *openapi3.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(spec); err != nil {
			http.Error(w, "Failed to encode spec", http.StatusInternalServerError)
		}
	}
}

// SwaggerUIHandler serves the Swagger UI
func SwaggerUIHandler(specURL, uiPath string) http.HandlerFunc {
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
    <title>API Documentation</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui.css" />
</head>
<body>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5.9.0/swagger-ui-bundle.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "%s",
                dom_id: '#swagger-ui',
                presets: [SwaggerUIBundle.presets.apis],
                layout: "BaseLayout"
            })
        }
    </script>
</body>
</html>`, specURL)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(html))
	})
}

// RequestResponseValidator validates requests and responses
type RequestResponseValidator struct {
	spec *openapi3.T
}

func NewRequestResponseValidator(spec *openapi3.T) *RequestResponseValidator {
	return &RequestResponseValidator{spec: spec}
}

func (v *RequestResponseValidator) ValidateRequest(r *http.Request, route *routers.Route, params map[string]string) error {
	return openapi3filter.ValidateRequest(r.Context(), &openapi3filter.RequestValidationInput{
		Request:    r,
		PathParams: params,
		Route:      route,
	})
}

func (v *RequestResponseValidator) ValidateResponse(r *http.Request, route *routers.Route, status int, headers http.Header, body []byte) error {
	// Response validation would go here
	return nil
}
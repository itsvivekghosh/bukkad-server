// Package openapi provides a lightweight, framework-agnostic OpenAPI 3.0
// document builder. Services wire the returned Document onto their own router
// (e.g. serve it as JSON at /openapi.json and render /docs with Swagger UI).
package openapi

// Info describes the API metadata.
type Info struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

// PathItem describes a single path's operations.
type PathItem struct {
	Summary     string               `json:"summary,omitempty"`
	Description string               `json:"description,omitempty"`
	Tags        []string             `json:"tags,omitempty"`
	Responses   map[string]*Response `json:"responses"`
}

// Response describes a single response.
type Response struct {
	Description string `json:"description"`
}

// Document is a minimal OpenAPI 3.0 document.
type Document struct {
	OpenAPI string                          `json:"openapi"`
	Info    Info                            `json:"info"`
	Servers []map[string]string             `json:"servers,omitempty"`
	Paths   map[string]map[string]*PathItem `json:"paths"`
}

// NewDocument creates an empty OpenAPI document.
func NewDocument(info Info) *Document {
	return &Document{
		OpenAPI: "3.0.3",
		Info:    info,
		Paths:   make(map[string]map[string]*PathItem),
	}
}

// Add registers an operation for method+path.
func (d *Document) Add(path, method, summary string, tags []string, responses map[string]*Response) {
	if d.Paths[path] == nil {
		d.Paths[path] = make(map[string]*PathItem)
	}
	item := &PathItem{Summary: summary, Tags: tags, Responses: responses}
	if item.Responses == nil {
		item.Responses = map[string]*Response{"200": {Description: "OK"}}
	}
	d.Paths[path][lowerMethod(method)] = item
}

func lowerMethod(m string) string {
	switch m {
	case "GET":
		return "get"
	case "POST":
		return "post"
	case "PUT":
		return "put"
	case "PATCH":
		return "patch"
	case "DELETE":
		return "delete"
	default:
		return m
	}
}

// SwaggerHTML returns a self-contained Swagger UI page that loads the spec from
// the given URL (default "/openapi.json").
func SwaggerHTML(title, specURL string) string {
	if specURL == "" {
		specURL = "/openapi.json"
	}
	return `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>` + title + ` - API Docs</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: '` + specURL + `',
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis],
      });
    };
  </script>
</body>
</html>`
}
package middleware

import (
	"fmt"
	"net/http"
	"net/url"
	"runtime"
	"strings"

	"github.com/bhukkad/platform/logger"
	"github.com/gofiber/fiber/v2"
)

// AuditConfig configures automatic audit logging for state-changing operations.
type AuditConfig struct {
	// AuditLogger is the platform audit logger used for audit events.
	AuditLogger *logger.AuditLogger
	// StateChangingMethods are HTTP methods considered state-changing.
	// Defaults to POST, PUT, PATCH, DELETE.
	StateChangingMethods []string
	// ExcludedPaths are paths that skip audit logging.
	ExcludedPaths []string
	// ExcludedPathPrefixes are path prefixes that skip audit logging.
	ExcludedPathPrefixes []string
	// ResourceExtractor extracts a resource type + ID from the request path.
	// If nil, defaults to extracting from path segments.
	ResourceExtractor func(c *http.Request) (resourceType, resourceID string)
	// ActorExtractor extracts actor info from the request context.
	// If nil, defaults to X-User-ID and X-Tenant-ID headers.
	ActorExtractor func(c *fiber.Ctx) (actorID, actorType string)
	// Severity for all audit events logged by this middleware.
	Severity string
}

// DefaultAuditConfig returns secure defaults for audit logging.
func DefaultAuditConfig(al *logger.AuditLogger) AuditConfig {
	return AuditConfig{
		AuditLogger: al,
		StateChangingMethods: []string{
			http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
		},
		ExcludedPaths: []string{
			"/health", "/health/live", "/health/ready", "/metrics",
		},
		ExcludedPathPrefixes: []string{"/internal/", "/swagger/", "/openapi/"},
		Severity:             "medium",
	}
}

// AuditMiddleware logs state-changing operations for security auditing.
// It captures actor, resource, action, and outcome for every mutating request.
func AuditMiddleware(cfg AuditConfig) fiber.Handler {
	methods := make(map[string]bool, len(cfg.StateChangingMethods))
	for _, m := range cfg.StateChangingMethods {
		methods[strings.ToUpper(m)] = true
	}

	excludedPaths := make(map[string]bool, len(cfg.ExcludedPaths))
	for _, p := range cfg.ExcludedPaths {
		excludedPaths[p] = true
	}

	sev := cfg.Severity
	if sev == "" {
		sev = "medium"
	}

	return func(c *fiber.Ctx) error {
		// Skip excluded paths
		path := c.Path()
		if excludedPaths[path] {
			return c.Next()
		}
		for _, prefix := range cfg.ExcludedPathPrefixes {
			if strings.HasPrefix(path, prefix) {
				return c.Next()
			}
		}

		// Only audit state-changing methods
		if !methods[strings.ToUpper(c.Method())] {
			return c.Next()
		}

		// Extract actor info
		actorID, actorType := extractActor(cfg, c)

		// Extract resource info
		resourceType, resourceID := extractResource(cfg, c)

		// Execute the handler
		err := c.Next()

		// Log audit event after handler completes
		status := c.Response().StatusCode()
		success := status < 400

		auditCtx := logger.AuditContext{
			ActorID:         actorID,
			ActorType:       actorType,
			ActorIP:         c.IP(),
			ActorUserAgent:  c.Get("User-Agent"),
			ResourceType:    resourceType,
			ResourceID:      resourceID,
			Action:          logger.AuditAction(strings.ToUpper(c.Method())),
			ActionDetails:   fmt.Sprintf("%s %s -> %d", c.Method(), path, status),
			RequestID:       c.Get("X-Request-ID"),
			TraceID:         c.Get("X-Trace-ID"),
			TenantID:        c.Get("X-Tenant-ID"),
			Success:         success,
			ErrorMessage:    "",
			Severity:        sev,
			DataClass:       "internal",
			ComplianceTags:  []string{"audit"},
			Timestamp:       "",
		}

		if !success {
			auditCtx.ErrorMessage = http.StatusText(status)
		}

		// Enrich with code location
		if pc, file, line, ok := runtime.Caller(2); ok {
			auditCtx.FileName = file
			auditCtx.LineNumber = line
			auditCtx.FunctionName = runtime.FuncForPC(pc).Name()
		}

		if cfg.AuditLogger != nil {
			cfg.AuditLogger.LogAudit(c.UserContext(), auditCtx)
		}

		return err
	}
}

// extractActor extracts actor information from the request.
func extractActor(cfg AuditConfig, c *fiber.Ctx) (actorID, actorType string) {
	if cfg.ActorExtractor != nil {
		return cfg.ActorExtractor(c)
	}
	actorID = c.Get("X-User-ID")
	if actorID == "" {
		actorID = c.Get("X-Service-ID")
	}
	if actorID != "" {
		actorType = "user"
		if strings.HasPrefix(actorID, "svc-") {
			actorType = "service"
		}
	} else {
		actorID = "anonymous"
		actorType = "system"
	}
	return actorID, actorType
}

// extractResource extracts resource type and ID from the request path.
func extractResource(cfg AuditConfig, c *fiber.Ctx) (resourceType, resourceID string) {
	if cfg.ResourceExtractor != nil {
		fiberReq := c.Request()
		httpReq := &http.Request{
			Method:     string(fiberReq.Header.Method()),
			URL:        &url.URL{Path: string(fiberReq.URI().Path())},
			Host:       string(fiberReq.Header.Host()),
			RemoteAddr: c.IP(),
		}
		fiberReq.Header.VisitAll(func(key, value []byte) {
			httpReq.Header.Add(string(key), string(value))
		})
		return cfg.ResourceExtractor(httpReq)
	}

	// Default: extract from path segments like /api/v1/orders/123
	// Returns type="orders", id="123"
	parts := strings.Split(c.Path(), "/")
	for i, part := range parts {
		if part == "" || part == "api" || part == "v1" || part == "v2" || part == "v3" {
			continue
		}
		resourceType = part
		if i+1 < len(parts) && parts[i+1] != "" {
			resourceID = parts[i+1]
		}
		return resourceType, resourceID
	}
	return "unknown", ""
}

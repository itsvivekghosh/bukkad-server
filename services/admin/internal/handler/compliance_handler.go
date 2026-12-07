package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
)

type ComplianceHandler struct {
	service *service.AdminService
	authSvc *auth.AuthService
	metrics interface{}
	tracer  trace.Tracer
}

func NewComplianceHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *ComplianceHandler {
	return &ComplianceHandler{service: svc, authSvc: authSvc, metrics: metrics, tracer: tracer}
}

func (h *ComplianceHandler) RegisterRoutes(router fiber.Router) {
	compliance := router.Group("/compliance")
	// compliance.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	compliance.Get("/audit-logs", h.SearchAuditLogs)
	compliance.Get("/audit-logs/export", h.ExportAuditLogs)
}

func (h *ComplianceHandler) SearchAuditLogs(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "SearchAuditLogs")
	defer span.End()

	var filter model.ComplianceAuditFilter
	if resourceType := c.Query("resourceType"); resourceType != "" {
		filter.Resource = &resourceType
	}
	if action := c.Query("action"); action != "" {
		filter.Action = &action
	}

	logs, total, err := h.service.GetComplianceAuditLogs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": logs, "total": total})
}

func (h *ComplianceHandler) ExportAuditLogs(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ExportAuditLogs")
	defer span.End()

	var filter model.ComplianceAuditFilter
	format := c.Query("format", "json")

	data, err := h.service.ExportAuditLogs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Sign the export
	signature := signExport(string(data))

	if format == "csv" {
		c.Set("Content-Type", "text/csv")
		c.Set("Content-Disposition", "attachment; filename=audit-logs.csv")
	} else {
		c.Set("Content-Type", "application/json")
		c.Set("Content-Disposition", "attachment; filename=audit-logs.json")
	}
	c.Set("X-Export-Signature", signature)
	c.Set("X-Export-Signature-Algorithm", "HmacSHA256")

	return c.Send(data)
}

func signExport(content string) string {
	// In production, use a proper secret from config/secrets manager
	key := []byte("bhukkad-compliance-audit-export-v1")
	h := hmac.New(sha256.New, key)
	h.Write([]byte(content))
	return hex.EncodeToString(h.Sum(nil))
}
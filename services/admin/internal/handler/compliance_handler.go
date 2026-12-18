package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

type ComplianceHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewComplianceHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *ComplianceHandler {
	return &ComplianceHandler{service: svc, tracer: tracer}
}

func (h *ComplianceHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *ComplianceHandler) RegisterRoutes(router fiber.Router) {
	compliance := router.Group("/compliance")
	compliance.Get("/audit-logs", h.SearchAuditLogs)
	compliance.Get("/audit-logs/export", h.ExportAuditLogs)

	// Java-path alias: GET /admin/audit
	adminAlias := router.Group("/admin")
	adminAlias.Get("/audit", h.SearchAuditLogs)
}

func (h *ComplianceHandler) auditFilter(c *fiber.Ctx) model.ComplianceAuditFilter {
	filter := model.ComplianceAuditFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("pageSize", 20),
	}
	if uid := c.Query("user_id"); uid != "" {
		if parsed, err := uuid.Parse(uid); err == nil {
			filter.UserID = &parsed
		}
	}
	if action := c.Query("action"); action != "" {
		filter.Action = &action
	}
	if from := c.Query("from"); from != "" {
		if t, err := time.Parse(time.RFC3339, from); err == nil {
			filter.DateFrom = &t
		}
	}
	if to := c.Query("to"); to != "" {
		if t, err := time.Parse(time.RFC3339, to); err == nil {
			filter.DateTo = &t
		}
	}
	return filter
}

func (h *ComplianceHandler) SearchAuditLogs(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "SearchAuditLogs")
	defer span.End()

	logs, total, err := h.service.GetComplianceAuditLogs(ctx, h.auditFilter(c))
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": logs, "total": total})
}

func (h *ComplianceHandler) ExportAuditLogs(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ExportAuditLogs")
	defer span.End()

	data, err := h.service.ExportAuditLogs(ctx, h.auditFilter(c))
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=audit-logs.csv")
	return c.Status(http.StatusOK).Send(data)
}

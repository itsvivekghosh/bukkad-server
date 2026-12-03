package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DLQHandler struct {
	service   *service.AdminService
	authSvc   *auth.AuthService
	metrics   interface{}
	tracer    trace.Tracer
}

func NewDLQHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *DLQHandler {
	return &DLQHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *DLQHandler) RegisterRoutes(router fiber.Router) {
	// DLQ routes (admin only)
	dlq := router.Group("/dlq")
	// dlq.Use(h.authSvc.AuthMiddleware())
	// dlq.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	dlq.Get("", h.ListDLQEntries)
	dlq.Get("/:id", h.GetDLQEntry)
	dlq.Post("/:id/retry", h.RetryDLQEntry)
	dlq.Post("/:id/resolve", h.ResolveDLQEntry)
	dlq.Post("/:id/discard", h.DiscardDLQEntry)
}

func (h *DLQHandler) ListDLQEntries(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListDLQEntries")
	defer span.End()

	var filter model.DLQFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	entries, total, err := h.service.ListDLQEntries(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  entries,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *DLQHandler) GetDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetDLQEntry")
	defer span.End()

	entry, err := h.service.GetDLQEntry(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if entry == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "DLQ entry not found"})
	}

	return c.Status(http.StatusOK).JSON(entry)
}

func (h *DLQHandler) RetryDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "RetryDLQEntry")
	defer span.End()

	var req model.DLQRetryRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if req.MaxRetries != nil {
		entry, err := h.service.GetDLQEntry(c.Context(), id)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		if entry != nil {
			entry.MaxRetries = *req.MaxRetries
			if err := h.service.UpdateDLQEntry(c.Context(), entry); err != nil {
				return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}
	}

	err = h.service.RetryDLQEntry(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry queued for retry"})
}

func (h *DLQHandler) ResolveDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ResolveDLQEntry")
	defer span.End()

	var req model.DLQResolveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	claims := c.Locals("claims")
	userClaims := claims.(*jwt.Claims)
	resolvedBy, _ := uuid.Parse(userClaims.UserID)

	if req.Action != "retry" && req.Action != "discard" && req.Action != "resolve" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid action, must be: retry, discard, or resolve"})
	}

	switch req.Action {
	case "retry":
		if req.MaxRetries != nil {
			entry, err := h.service.GetDLQEntry(c.Context(), id)
			if err != nil {
				return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
			if entry != nil {
				entry.MaxRetries = *req.MaxRetries
				if err := h.service.UpdateDLQEntry(c.Context(), entry); err != nil {
					return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
				}
			}
		}
		err = h.service.RetryDLQEntry(ctx, id)
	case "discard":
		err = h.service.DiscardDLQEntry(ctx, id, uuid.MustParse(userClaims.UserID), req.Notes)
	case "resolve":
		err = h.service.ResolveDLQEntry(ctx, id, resolvedBy, req.Notes)
	}

	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry " + req.Action + "ed successfully"})
}

func (h *DLQHandler) DiscardDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "DiscardDLQEntry")
	defer span.End()

	var req model.DLQResolveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	claims := c.Locals("claims")
	userClaims := claims.(*jwt.Claims)
	resolvedBy, _ := uuid.Parse(userClaims.UserID)

	err = h.service.DiscardDLQEntry(ctx, id, resolvedBy, req.Notes)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry discarded successfully"})
}
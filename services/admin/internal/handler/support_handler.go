package handler

import (
	"net/http"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// SupportHandler exposes dispute resolution and support ticket endpoints.
type SupportHandler struct {
	svc     *service.SupportService
	authSvc *auth.AuthService
	metrics interface{}
	tracer  trace.Tracer
}

func NewSupportHandler(svc *service.SupportService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *SupportHandler {
	return &SupportHandler{
		svc:     svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *SupportHandler) RegisterRoutes(router fiber.Router) {
	protected := router.Group("")
	// protected.Use(h.authSvc.AuthMiddleware())

	// Customer-facing dispute routes.
	disputes := protected.Group("/disputes")
	disputes.Post("", h.FileDispute)
	disputes.Get("/mine", h.ListMyDisputes)

	// Admin dispute routes.
	adminDisputes := protected.Group("/admin/disputes")
	// adminDisputes.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin", "moderator"))
	adminDisputes.Get("", h.ListDisputes)
	adminDisputes.Get("/:id", h.GetDispute)
	adminDisputes.Post("/resolve/:id", h.ResolveDispute)
	adminDisputes.Post("/auto-resolve", h.AutoResolve)

	// Customer-facing support ticket routes.
	tickets := protected.Group("/support/tickets")
	tickets.Post("", h.FileDispute)
	tickets.Get("", h.ListMyDisputes)

	// Admin support ticket routes.
	adminTickets := protected.Group("/admin/support/tickets")
	// adminTickets.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin", "support"))
	adminTickets.Get("", h.ListTickets)
	adminTickets.Put("/:id/status", h.UpdateTicketStatus)
	adminTickets.Get("/:id/sla", h.GetTicketSLA)
}

func (h *SupportHandler) FileDispute(c *fiber.Ctx) error {
	var req struct {
		OrderID          string `json:"order_id" binding:"required"`
		Type             string `json:"type" binding:"required"`
		CustomerEvidence string `json:"customer_evidence" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	customerID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "authenticated customer required"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "FileDispute")
	defer span.End()

	dispute, err := h.svc.FileDispute(ctx, customerID, req.OrderID, model.DisputeRequest{
		Type:             req.Type,
		CustomerEvidence: req.CustomerEvidence,
	})
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(dispute)
}

func (h *SupportHandler) ListMyDisputes(c *fiber.Ctx) error {
	customerID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "authenticated customer required"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ListMyDisputes")
	defer span.End()

	disputes, err := h.svc.ListDisputesForCustomer(ctx, customerID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(disputes)
}

func (h *SupportHandler) ListDisputes(c *fiber.Ctx) error {
	var filter model.DisputeFilter
	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}
	if v := c.Query("type"); v != "" {
		filter.Type = &v
	}
	if v := c.Query("customer_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer_id"})
		}
		filter.CustomerID = &id
	}
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := tracing.StartSpan(c.Context(), "ListDisputes")
	defer span.End()

	disputes, total, err := h.svc.ListDisputesForAdmin(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": disputes, "total": total, "page": filter.Page, "size": filter.PageSize})
}

func (h *SupportHandler) GetDispute(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid dispute id"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetDispute")
	defer span.End()

	dispute, err := h.svc.GetDispute(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if dispute == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "dispute not found"})
	}
	return c.Status(http.StatusOK).JSON(dispute)
}

func (h *SupportHandler) ResolveDispute(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid dispute id"})
	}

	var req model.DisputeResolveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ResolveDispute")
	defer span.End()

	dispute, err := h.svc.ManualResolve(ctx, adminIDFromContext(c), id, req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dispute)
}

func (h *SupportHandler) AutoResolve(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "AutoResolve")
	defer span.End()

	resolved, err := h.svc.TriggerAutoResolution(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"resolved": resolved})
}

func (h *SupportHandler) CreateTicket(c *fiber.Ctx) error {
	var req model.SupportTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	customerID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "authenticated customer required"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateTicket")
	defer span.End()

	ticket, err := h.svc.CreateTicket(ctx, customerID, req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(ticket)
}

func (h *SupportHandler) ListMyTickets(c *fiber.Ctx) error {
	customerID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "authenticated customer required"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ListMyTickets")
	defer span.End()

	tickets, err := h.svc.ListCustomerTickets(ctx, customerID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(tickets)
}

func (h *SupportHandler) ListTickets(c *fiber.Ctx) error {
	var filter model.SupportTicketFilter
	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}
	if v := c.Query("priority"); v != "" {
		filter.Priority = &v
	}
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := tracing.StartSpan(c.Context(), "ListTickets")
	defer span.End()

	tickets, total, err := h.svc.ListAllTickets(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": tickets, "total": total, "page": filter.Page, "size": filter.PageSize})
}

func (h *SupportHandler) UpdateTicketStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid ticket id"})
	}

	var req model.SupportTicketUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "UpdateTicketStatus")
	defer span.End()

	ticket, err := h.svc.AdminUpdateTicketStatus(ctx, adminIDFromContext(c), id, req.Status, req.ResolutionNotes)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(ticket)
}

func (h *SupportHandler) GetTicketSLA(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid ticket id"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetTicketSLA")
	defer span.End()

	breached, remaining, deadline, err := h.svc.TicketSLAStatus(ctx, id, time.Now().UTC())
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"breached":  breached,
		"remaining": remaining.String(),
		"deadline":  deadline,
	})
}

func customerIDFromContext(c *fiber.Ctx) (uuid.UUID, bool) {
	v := c.Locals("claims")
	if v == nil {
		return uuid.Nil, false
	}
	claims, ok := v.(*jwt.Claims)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

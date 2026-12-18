package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

type SupportHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewSupportHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *SupportHandler {
	return &SupportHandler{service: svc, tracer: tracer}
}

func (h *SupportHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *SupportHandler) RegisterRoutes(router fiber.Router) {
	support := router.Group("/support/admin/tickets")
	support.Get("", h.ListTickets)
	support.Put("/:ticketId/status", h.UpdateTicketStatus)

	// Alias under /admin/support/tickets
	adminSupport := router.Group("/admin/support/tickets")
	adminSupport.Get("", h.ListTickets)
	adminSupport.Put("/:ticketId/status", h.UpdateTicketStatus)
}

func (h *SupportHandler) ListTickets(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListTickets")
	defer span.End()

	filter := model.SupportTicketFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("pageSize", 20),
	}
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}
	if priority := c.Query("priority"); priority != "" {
		filter.Priority = &priority
	}
	if raw := c.Query("customerId"); raw != "" {
		if id, err := uuid.Parse(raw); err == nil {
			filter.CustomerID = &id
		}
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	tickets, total, err := h.service.GetSupportTickets(ctx, filter)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if tickets == nil {
		tickets = []*model.SupportTicket{}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": tickets, "total": total, "page": filter.Page, "size": filter.PageSize})
}

func (h *SupportHandler) UpdateTicketStatus(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "UpdateTicketStatus")
	defer span.End()

	ticketID, err := uuid.Parse(c.Params("ticketId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid ticket ID"})
	}
	var req struct {
		Status          string `json:"status"`
		ResolutionNotes string `json:"resolution_notes"`
		Notes           string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	notes := req.ResolutionNotes
	if notes == "" {
		notes = req.Notes
	}
	ticket, err := h.service.UpdateSupportTicketStatus(ctx, adminIDFromContext(c), ticketID, req.Status, notes)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	return c.Status(http.StatusOK).JSON(ticket)
}

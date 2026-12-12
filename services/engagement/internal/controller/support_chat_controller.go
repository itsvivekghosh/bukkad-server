package controller

import (
	"strconv"

	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type SupportChatController struct {
	service *service.EngagementService
}

func NewSupportChatController(s *service.EngagementService) *SupportChatController {
	return &SupportChatController{service: s}
}

func (c *SupportChatController) RegisterRoutes(api fiber.Router) {
	support := api.Group("/support")

	// Chat rooms
	support.Post("/rooms", c.CreateRoom)
	support.Get("/rooms", c.ListRooms)
	support.Get("/rooms/:id", c.GetRoom)

	// Messages
	support.Post("/rooms/:id/messages", c.SendMessage)
	support.Post("/rooms/:id/messages/attachments", c.AddAttachments)

	// Java-path aliases under /support/chat/*
	chat := api.Group("/support/chat")
	chat.Post("/rooms", c.CreateRoom)
	chat.Get("/rooms", c.ListRooms)
	chat.Get("/rooms/:id", c.GetRoom)
	chat.Post("/rooms/:id/messages", c.SendMessage)
	chat.Get("/rooms/:id/messages", c.GetMessages)
	chat.Post("/messages/:messageId/attachments", c.AddAttachments)
	api.Post("/chat/messages/:messageId/attachments", c.AddAttachments)
	support.Get("/rooms/:id/messages", c.GetMessages)

	// Tickets
	support.Post("/tickets", c.CreateTicket)
	support.Get("/tickets", c.ListTickets)
	support.Get("/tickets/:id", c.GetTicket)
	support.Put("/tickets/:id", c.UpdateTicket)
	support.Post("/tickets/:id/assign", c.AssignTicket)
	support.Post("/tickets/:id/resolve", c.ResolveTicket)
}

// CreateRoom handles POST /api/v1/support/rooms
func (c *SupportChatController) CreateRoom(ctx *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	room, err := c.service.CreateSupportRoom(ctx.Context(), req.UserID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(room)
}

// ListRooms handles GET /api/v1/support/rooms
func (c *SupportChatController) ListRooms(ctx *fiber.Ctx) error {
	userID := ctx.Query("user_id")
	rooms, err := c.service.ListSupportRooms(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"rooms": rooms})
}

// GetRoom handles GET /api/v1/support/rooms/:id
func (c *SupportChatController) GetRoom(ctx *fiber.Ctx) error {
	roomID := ctx.Params("id")
	room, err := c.service.GetSupportRoom(ctx.Context(), roomID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "room not found"})
	}
	return ctx.JSON(room)
}

// SendMessage handles POST /api/v1/support/rooms/:id/messages
func (c *SupportChatController) SendMessage(ctx *fiber.Ctx) error {
	roomID := ctx.Params("id")
	var req struct {
		SenderID string `json:"sender_id" validate:"required"`
		Content  string `json:"content" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if err := c.service.SendSupportMessage(ctx.Context(), roomID, req.SenderID, req.Content); err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "sent"})
}

// GetMessages handles GET /api/v1/support/rooms/:id/messages
func (c *SupportChatController) GetMessages(ctx *fiber.Ctx) error {
	roomID := ctx.Params("id")

	messages, err := c.service.GetSupportMessages(ctx.Context(), roomID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"messages": messages})
}

// CreateTicket handles POST /api/v1/support/tickets
func (c *SupportChatController) CreateTicket(ctx *fiber.Ctx) error {
	var req struct {
		UserID  int64  `json:"user_id" validate:"required"`
		Subject string `json:"subject" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	ticket, err := c.service.CreateSupportTicket(ctx.Context(), int64(req.UserID), req.Subject)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(ticket)
}

// ListTickets handles GET /api/v1/support/tickets
func (c *SupportChatController) ListTickets(ctx *fiber.Ctx) error {
	tickets, err := c.service.ListSupportTickets(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"tickets": tickets})
}

// GetTicket handles GET /api/v1/support/tickets/:id
func (c *SupportChatController) GetTicket(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid ticket ID"})
	}
	ticket, err := c.service.GetSupportTicket(ctx.Context(), id)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(ticket)
}

// UpdateTicket handles PUT /api/v1/support/tickets/:id
func (c *SupportChatController) UpdateTicket(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid ticket ID"})
	}
	var req struct {
		Subject  string `json:"subject"`
		Priority string `json:"priority"`
		Status   string `json:"status"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	ticket, err := c.service.UpdateSupportTicket(ctx.Context(), id, req.Subject, req.Priority, req.Status)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(ticket)
}

// AssignTicket handles POST /api/v1/support/tickets/:id/assign
func (c *SupportChatController) AssignTicket(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid ticket ID"})
	}
	var req struct {
		AssignedTo string `json:"assignedTo"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if req.AssignedTo == "" {
		req.AssignedTo = ctx.Query("assignedTo")
	}
	ticket, err := c.service.AssignSupportTicket(ctx.Context(), id, req.AssignedTo)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(ticket)
}

// ResolveTicket handles POST /api/v1/support/tickets/:id/resolve
func (c *SupportChatController) ResolveTicket(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid ticket ID"})
	}
	ticket, err := c.service.ResolveSupportTicket(ctx.Context(), id)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(ticket)
}

// AddAttachments handles POST /support/chat/messages/:messageId/attachments
// (and the /support/rooms/:id/messages/attachments variant).
func (c *SupportChatController) AddAttachments(ctx *fiber.Ctx) error {
	messageID := ctx.Params("messageId")
	if messageID == "" {
		messageID = ctx.Params("id")
	}
	var req struct {
		Attachments []string `json:"attachments"`
		URLs        []string `json:"urls"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	urls := req.Attachments
	if len(urls) == 0 {
		urls = req.URLs
	}
	if len(urls) == 0 {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "attachments are required"})
	}
	if err := c.service.AddMessageAttachments(ctx.Context(), messageID, urls); err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{"message_id": messageID, "attachments": urls})
}

package controller

import (
	"strings"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type ChatController struct {
	service *service.EngagementService
}

func NewChatController(s *service.EngagementService) *ChatController {
	return &ChatController{service: s}
}

func (c *ChatController) RegisterRoutes(api fiber.Router) {
	chat := api.Group("/chat")
	
	// Chat sessions
	chat.Post("/sessions", c.CreateSession)
	chat.Get("/sessions/:id", c.GetSession)
	chat.Put("/sessions/:id/close", c.CloseSession)
	
	// Messages
	chat.Post("/sessions/:id/messages", c.SendMessage)
	chat.Get("/sessions/:id/messages", c.GetMessages)
	chat.Post("/sessions/:id/messages/attachments", c.AddAttachments)
}

// CreateSession handles POST /api/v1/chat/sessions
func (c *ChatController) CreateSession(ctx *fiber.Ctx) error {
	var req struct {
		UserID       string `json:"user_id" validate:"required"`
		RestaurantID string `json:"restaurant_id" validate:"required"`
		AgentID      string `json:"agent_id"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	session, err := c.service.CreateChatSession(ctx.Context(), req.UserID, req.RestaurantID, req.AgentID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(session)
}

// GetSession handles GET /api/v1/chat/sessions/:id
func (c *ChatController) GetSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("id")
	session, err := c.service.GetChatSession(ctx.Context(), sessionID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "session not found"})
	}
	return ctx.JSON(session)
}

// CloseSession handles PUT /api/v1/chat/sessions/:id/close
func (c *ChatController) CloseSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("id")
	if err := c.service.CloseChatSession(ctx.Context(), sessionID); err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return ctx.Status(404).JSON(fiber.Map{"error": "session not found"})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "session closed"})
}

// SendMessage handles POST /api/v1/chat/sessions/:id/messages
func (c *ChatController) SendMessage(ctx *fiber.Ctx) error {
	var req struct {
		SenderID   string                 `json:"sender_id" validate:"required"`
		SenderType string                 `json:"sender_type" validate:"required"` // user, agent, bot
		Content    string                 `json:"content" validate:"required"`
		Metadata   map[string]interface{} `json:"metadata"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	msg, err := c.service.SendChatMessage(ctx.Context(), ctx.Params("id"), req.SenderID, req.SenderType, req.Content, req.Metadata)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(msg)
}

// GetMessages handles GET /api/v1/chat/sessions/:id/messages
func (c *ChatController) GetMessages(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("id")
	messages, err := c.service.GetChatMessages(ctx.Context(), sessionID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"messages": messages})
}

// AddAttachments handles POST /api/v1/chat/sessions/:id/messages/attachments
func (c *ChatController) AddAttachments(ctx *fiber.Ctx) error {
	var req struct {
		Attachments []string `json:"attachments" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if err := c.service.AddMessageAttachments(ctx.Context(), ctx.Query("message_id"), req.Attachments); err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "attachments added"})
}
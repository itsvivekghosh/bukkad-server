package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	"github.com/bhukkad/engagement/internal/service/ai"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ChatBotController struct {
	service        *service.EngagementService
	supportBot     *ai.SupportBotService
	chatbotStream  *service.ChatbotSSEHandler
}

func NewChatBotController(s *service.EngagementService, bot *ai.SupportBotService, streamHandler *service.ChatbotSSEHandler) *ChatBotController {
	return &ChatBotController{
		service:       s,
		supportBot:    bot,
		chatbotStream: streamHandler,
	}
}

func (c *ChatBotController) RegisterRoutes(api fiber.Router) {
	chatbot := api.Group("/chatbot")
	
	chatbot.Post("/sessions", c.CreateSession)
	chatbot.Get("/sessions/:sessionId", c.GetSession)
	chatbot.Post("/sessions/:sessionId/message", c.SendMessage)
	chatbot.Get("/sessions/:sessionId/stream", c.chatbotStream.HandleSSE)
	chatbot.Post("/sessions/:sessionId/close", c.CloseSession)
}

func (c *ChatBotController) CreateSession(ctx *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	sessionID := "chatbot-" + req.UserID + "-" + generateSessionID()
	
	return ctx.Status(201).JSON(fiber.Map{
		"session_id": sessionID,
		"user_id":    req.UserID,
		"status":     "active",
	})
}

func (c *ChatBotController) GetSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	// Return session info
	return ctx.JSON(fiber.Map{
		"session_id": sessionID,
		"status":     "active",
	})
}

func (c *ChatBotController) SendMessage(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Extract user ID from session or context
	userID := ctx.Query("user_id")
	if userID == "" {
		userID = "anonymous"
	}
	
	// Process message through support bot
	response, err := c.supportBot.ProcessMessage(ctx.Context(), sessionID, userID, req.Message)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	
	return ctx.JSON(fiber.Map{
		"response":    response,
		"session_id":  sessionID,
	})
}

func (c *ChatBotController) CloseSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	// Close session logic
	return ctx.JSON(fiber.Map{"message": "session closed", "session_id": sessionID})
}

func generateSessionID() string {
	return "session-" + uuid.New().String()[:8]
}
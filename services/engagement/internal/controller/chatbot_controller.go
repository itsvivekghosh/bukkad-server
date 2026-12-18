package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	"github.com/bhukkad/engagement/internal/service/ai"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ChatBotController struct {
	service       service.EngagementServiceInterface
	supportBot    ai.SupportBotService
	chatbotStream service.ChatbotSSEHandlerInterface
}

func NewChatBotController(s service.EngagementServiceInterface, bot ai.SupportBotService, streamHandler service.ChatbotSSEHandlerInterface) *ChatBotController {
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
	api.Post("/live/chatbot/sessions/:sessionId/message", c.SendMessage)
}

func (c *ChatBotController) CreateSession(ctx *fiber.Ctx) error {
	var req struct {
		UserID       string `json:"user_id" validate:"required"`
		RestaurantID string `json:"restaurant_id,omitempty"`
		AgentID      string `json:"agent_id,omitempty"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(ctx, 400, err)
	}

	session, err := c.service.CreateChatSession(ctx.Context(), req.UserID, req.RestaurantID, req.AgentID)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}

	return ctx.Status(201).JSON(fiber.Map{
		"session_id":    session.ID,
		"user_id":       session.UserID,
		"restaurant_id": session.RestaurantID,
		"agent_id":      session.AgentID,
		"status":        session.Status,
		"created_at":    session.CreatedAt,
	})
}

func (c *ChatBotController) GetSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	session, err := c.service.GetChatSession(ctx.Context(), sessionID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "session not found"})
	}

	return ctx.JSON(fiber.Map{
		"session_id":    session.ID,
		"user_id":       session.UserID,
		"restaurant_id": session.RestaurantID,
		"agent_id":      session.AgentID,
		"status":        session.Status,
		"created_at":    session.CreatedAt,
		"updated_at":    session.UpdatedAt,
	})
}

func (c *ChatBotController) SendMessage(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(ctx, 400, err)
	}

	// Extract user ID from session or context
	userID := ctx.Query("user_id")
	if userID == "" {
		userID = "anonymous"
	}

	// Process message through support bot
	response, err := c.supportBot.ProcessMessage(ctx.Context(), sessionID, userID, req.Message)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}

	// Also save the message to chat history
	_, err = c.service.SendChatMessage(ctx.Context(), sessionID, userID, "user", req.Message, nil)
	if err != nil {
		// Log but don't fail
	}

	_, err = c.service.SendChatMessage(ctx.Context(), sessionID, "bot", "assistant", response, nil)
	if err != nil {
		// Log but don't fail
	}

	return ctx.JSON(fiber.Map{
		"response":   response,
		"session_id": sessionID,
	})
}

func (c *ChatBotController) CloseSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	if err := c.service.CloseChatSession(ctx.Context(), sessionID); err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{"message": "session closed", "session_id": sessionID})
}

func generateSessionID() string {
	return "session-" + uuid.New().String()[:8]
}

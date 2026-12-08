package controller

import (
	"context"

	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
)

type ChatWebSocketController struct {
	service *service.EngagementService
}

func NewChatWebSocketController(s *service.EngagementService) *ChatWebSocketController {
	return &ChatWebSocketController{
		service: s,
	}
}

func (c *ChatWebSocketController) RegisterRoutes(api fiber.Router) {
	chat := api.Group("/chat")
	
	// WebSocket endpoint
	chat.Get("/ws", websocket.New(c.HandleWebSocket))
	
	// REST endpoints for session management
	chat.Post("/sessions", c.CreateSession)
	chat.Get("/sessions/:sessionId", c.GetSession)
	chat.Post("/sessions/:sessionId/close", c.CloseSession)
	chat.Post("/sessions/:sessionId/messages", c.SendMessage)
	chat.Get("/sessions/:sessionId/messages", c.GetMessages)
}

func (c *ChatWebSocketController) HandleWebSocket(ctx *websocket.Conn) {
	// Get session ID from query params
	sessionID := ctx.Query("session_id")
	userID := ctx.Query("user_id")
	
	if sessionID == "" || userID == "" {
		ctx.WriteJSON(fiber.Map{"error": "session_id and user_id required"})
		ctx.Close()
		return
	}
	
	defer func() {
		ctx.Close()
	}()
	
	// Send welcome message
	ctx.WriteJSON(fiber.Map{
		"type":        "connected",
		"session_id":  sessionID,
		"user_id":     userID,
	})
	
	// Handle messages
	for {
		var msg map[string]interface{}
		if err := ctx.ReadJSON(&msg); err != nil {
			break
		}
		
		msgType, _ := msg["type"].(string)
		switch msgType {
		case "message":
			content, _ := msg["content"].(string)
			if content != "" {
				// Send message through service
				c.service.SendChatMessage(context.Background(), sessionID, userID, "USER", content, nil)
				
				// Echo back
				ctx.WriteJSON(fiber.Map{
					"type":      "message_sent",
					"content":   content,
				})
			}
		case "ping":
			ctx.WriteJSON(fiber.Map{"type": "pong"})
		}
	}
}

func (c *ChatWebSocketController) CreateSession(ctx *fiber.Ctx) error {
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

func (c *ChatWebSocketController) GetSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	session, err := c.service.GetChatSession(ctx.Context(), sessionID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "session not found"})
	}
	return ctx.JSON(session)
}

func (c *ChatWebSocketController) CloseSession(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	err := c.service.CloseChatSession(ctx.Context(), sessionID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "session closed"})
}

func (c *ChatWebSocketController) SendMessage(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	var req struct {
		SenderID   string                 `json:"sender_id" validate:"required"`
		SenderType string                 `json:"sender_type" validate:"required"`
		Content    string                 `json:"content" validate:"required"`
		Metadata   map[string]interface{} `json:"metadata"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	msg, err := c.service.SendChatMessage(ctx.Context(), sessionID, req.SenderID, req.SenderType, req.Content, req.Metadata)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(msg)
}

func (c *ChatWebSocketController) GetMessages(ctx *fiber.Ctx) error {
	sessionID := ctx.Params("sessionId")
	messages, err := c.service.GetChatMessages(ctx.Context(), sessionID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"messages": messages})
}
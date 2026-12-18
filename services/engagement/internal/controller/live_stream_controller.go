package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
)

// SSEBridgeInterface defines the contract for SSE bridges
type SSEBridgeInterface interface {
	SSEHandler() fiber.Handler
}

type LiveStreamController struct {
	service          service.EngagementServiceInterface
	orderSSEBridge   SSEBridgeInterface
	kitchenSSEBridge SSEBridgeInterface
	riderSSEBridge   SSEBridgeInterface
}

func NewLiveStreamController(
	s service.EngagementServiceInterface,
	orderBridge SSEBridgeInterface,
	kitchenBridge SSEBridgeInterface,
	riderBridge SSEBridgeInterface,
) *LiveStreamController {
	return &LiveStreamController{
		service:          s,
		orderSSEBridge:   orderBridge,
		kitchenSSEBridge: kitchenBridge,
		riderSSEBridge:   riderBridge,
	}
}

func (c *LiveStreamController) RegisterRoutes(api fiber.Router) {
	live := api.Group("/live")

	// Chatbot SSE
	live.Get("/chatbot/sessions/:sessionId/stream", c.ChatbotStream)
	live.Get("/stream/:sessionId/messages", c.ChatbotStream)

	// Kitchen SSE
	live.Get("/kitchen/:restaurantId", c.KitchenStream)
	live.Post("/kitchen/:restaurantId/broadcast", c.KitchenBroadcast)

	// Order SSE
	live.Get("/order/:orderId", c.OrderStream)
	live.Get("/order/:orderId/status", c.OrderStream)
	live.Post("/order/:orderId/broadcast", c.OrderBroadcast)

	// Rider SSE
	live.Get("/rider/:agentId", c.RiderStream)
	live.Post("/rider/:agentId/broadcast", c.RiderBroadcast)

	// Stats
	live.Get("/stats/connections", c.GetConnectionStats)
}

func (c *LiveStreamController) ChatbotStream(ctx *fiber.Ctx) error {
	return c.orderSSEBridge.SSEHandler()(ctx)
}

func (c *LiveStreamController) KitchenStream(ctx *fiber.Ctx) error {
	return c.kitchenSSEBridge.SSEHandler()(ctx)
}

func (c *LiveStreamController) KitchenBroadcast(ctx *fiber.Ctx) error {
	restaurantID := ctx.Params("restaurantId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(ctx, 400, err)
	}

	err := c.service.KitchenBroadcast(ctx.Context(), restaurantID, req.Message)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{"message": "broadcast sent"})
}

func (c *LiveStreamController) OrderStream(ctx *fiber.Ctx) error {
	return c.orderSSEBridge.SSEHandler()(ctx)
}

func (c *LiveStreamController) OrderBroadcast(ctx *fiber.Ctx) error {
	orderID := ctx.Params("orderId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(ctx, 400, err)
	}

	err := c.service.OrderBroadcast(ctx.Context(), orderID, req.Message)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{"message": "broadcast sent"})
}

func (c *LiveStreamController) RiderStream(ctx *fiber.Ctx) error {
	return c.riderSSEBridge.SSEHandler()(ctx)
}

func (c *LiveStreamController) RiderBroadcast(ctx *fiber.Ctx) error {
	agentID := ctx.Params("agentId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(ctx, 400, err)
	}

	err := c.service.RiderBroadcast(ctx.Context(), agentID, req.Message)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{"message": "broadcast sent"})
}

func (c *LiveStreamController) GetConnectionStats(ctx *fiber.Ctx) error {
	stats, err := c.service.GetLiveConnectionStats(ctx.Context())
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(stats)
}

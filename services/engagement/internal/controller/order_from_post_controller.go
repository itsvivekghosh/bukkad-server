package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
)

type OrderFromPostController struct {
	service *service.EngagementService
}

func NewOrderFromPostController(s *service.EngagementService) *OrderFromPostController {
	return &OrderFromPostController{service: s}
}

func (c *OrderFromPostController) RegisterRoutes(api fiber.Router) {
	orders := api.Group("/orders")

	orders.Post("/from-post", c.CreateOrderFromPost)
	orders.Get("/from-post/:id", c.GetOrderFromPost)
	orders.Get("/from-post/post/:postId", c.GetOrdersByPost)
	orders.Post("/from-post/:id/cancel", c.CancelOrderFromPost)
}

type CreateOrderFromPostRequest struct {
	PostID          string      `json:"post_id" validate:"required"`
	UserID          string      `json:"user_id" validate:"required"`
	IdempotencyKey  string      `json:"idempotency_key"`
	RestaurantID    string      `json:"restaurant_id" validate:"required"`
	Items           []OrderItem `json:"items" validate:"required"`
	DeliveryAddress string      `json:"delivery_address" validate:"required"`
}

type OrderItem struct {
	MenuItemID string  `json:"menu_item_id" validate:"required"`
	Quantity   int     `json:"quantity" validate:"required,gt=0"`
	Price      float64 `json:"price" validate:"required,gt=0"`
}

func (c *OrderFromPostController) CreateOrderFromPost(ctx *fiber.Ctx) error {
	var req CreateOrderFromPostRequest
	if err := ctx.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(ctx, 400, err)
	}

	input := service.ConversionInput{
		PostID:          req.PostID,
		UserID:          req.UserID,
		IdempotencyKey:  req.IdempotencyKey,
		RestaurantID:    req.RestaurantID,
		Items:           make([]service.OrderItem, len(req.Items)),
		DeliveryAddress: req.DeliveryAddress,
	}

	for i, item := range req.Items {
		input.Items[i] = service.OrderItem{
			MenuItemID: item.MenuItemID,
			Quantity:   item.Quantity,
			Price:      item.Price,
		}
	}

	result, err := c.service.ConvertPostToOrder(ctx.Context(), input)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}

	return ctx.Status(201).JSON(result)
}

func (c *OrderFromPostController) GetOrderFromPost(ctx *fiber.Ctx) error {
	conversionID := ctx.Params("id")
	conversion, err := c.service.GetConversionByID(ctx.Context(), conversionID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "conversion not found"})
	}
	return ctx.JSON(conversion)
}

func (c *OrderFromPostController) GetOrdersByPost(ctx *fiber.Ctx) error {
	postID := ctx.Params("postId")
	conversions, err := c.service.GetConversionsForPost(ctx.Context(), postID)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{"conversions": conversions})
}

func (c *OrderFromPostController) CancelOrderFromPost(ctx *fiber.Ctx) error {
	conversionID := ctx.Params("id")
	if _, err := c.service.GetConversionByID(ctx.Context(), conversionID); err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "conversion not found"})
	}
	if err := c.service.UpdateConversionStatus(ctx.Context(), conversionID, "cancelled"); err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	updated, err := c.service.GetConversionByID(ctx.Context(), conversionID)
	if err != nil {
		return ctx.JSON(fiber.Map{"message": "conversion cancelled", "conversion_id": conversionID})
	}
	return ctx.JSON(fiber.Map{"message": "conversion cancelled", "conversion_id": conversionID, "conversion": updated})
}

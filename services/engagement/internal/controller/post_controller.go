package controller

import (
	"errors"
	"strings"

	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type PostController struct {
	service *service.EngagementService
}

func NewPostController(s *service.EngagementService) *PostController {
	return &PostController{service: s}
}

func (c *PostController) RegisterRoutes(api fiber.Router) {
	social := api.Group("/social")

	// Posts
	social.Post("/posts", c.CreatePost)
	social.Get("/posts/:id", c.GetPost)
	social.Delete("/posts/:id", c.DeletePost)

	// Comments
	social.Post("/posts/:postId/comments", c.AddComment)
	social.Get("/posts/:postId/comments", c.GetComments)

	// Likes
	social.Post("/posts/:postId/like", c.LikePost)
	social.Delete("/posts/:postId/like", c.UnlikePost)

	// Order from post
	social.Post("/posts/:postId/order", c.OrderFromPost)

	// Feed
	social.Get("/posts/restaurant/:restaurantId", c.GetPostsByRestaurant)
	social.Get("/posts/user/:userId", c.GetPostsByUser)
	social.Get("/feed/nearby", c.GetNearbyFeed)
}

// CreatePost handles POST /api/v1/social/posts

// mapPostError maps service errors to HTTP status codes.
func mapPostError(c *fiber.Ctx, err error) error {
	if errors.Is(err, service.ErrNotFound) {
		return c.Status(404).JSON(fiber.Map{"error": "post not found"})
	}
	if errors.Is(err, service.ErrUnauthorized) {
		return c.Status(403).JSON(fiber.Map{"error": "unauthorized"})
	}
	return c.Status(500).JSON(fiber.Map{"error": err.Error()})
}

func (c *PostController) CreatePost(ctx *fiber.Ctx) error {
	var req struct {
		UserID       string   `json:"user_id" validate:"required"`
		Content      string   `json:"content" validate:"required"`
		PostType     string   `json:"post_type"`
		RestaurantID string   `json:"restaurant_id"`
		MediaURLs    []string `json:"media_urls"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if req.UserID == "" || req.Content == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id and content are required"})
	}
	switch req.PostType {
	case "", "TEXT", "IMAGE", "VIDEO":
	default:
		return ctx.Status(400).JSON(fiber.Map{"error": "invalid post_type"})
	}
	for _, u := range req.MediaURLs {
		if strings.Contains(u, "..") {
			return ctx.Status(400).JSON(fiber.Map{"error": "invalid media_url"})
		}
	}

	post, err := c.service.CreatePost(ctx.Context(), req.UserID, req.Content, req.RestaurantID, req.MediaURLs)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(post)
}

// GetPost handles GET /api/v1/social/posts/:id
func (c *PostController) GetPost(ctx *fiber.Ctx) error {
	postID := ctx.Params("id")
	post, err := c.service.GetPost(ctx.Context(), postID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "post not found"})
	}
	return ctx.JSON(post)
}

// DeletePost handles DELETE /api/v1/social/posts/:id
func (c *PostController) DeletePost(ctx *fiber.Ctx) error {
	postID := ctx.Params("id")
	userID := ctx.Query("user_id")
	err := c.service.DeletePost(ctx.Context(), postID, userID)
	if err != nil {
		return mapPostError(ctx, err)
	}
	return ctx.JSON(fiber.Map{"message": "post deleted"})
}

// AddComment handles POST /api/v1/social/posts/:postId/comments
func (c *PostController) AddComment(ctx *fiber.Ctx) error {
	postID := ctx.Params("postId")
	var req struct {
		UserID  string `json:"user_id" validate:"required"`
		Content string `json:"content" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if req.UserID == "" || req.Content == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id and content are required"})
	}

	comment, err := c.service.AddComment(ctx.Context(), postID, req.UserID, req.Content)
	if err != nil {
		return mapPostError(ctx, err)
	}
	return ctx.Status(201).JSON(comment)
}

// GetComments handles GET /api/v1/social/posts/:postId/comments
func (c *PostController) GetComments(ctx *fiber.Ctx) error {
	postID := ctx.Params("postId")
	comments, err := c.service.GetComments(ctx.Context(), postID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"comments": comments})
}

// LikePost handles POST /api/v1/social/posts/:postId/like
func (c *PostController) LikePost(ctx *fiber.Ctx) error {
	postID := ctx.Params("postId")
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.LikePost(ctx.Context(), postID, req.UserID)
	if err != nil {
		return mapPostError(ctx, err)
	}
	return ctx.JSON(fiber.Map{"message": "post liked"})
}

// UnlikePost handles DELETE /api/v1/social/posts/:postId/like
func (c *PostController) UnlikePost(ctx *fiber.Ctx) error {
	postID := ctx.Params("postId")
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.UnlikePost(ctx.Context(), postID, req.UserID)
	if err != nil {
		return mapPostError(ctx, err)
	}
	return ctx.JSON(fiber.Map{"message": "post unliked"})
}

// OrderFromPost handles POST /api/v1/social/posts/:postId/order
func (c *PostController) OrderFromPost(ctx *fiber.Ctx) error {
	postID := ctx.Params("postId")
	userID := ctx.Query("user_id")
	orderID, err := c.service.OrderFromPost(ctx.Context(), postID, userID)
	if err != nil {
		return mapPostError(ctx, err)
	}
	return ctx.JSON(fiber.Map{"order_id": orderID})
}

// GetPostsByRestaurant handles GET /api/v1/social/posts/restaurant/:restaurantId
func (c *PostController) GetPostsByRestaurant(ctx *fiber.Ctx) error {
	restaurantID := ctx.Params("restaurantId")
	posts, err := c.service.GetPostsByRestaurant(ctx.Context(), restaurantID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"posts": posts})
}

// GetPostsByUser handles GET /api/v1/social/posts/user/:userId
func (c *PostController) GetPostsByUser(ctx *fiber.Ctx) error {
	userID := ctx.Params("userId")
	posts, err := c.service.GetPostsByUser(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"posts": posts})
}

// GetNearbyFeed handles GET /api/v1/social/feed/nearby
func (c *PostController) GetNearbyFeed(ctx *fiber.Ctx) error {
	lat := ctx.QueryFloat("lat", 0)
	lng := ctx.QueryFloat("lng", 0)
	radius := ctx.QueryFloat("radius", 5)
	posts, err := c.service.GetNearbyFeed(ctx.Context(), lat, lng, radius)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"posts": posts})
}

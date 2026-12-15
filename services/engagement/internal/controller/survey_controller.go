package controller

import (
	"strings"

	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type SurveyController struct {
	service *service.EngagementService
}

func NewSurveyController(s *service.EngagementService) *SurveyController {
	return &SurveyController{service: s}
}

func (c *SurveyController) RegisterRoutes(api fiber.Router) {
	surveys := api.Group("/surveys")

	surveys.Get("/trending", c.GetTrending)
	surveys.Get("/restaurants/:restaurantId/ratings", c.GetSurveyRatings)
	surveys.Post("/submit", c.SubmitSurvey)
	surveys.Get("/restaurants/:restaurantId/surveys", c.GetRestaurantSurveys)
	surveys.Get("/user/:userId/responses", c.GetUserResponses)

	// Java-path aliases
	api.Get("/restaurants/public/:restaurantId/survey-ratings", c.GetSurveyRatings)
	api.Get("/home/trending", c.GetTrending)
}

func (c *SurveyController) GetTrending(ctx *fiber.Ctx) error {
	posts, err := c.service.GetTrending(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"trending": posts})
}

func (c *SurveyController) GetSurveyRatings(ctx *fiber.Ctx) error {
	restaurantID := ctx.Params("restaurantId")
	ratings, err := c.service.GetSurveyRatings(ctx.Context(), restaurantID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(ratings)
}

func (c *SurveyController) SubmitSurvey(ctx *fiber.Ctx) error {
	var req struct {
		UserID   string                 `json:"user_id" validate:"required"`
		SurveyID string                 `json:"survey_id" validate:"required"`
		Answers  map[string]interface{} `json:"answers" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	response, err := c.service.SubmitSurvey(ctx.Context(), req.UserID, req.SurveyID, req.Answers)
	if err != nil {
		if strings.Contains(err.Error(), "invalid input syntax") || strings.Contains(err.Error(), "invalid survey") {
			return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(response)
}

func (c *SurveyController) GetRestaurantSurveys(ctx *fiber.Ctx) error {
	restaurantID := ctx.Params("restaurantId")
	ratings, err := c.service.GetSurveyRatings(ctx.Context(), restaurantID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"restaurant_id": restaurantID, "reviews": ratings})
}

func (c *SurveyController) GetUserResponses(ctx *fiber.Ctx) error {
	userID := ctx.Params("userId")
	return ctx.JSON(fiber.Map{"user_id": userID, "responses": []interface{}{}})
}

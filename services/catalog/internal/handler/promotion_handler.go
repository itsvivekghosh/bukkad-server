package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.opentelemetry.io/otel/trace"
)

// PromotionServiceInterface defines the subset of CatalogServiceInterface used by PromotionHandler.
type PromotionServiceInterface interface {
	CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	GetPromotion(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error)
	ListPromotions(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error)
	UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error
	DeletePromotion(ctx context.Context, id uuid.UUID) error
	EvaluateBestDiscount(ctx context.Context, req model.PromotionEvaluateRequest) (*model.PromotionDiscountResult, error)
	CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error
	GetPromoBanner(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error)
	UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error
	DeletePromoBanner(ctx context.Context, id uuid.UUID) error
	ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error)
	CreatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error
	ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error)
	GetPricingRule(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error)
	UpdatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error
	DeletePricingRule(ctx context.Context, id uuid.UUID) error
}

// PromotionHandler handles promotion-related HTTP endpoints.
type PromotionHandler struct {
	service     PromotionServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewPromotionHandler creates a new PromotionHandler.
func NewPromotionHandler(svc PromotionServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *PromotionHandler {
	return &PromotionHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *PromotionHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *PromotionHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// CreatePromotion creates a new promotion campaign.
func (h *PromotionHandler) CreatePromotion(c *fiber.Ctx) error {
	var req model.RestaurantPromotion
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "CreatePromotion")
	defer span.End()

	if err := h.service.CreatePromotion(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(req)
}

// ListPromotions returns promotions visible to a restaurant (and global ones).
func (h *PromotionHandler) ListPromotions(c *fiber.Ctx) error {
	restaurantID := uuid.Nil
	if raw := c.Query("restaurant_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
		}
		restaurantID = parsed
	}

	ctx, span := h.startSpan(c.Context(), "ListPromotions")
	defer span.End()

	promotions, err := h.service.ListPromotions(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if promotions == nil {
		promotions = []*model.RestaurantPromotion{}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": promotions})
}

// GetPromotion returns a single promotion.
func (h *PromotionHandler) GetPromotion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetPromotion")
	defer span.End()

	promotion, err := h.service.GetPromotion(ctx, id)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if promotion == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Promotion not found"})
	}
	return c.Status(http.StatusOK).JSON(promotion)
}

// UpdatePromotion updates an existing promotion.
func (h *PromotionHandler) UpdatePromotion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	var req model.RestaurantPromotion
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdatePromotion")
	defer span.End()

	if err := h.service.UpdatePromotion(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeletePromotion deletes a promotion.
func (h *PromotionHandler) DeletePromotion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeletePromotion")
	defer span.End()

	if err := h.service.DeletePromotion(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Promotion deleted"})
}

// EvaluatePromotion returns the best discount for a cart.
func (h *PromotionHandler) EvaluatePromotion(c *fiber.Ctx) error {
	var req model.PromotionEvaluateRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "EvaluatePromotion")
	defer span.End()

	result, err := h.service.EvaluateBestDiscount(ctx, req)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(result)
}

// CreatePromoBanner creates a new promo banner (admin).
func (h *PromotionHandler) CreatePromoBanner(c *fiber.Ctx) error {
	var req model.PromoBanner
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "CreatePromoBanner")
	defer span.End()

	if err := h.service.CreatePromoBanner(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(req)
}

// GetPromoBanner returns a promo banner by ID (admin).
func (h *PromotionHandler) GetPromoBanner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid banner ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetPromoBanner")
	defer span.End()

	banner, err := h.service.GetPromoBanner(ctx, id)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if banner == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Banner not found"})
	}

	return c.Status(http.StatusOK).JSON(banner)
}

// UpdatePromoBanner updates a promo banner (admin).
func (h *PromotionHandler) UpdatePromoBanner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid banner ID"})
	}

	var req model.PromoBanner
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdatePromoBanner")
	defer span.End()

	if err := h.service.UpdatePromoBanner(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(req)
}

// DeletePromoBanner deletes a promo banner (admin).
func (h *PromotionHandler) DeletePromoBanner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid banner ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeletePromoBanner")
	defer span.End()

	if err := h.service.DeletePromoBanner(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Banner deleted"})
}

// ListPromoBanners returns active promo banners (public).
func (h *PromotionHandler) ListPromoBanners(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListPromoBanners")
	defer span.End()

	banners, err := h.service.ListActivePromoBanners(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if banners == nil {
		banners = []*model.PromoBanner{}
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": banners})
}

// CreatePricingRuleHandler creates a pricing rule from query parameters.
func (h *PromotionHandler) CreatePricingRuleHandler(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	name := c.Query("name")
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}
	multiplier, err := decimal.NewFromString(c.Query("multiplier"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid multiplier"})
	}
	if multiplier.LessThan(decimal.NewFromInt(1)) || multiplier.GreaterThan(decimal.NewFromInt(3)) {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "multiplier must be between 1.0 and 3.0"})
	}
	ctx, span := h.startSpan(c.Context(), "CreatePricingRule")
	defer span.End()
	rule := &model.DynamicPricingRule{RestaurantID: restaurantID, Name: name, Multiplier: multiplier, IsActive: true}
	if err := h.service.CreatePricingRule(ctx, rule); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(rule)
}

// ListPricingRulesHandler lists active pricing rules for a restaurant.
func (h *PromotionHandler) ListPricingRulesHandler(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ListPricingRules")
	defer span.End()
	rules, err := h.service.ListPricingRules(ctx, restaurantID)
	if err != nil {
		if contains(err.Error(), "invalid input syntax") {
			return c.Status(http.StatusOK).JSON([]interface{}{})
		}
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(rules)
}

// DeletePricingRuleHandler deactivates/deletes a pricing rule.
func (h *PromotionHandler) DeletePricingRuleHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("ruleId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rule ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeletePricingRule")
	defer span.End()
	if err := h.service.DeletePricingRule(ctx, id); err != nil {
		if contains(err.Error(), "invalid input syntax") {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "pricing rule not found"})
		}
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.SendStatus(http.StatusOK)
}

// UpdatePricingRuleHandler updates a pricing rule.
func (h *PromotionHandler) UpdatePricingRuleHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("ruleId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rule ID"})
	}
	ctx, span := h.startSpan(c.Context(), "UpdatePricingRule")
	defer span.End()
	rule, err := h.service.GetPricingRule(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Pricing rule not found"})
	}
	var body map[string]interface{}
	_ = c.BodyParser(&body)
	if raw, ok := body["startTime"]; ok && raw != nil && raw != "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "startTime is not supported by the Go migration schema"})
	}
	if raw, ok := body["endTime"]; ok && raw != nil && raw != "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "endTime is not supported by the Go migration schema"})
	}
	if name, ok := body["name"].(string); ok && name != "" {
		rule.Name = name
	}
	if raw, ok := body["multiplier"]; ok && raw != nil {
		multiplier := decimal.NewFromFloat(0)
		switch v := raw.(type) {
		case float64:
			multiplier = decimal.NewFromFloat(v)
		case string:
			m, err := decimal.NewFromString(v)
			if err != nil {
				return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid multiplier"})
			}
			multiplier = m
		}
		if multiplier.LessThan(decimal.NewFromInt(1)) || multiplier.GreaterThan(decimal.NewFromInt(3)) {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "multiplier must be between 1.0 and 3.0"})
		}
		rule.Multiplier = multiplier
	}
	if active, ok := body["active"].(bool); ok {
		rule.IsActive = active
	}
	if err := h.service.UpdatePricingRule(ctx, rule); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	updated, err := h.service.GetPricingRule(ctx, id)
	if err != nil {
		return c.Status(http.StatusOK).JSON(rule)
	}
	return c.Status(http.StatusOK).JSON(updated)
}

// GetHappyHour returns active pricing rules for a restaurant.
func (h *PromotionHandler) GetHappyHour(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetHappyHour")
	defer span.End()
	rules, err := h.service.ListPricingRules(ctx, restaurantID)
	if err != nil {
		// Legacy DBs key dynamic_pricing_rules by bigint restaurant_id, so a
		// UUID restaurant filter cannot match; report no active rules rather
		// than a 500 (22P02 invalid input syntax for type bigint).
		if contains(err.Error(), "invalid input syntax") {
			return c.Status(http.StatusOK).JSON(fiber.Map{"restaurantId": restaurantID, "activeRules": []interface{}{}, "happyHourActive": false})
		}
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"restaurantId": restaurantID, "activeRules": rules, "happyHourActive": false})
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

package handler

import (
	"context"
	"errors"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel/trace"
)

// ReviewServiceInterface defines the subset of CatalogServiceInterface used by ReviewHandler.
type ReviewServiceInterface interface {
	SubmitReview(ctx context.Context, review *model.Review) error
	ListReviewsByRestaurant(ctx context.Context, restaurantID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	ListReviewsByMenuItem(ctx context.Context, menuItemID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	ListReviewsByOrder(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	ListReviewsByCustomer(ctx context.Context, customerID uuid.UUID, page, pageSize int) ([]*model.Review, int64, error)
	DeleteReview(ctx context.Context, id uuid.UUID) error
	ModerateReview(ctx context.Context, id uuid.UUID, status model.ReviewStatus) (*model.Review, error)
	RespondToReview(ctx context.Context, reviewID uuid.UUID, response string) (*model.Review, error)
	GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error)
	ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error)
	AcknowledgeInventoryAlert(ctx context.Context, id uuid.UUID) error
}

// ReviewHandler handles review-related HTTP endpoints.
type ReviewHandler struct {
	service     ReviewServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewReviewHandler creates a new ReviewHandler.
func NewReviewHandler(svc ReviewServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *ReviewHandler {
	return &ReviewHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *ReviewHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *ReviewHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// ReviewRequest represents a review creation request.
type ReviewRequest struct {
	RestaurantID   uuid.UUID `json:"restaurant_id" binding:"required"`
	Rating         int       `json:"rating" binding:"required,min=1,max=5"`
	Comment        string    `json:"comment,omitempty"`
	FoodRating     *int      `json:"food_rating,omitempty"`
	DeliveryRating *int      `json:"delivery_rating,omitempty"`
	Images         []string  `json:"images,omitempty"`
}

// PublicReviewResponse represents a public review response.
type PublicReviewResponse struct {
	ID             uuid.UUID `json:"id"`
	RestaurantID   uuid.UUID `json:"restaurant_id"`
	CustomerID     uuid.UUID `json:"customer_id,omitempty"`
	Rating         int       `json:"rating"`
	Comment        string    `json:"comment,omitempty"`
	FoodRating     *int      `json:"food_rating,omitempty"`
	DeliveryRating *int      `json:"delivery_rating,omitempty"`
	Images         []string  `json:"images,omitempty"`
	Status         string    `json:"status"`
	OwnerResponse  string    `json:"owner_response,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

func toPublicReviewResponse(r *model.Review, includeCustomerID bool) PublicReviewResponse {
	resp := PublicReviewResponse{
		ID:             r.ID,
		RestaurantID:   r.RestaurantID,
		Rating:         r.Rating,
		Comment:        r.Comment,
		FoodRating:     r.FoodRating,
		DeliveryRating: r.DeliveryRating,
		Images:         r.Images,
		Status:         string(r.Status),
		OwnerResponse:  r.OwnerResponse,
		CreatedAt:      r.CreatedAt,
	}
	if includeCustomerID {
		resp.CustomerID = r.CustomerID
	}
	return resp
}

// SubmitReview creates a new review (customer).
func (h *ReviewHandler) SubmitReview(c *fiber.Ctx) error {
	var req ReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	customerIDStr := c.Locals("user_id")
	if customerIDStr == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}

	customerID, err := parseLocalsUserID(c)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid user ID"})
	}
	if req.RestaurantID == uuid.Nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id is required"})
	}
	if strings.TrimSpace(req.Comment) == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "comment is required"})
	}
	if req.Rating < 1 || req.Rating > 5 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "rating must be between 1 and 5"})
	}

	review := &model.Review{
		RestaurantID:   req.RestaurantID,
		CustomerID:     customerID,
		Rating:         req.Rating,
		Comment:        req.Comment,
		FoodRating:     req.FoodRating,
		DeliveryRating: req.DeliveryRating,
		Images:         req.Images,
		Status:         model.ReviewStatusPending,
	}

	ctx, span := h.startSpan(c.Context(), "SubmitReview")
	defer span.End()

	if err := h.service.SubmitReview(ctx, review); err != nil {
		if strings.Contains(err.Error(), "already reviewed") {
			return pmiddleware.RespondError(c, http.StatusConflict, err)
		}
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(toPublicReviewResponse(review, false))
}

// ListReviewsByRestaurant returns approved reviews for a restaurant (public).
func (h *ReviewHandler) ListReviewsByRestaurant(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	page := 1
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	pageSize := 20
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "ListReviewsByRestaurant")
	defer span.End()

	reviews, total, err := h.service.ListReviewsByRestaurant(ctx, restaurantID, page, pageSize)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  responses,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// GetMenuItemReviews handles GET /reviews/menu-items/:menuItemId.
func (h *ReviewHandler) GetMenuItemReviews(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	ctx, span := h.startSpan(c.Context(), "GetMenuItemReviews")
	defer span.End()
	reviews, total, err := h.service.ListReviewsByMenuItem(ctx, menuItemID, page, pageSize)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": responses, "total": total, "page": page, "size": pageSize})
}

// GetReviewsByOrder handles GET /reviews/order/:orderId.
func (h *ReviewHandler) GetReviewsByOrder(c *fiber.Ctx) error {
	orderID, err := uuid.Parse(c.Params("orderId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	ctx, span := h.startSpan(c.Context(), "GetReviewsByOrder")
	defer span.End()
	reviews, total, err := h.service.ListReviewsByOrder(ctx, orderID, page, pageSize)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, false)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": responses, "total": total, "page": page, "size": pageSize})
}

// ListMyReviews returns the authenticated user's reviews (any status).
func (h *ReviewHandler) ListMyReviews(c *fiber.Ctx) error {
	customerID := c.Locals("user_id")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}

	page := 1
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	pageSize := 20
	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "ListMyReviews")
	defer span.End()

	uid, perr := parseLocalsUserID(c)
	if perr != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "invalid user ID"})
	}
	reviews, total, err := h.service.ListReviewsByCustomer(ctx, uid, page, pageSize)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	responses := make([]PublicReviewResponse, len(reviews))
	for i, r := range reviews {
		responses[i] = toPublicReviewResponse(r, true)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  responses,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

// DeleteReview deletes a review.
func (h *ReviewHandler) DeleteReview(c *fiber.Ctx) error {
	reviewIDStr := c.Params("reviewId")
	reviewID, err := uuid.Parse(reviewIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}

	ctx := c.Context()
	if err := h.service.DeleteReview(ctx, reviewID); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "review deleted"})
}

// ModerateReview moderates a review.
func (h *ReviewHandler) ModerateReview(c *fiber.Ctx) error {
	reviewIDStr := c.Params("reviewId")
	if reviewIDStr == "" {
		reviewIDStr = c.Params("review_id")
	}
	reviewID, err := uuid.Parse(reviewIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid review ID"})
	}

	status := c.Query("status")
	if status == "" {
		var req struct {
			Action string `json:"action"`
			Status string `json:"status"`
		}
		if err := c.BodyParser(&req); err == nil {
			status = req.Status
			if status == "" {
				status = req.Action
			}
		}
	}
	var reviewStatus model.ReviewStatus
	switch status {
	case "approve", string(model.ReviewStatusApproved):
		reviewStatus = model.ReviewStatusApproved
	case "reject", string(model.ReviewStatusRejected):
		reviewStatus = model.ReviewStatusRejected
	default:
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "status must be approve or reject"})
	}

	ctx := c.Context()
	review, err := h.service.ModerateReview(ctx, reviewID, reviewStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Review not found"})
		}
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(review)
}

// ApproveReviewAlias handles PUT /admin/reviews/:review_id/approve.
func (h *ReviewHandler) ApproveReviewAlias(c *fiber.Ctx) error {
	c.Context().URI().QueryArgs().Set("status", string(model.ReviewStatusApproved))
	return h.ModerateReview(c)
}

// RespondToReviewHandler handles POST /restaurants/owner/reviews/:reviewId/response.
func (h *ReviewHandler) RespondToReviewHandler(c *fiber.Ctx) error {
	reviewID, err := uuid.Parse(c.Params("reviewId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid review ID"})
	}
	var body map[string]string
	_ = c.BodyParser(&body)
	ctx, span := h.startSpan(c.Context(), "RespondToReview")
	defer span.End()
	review, err := h.service.RespondToReview(ctx, reviewID, body["response"])
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusNotFound, err)
	}
	return c.JSON(review)
}

// GetRestaurantInventoryAlerts returns alerts across a restaurant's menu items.
func (h *ReviewHandler) GetRestaurantInventoryAlerts(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetRestaurantInventoryAlerts")
	defer span.End()
	items, _, err := h.service.GetMenuItems(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: 100})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	alerts := make([]*model.InventoryAlert, 0)
	for _, item := range items {
		if item == nil {
			continue
		}
		list, err := h.service.ListInventoryAlerts(ctx, item.ID)
		if err != nil {
			return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
		}
		alerts = append(alerts, list...)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": alerts})
}

// AcknowledgeInventoryAlert acknowledges an inventory alert.
func (h *ReviewHandler) AcknowledgeInventoryAlert(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("alertId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid alert ID"})
	}
	ctx, span := h.startSpan(c.Context(), "AcknowledgeInventoryAlert")
	defer span.End()
	if err := h.service.AcknowledgeInventoryAlert(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Alert acknowledged", "id": id})
}

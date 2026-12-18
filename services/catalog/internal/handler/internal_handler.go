package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	platformhttp "github.com/bhukkad/platform/http"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.opentelemetry.io/otel/trace"
)

// InternalServiceInterface defines the subset of CatalogServiceInterface used by InternalHandler.
type InternalServiceInterface interface {
	GetMenuSnapshot(ctx context.Context, restaurantID string) (interface{}, error)
	GetRestaurantOwner(ctx context.Context, restaurantID string) (interface{}, error)
	CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error
	ListRestaurantsByOwner(ctx context.Context, ownerID string) ([]*model.Restaurant, error)
	UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error
	GetRestaurant(ctx context.Context, id uuid.UUID) (*model.Restaurant, error)
	GetOwnerOrderStats(ctx context.Context, id uuid.UUID, days int) (int64, float64, float64, error)
	ListOwnerSettlements(ctx context.Context, id uuid.UUID, page, size int) ([]*model.OwnerSettlement, int64, error)
	ListOwnerSettlementsCursor(ctx context.Context, id uuid.UUID, cursorID int64, size int) ([]*model.OwnerSettlement, error)
	RespondToReview(ctx context.Context, reviewID uuid.UUID, response string) (*model.Review, error)
	ToggleRestaurantOpenStatus(ctx context.Context, id uuid.UUID, isOpen bool) (*model.Restaurant, error)
	SetRestaurantBusyMode(ctx context.Context, id uuid.UUID, busy bool, until *time.Time) error
}

// InternalHandler handles internal HTTP endpoints.
type InternalHandler struct {
	service     InternalServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewInternalHandler creates a new InternalHandler.
func NewInternalHandler(svc InternalServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *InternalHandler {
	return &InternalHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *InternalHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *InternalHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// GetInternalMenuSnapshot returns a menu snapshot by query restaurantId.
func (h *InternalHandler) GetInternalMenuSnapshot(c *fiber.Ctx) error {
	restaurantID := c.Query("restaurantId")
	if restaurantID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurantId is required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetInternalMenuSnapshot")
	defer span.End()
	snapshot, err := h.service.GetMenuSnapshot(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(snapshot)
}

// GetInternalRestaurantOwner returns the owner reference for a restaurant.
func (h *InternalHandler) GetInternalRestaurantOwner(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	ctx, span := h.startSpan(c.Context(), "GetInternalRestaurantOwner")
	defer span.End()
	owner, err := h.service.GetRestaurantOwner(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(owner)
}

// SettlePayouts handles PUT /admin/restaurants/:id/settle-payouts by
// delegating settlement processing to the commerce service.
func (h *InternalHandler) SettlePayouts(c *fiber.Ctx) error {
	if _, err := uuid.Parse(c.Params("id")); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	base := os.Getenv("COMMERCE_SERVICE_URL")
	if base == "" {
		base = "http://commerce-service:8103"
	}
	base = strings.TrimRight(base, "/")
	runDate := time.Now().Format("2006-01-02")
	createBody, _ := json.Marshal(fiber.Map{"run_date": runDate})
	createReq, err := http.NewRequestWithContext(c.Context(), http.MethodPost, base+"/api/v1/settlements/runs", bytes.NewReader(createBody))
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	createReq.Header.Set("Content-Type", "application/json")
	if h := platformhttp.ServiceAuthHeader("COMMERCE_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		createReq.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			createReq.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	createBodyBytes, createStatus, createHeader, err := platformhttp.DoBounded(c.Context(), createReq, 10*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "settlement service unavailable"})
	}
	if createStatus >= 300 {
		c.Set("Content-Type", createHeader.Get("Content-Type"))
		return c.Status(createStatus).Send(createBodyBytes)
	}
	var run struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createBodyBytes, &run); err != nil || run.ID == 0 {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "invalid settlement run response"})
	}
	processReq, err := http.NewRequestWithContext(c.Context(), http.MethodPost, base+"/api/v1/settlements/runs/"+strconv.FormatInt(run.ID, 10)+"/process", nil)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if h := platformhttp.ServiceAuthHeader("COMMERCE_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		processReq.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			processReq.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	processBody, processStatus, processHeader, err := platformhttp.DoBounded(c.Context(), processReq, 30*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "settlement service unavailable"})
	}
	c.Set("Content-Type", processHeader.Get("Content-Type"))
	return c.Status(processStatus).Send(processBody)
}

// CreateOwnerRestaurant handles POST /restaurants/owner.
func (h *InternalHandler) CreateOwnerRestaurant(c *fiber.Ctx) error {
	ownerID := ownerIDFromContext(c)
	if ownerID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Authenticated owner required"})
	}
	var req struct {
		Name                string                 `json:"name"`
		Description         string                 `json:"description"`
		Address             map[string]interface{} `json:"address"`
		Phone               string                 `json:"phone"`
		DeliveryFee         *float64               `json:"deliveryFee"`
		MinimumOrderAmount  *float64               `json:"minimumOrderAmount"`
		AverageDeliveryTime *int                   `json:"averageDeliveryTime"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	if req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}
	if req.Address == nil || len(req.Address) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "address is required"})
	}
	line1, _ := req.Address["addressLine1"].(string)
	city, _ := req.Address["city"].(string)
	if line1 == "" || city == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "address.addressLine1 and address.city are required"})
	}
	phone := req.Phone
	restaurant := &model.Restaurant{Name: req.Name, Description: &req.Description, Address: line1 + ", " + city, City: city, Phone: &phone, IsActive: true, IsOpen: true}
	if req.DeliveryFee != nil {
		v := decimal.NewFromFloat(*req.DeliveryFee)
		restaurant.DeliveryFee = &v
	}
	if req.MinimumOrderAmount != nil {
		v := decimal.NewFromFloat(*req.MinimumOrderAmount)
		restaurant.MinOrder = &v
	}
	if req.AverageDeliveryTime != nil {
		restaurant.DeliveryTime = req.AverageDeliveryTime
	}
	if ownerInt, err := strconv.ParseInt(ownerID, 10, 64); err == nil {
		restaurant.OwnerID = &ownerInt
	}
	ctx, span := h.startSpan(c.Context(), "CreateOwnerRestaurant")
	defer span.End()
	if err := h.service.CreateRestaurant(ctx, restaurant); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(restaurant)
}

// GetMyRestaurants handles GET /restaurants/owner/my-restaurants.
func (h *InternalHandler) GetMyRestaurants(c *fiber.Ctx) error {
	ownerID := ownerIDFromContext(c)
	if ownerID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Authenticated owner required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMyRestaurants")
	defer span.End()
	restaurants, err := h.service.ListRestaurantsByOwner(ctx, ownerID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(restaurants)
}

// UpdateOwnerRestaurant handles PUT /restaurants/owner/:id.
func (h *InternalHandler) UpdateOwnerRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req model.Restaurant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	req.ID = id
	ctx, span := h.startSpan(c.Context(), "UpdateOwnerRestaurant")
	defer span.End()
	if err := h.service.UpdateRestaurant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(req)
}

// DeleteOwnerRestaurant handles DELETE /restaurants/owner/:id (soft delete).
func (h *InternalHandler) DeleteOwnerRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteOwnerRestaurant")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil || restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	restaurant.IsActive = false
	restaurant.IsOpen = false
	if err := h.service.UpdateRestaurant(ctx, restaurant); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(restaurant)
}

// GetOwnerAnalytics handles GET /restaurants/owner/:id/analytics.
func (h *InternalHandler) GetOwnerAnalytics(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	days := c.QueryInt("days", 30)
	if days < 1 {
		days = 1
	}
	ctx, span := h.startSpan(c.Context(), "GetOwnerAnalytics")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil || restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	avgRating := 0.0
	if restaurant.Rating != nil {
		avgRating, _ = restaurant.Rating.Float64()
	}
	totalReviews := 0
	if restaurant.ReviewCount != nil {
		totalReviews = *restaurant.ReviewCount
	}
	totalOrders, totalRevenue, avgOrderValue, err := h.service.GetOwnerOrderStats(ctx, id, days)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"restaurantId": id, "days": days, "totalOrders": totalOrders, "totalRevenue": totalRevenue, "averageOrderValue": avgOrderValue, "avgRating": avgRating, "totalReviews": totalReviews})
}

// GetOwnerSettlements handles GET /restaurants/owner/:id/settlements.
func (h *InternalHandler) GetOwnerSettlements(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	page := c.QueryInt("page", 0)
	size := c.QueryInt("size", 20)
	if size < 1 {
		size = 1
	}
	if size > 100 {
		size = 100
	}
	ctx, span := h.startSpan(c.Context(), "GetOwnerSettlements")
	defer span.End()
	items, total, err := h.service.ListOwnerSettlements(ctx, id, page, size)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	hasNext := int64((page+1)*size) < total
	return c.JSON(fiber.Map{"items": items, "page": page, "size": size, "total": total, "hasNext": hasNext})
}

// GetOwnerSettlementsCursor handles GET /restaurants/owner/:id/settlements/cursor.
func (h *InternalHandler) GetOwnerSettlementsCursor(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	size := c.QueryInt("size", 20)
	if size < 1 {
		size = 1
	}
	if size > 100 {
		size = 100
	}
	var cursorID int64
	if cur := c.Query("cursor"); cur != "" {
		if parsed, err := strconv.ParseInt(cur, 10, 64); err == nil {
			cursorID = parsed
		}
	}
	ctx, span := h.startSpan(c.Context(), "GetOwnerSettlementsCursor")
	defer span.End()
	items, err := h.service.ListOwnerSettlementsCursor(ctx, id, cursorID, size)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	nextCursor := ""
	if len(items) == size && len(items) > 0 {
		nextCursor = strconv.FormatInt(items[len(items)-1].ID, 10)
	}
	return c.JSON(fiber.Map{"items": items, "nextCursor": nextCursor, "hasNext": nextCursor != ""})
}

// RespondToReviewHandler handles POST /restaurants/owner/reviews/:reviewId/response.
func (h *InternalHandler) RespondToReviewHandler(c *fiber.Ctx) error {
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
		// Normalize to a generic not-found: never leak raw pgx/SQL errors
		// (previously returned {"error":"no rows in result set"}).
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "review not found"})
	}
	return c.JSON(review)
}

// ToggleOwnerStatus handles PUT /restaurants/owner/:id/toggle-status.
func (h *InternalHandler) ToggleOwnerStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	isOpen := true
	if raw := c.Query("isOpen"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid isOpen value"})
		}
		isOpen = parsed
	}
	ctx, span := h.startSpan(c.Context(), "ToggleOwnerStatus")
	defer span.End()
	restaurant, err := h.service.ToggleRestaurantOpenStatus(ctx, id, isOpen)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusNotFound, err)
	}
	return c.JSON(restaurant)
}

// SetOwnerBusyMode handles PUT /restaurants/owner/:id/busy-mode.
func (h *InternalHandler) SetOwnerBusyMode(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req struct {
		Busy    *bool  `json:"busy"`
		Minutes *int   `json:"minutes"`
		Until   string `json:"busyUntil"`
	}
	_ = c.BodyParser(&req)
	busy := true
	if req.Busy != nil {
		busy = *req.Busy
	}
	var until *time.Time
	if req.Until != "" {
		parsed, err := time.Parse(time.RFC3339, req.Until)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid busyUntil"})
		}
		until = &parsed
	} else if req.Minutes != nil && *req.Minutes > 0 {
		t := time.Now().Add(time.Duration(*req.Minutes) * time.Minute)
		until = &t
	}
	ctx, span := h.startSpan(c.Context(), "SetOwnerBusyMode")
	defer span.End()
	if err := h.service.SetRestaurantBusyMode(ctx, id, busy, until); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"id": id, "busyMode": busy, "busyUntil": until})
}

// ClearOwnerBusyMode handles DELETE /restaurants/owner/:id/busy-mode.
func (h *InternalHandler) ClearOwnerBusyMode(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ClearOwnerBusyMode")
	defer span.End()
	if err := h.service.SetRestaurantBusyMode(ctx, id, false, nil); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"id": id, "busyMode": false})
}

func ownerIDFromContext(c *fiber.Ctx) string {
	if v := c.Locals("user_id"); v != nil {
		switch value := v.(type) {
		case uuid.UUID:
			return value.String()
		case string:
			if value != "" {
				return value
			}
		}
	}
	if v := c.Locals("principalID"); v != nil {
		return fmt.Sprintf("%v", v)
	}
	if v := c.Query("ownerId"); v != "" {
		return v
	}
	return c.Query("owner_id")
}

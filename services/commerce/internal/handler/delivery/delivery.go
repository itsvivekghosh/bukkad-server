package delivery

import (
	"encoding/json"
	"errors"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"strconv"
	"time"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	delivery_service "github.com/bhukkad/commerce/internal/service/delivery"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	svc *delivery_service.Service
}

func New(svc *delivery_service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	agents := router.Group("/delivery/agents")
	agents.Post("/", h.CreateAgent)
	agents.Get("/", h.ListAgents)
	agents.Get("/:id", h.GetAgent)
	agents.Patch("/:id", h.UpdateAgent)
	agents.Get("/:id/assignments", h.GetAgentAssignments)
	agents.Get("/:id/earnings", h.GetAgentEarnings)
	agents.Get("/:id/earnings/summary", h.GetAgentEarningsSummary)
	agents.Get("/:id/location/history", h.GetAgentLocationHistory)
	agents.Post("/:id/location", h.UpdateLocation)
	agents.Get("/:id/cod-wallet", h.GetCODWallet)
	agents.Patch("/:id/cod-wallet", h.UpdateCODWallet)

	// Rider self-service endpoints
	riders := router.Group("/delivery/riders")
	riders.Get("/profile", h.GetRiderProfile)
	riders.Get("/earnings", h.GetRiderEarnings)
	riders.Get("/earnings/summary", h.GetRiderEarningsSummary)
	riders.Get("/my-deliveries", h.GetMyDeliveries)
	riders.Get("/my-deliveries/cursor", h.GetMyDeliveriesCursor)

	// Rider self-service (flat /delivery/* paths)
	self := router.Group("/delivery")
	self.Get("/available-orders", h.GetAvailableOrders)
	self.Get("/active-deliveries", h.GetActiveDeliveries)
	self.Get("/delivery-history", h.GetDeliveryHistory)
	self.Get("/earnings", h.GetRiderEarnings)
	self.Get("/earnings/summary", h.GetRiderEarningsSummary)
	self.Put("/toggle-availability", h.ToggleAvailability)
	self.Put("/update-location", h.UpdateRiderLocation)
	self.Post("/orders/:orderId/location", h.UpdateOrderLocation)
	self.Get("/profile", h.GetRiderProfile)
	self.Get("/earnings/cursor", h.GetRiderEarningsCursor)
	self.Get("/batches/active", h.GetActiveBatches)
	self.Put("/batches/:id/complete", h.CompleteBatch)
	self.Post("/:orderId/accept", h.AcceptDelivery)
	self.Get("/analytics", h.GetAnalytics)
	router.Get("/serviceability/zones", h.ListZones)
	router.Get("/zones/:zoneId/surge", h.ListZoneSurge)
	surgeZones := router.Group("/delivery/zones")
	surgeZones.Get("/:id/surge", h.ListZoneSurge)
	surgeZones.Post("/:id/surge", h.CreateZoneSurge)
	router.Get("/deliveries/riders/:id/cod-wallet", h.GetCODWallet)
	router.Get("/deliveries/riders/:id/earnings", h.GetRiderEarningsByPath)
	router.Get("/internal/delivery/cod-wallet/:id", h.GetCODWallet)
	router.Get("/internal/delivery/earnings/:id", h.GetRiderEarningsByPath)
	router.Post("/deliveries/earnings", h.CreateRiderEarning)
	router.Post("/deliveries/earnings/:id/mark-paid", h.MarkEarningPaid)
	router.Post("/internal/delivery/earnings/:id/mark-paid", h.MarkEarningPaid)
	router.Post("/deliveries/orders/:orderId/assign", h.AssignOrderAlias)
	router.Post("/deliveries/orders/:orderId/delivered", h.DeliverOrderAlias)
	router.Post("/deliveries/riders/:id/cod-wallet/credit", h.CreditCODWalletByPath)
	router.Post("/deliveries/riders/:id/cod-wallet/debit", h.DebitCODWallet)
	router.Post("/internal/delivery/cod-wallet/:id/debit", h.DebitCODWallet)
	self.Get("/proof/:orderId", h.GetDeliveryProof)

	// My-deliveries under /orders/delivery
	ordersDelivery := router.Group("/orders/delivery")
	ordersDelivery.Get("/my-deliveries", h.GetMyDeliveries)
	ordersDelivery.Get("/my-deliveries/cursor", h.GetMyDeliveriesCursor)

	// Serviceability check
	serviceability := router.Group("/delivery/serviceability")
	serviceability.Post("/check", h.CheckServiceability)
	serviceability.Post("/check/internal", h.CheckServiceabilityInternal)
	router.Get("/serviceability/check", h.CheckServiceabilityGet)
	router.Post("/internal/delivery/cod-wallet/:agentId/credit", h.CreditCODWallet)

	assignments := router.Group("/delivery/assignments")
	assignments.Post("/", h.CreateAssignment)
	assignments.Get("/:id", h.GetAssignment)
	assignments.Patch("/:id/status", h.UpdateAssignmentStatus)
	assignments.Get("/order/:orderId", h.GetAssignmentsByOrder)

	zones := router.Group("/delivery/zones")
	zones.Post("/", h.CreateZone)
	zones.Get("/", h.ListZones)
	zones.Get("/:id", h.GetZone)
	zones.Delete("/:zoneId", h.DeleteZone)

	// Admin zone endpoints (alias of /delivery/zones)
	adminZones := router.Group("/admin/zones")
	adminZones.Get("/", h.ListZones)
	adminZones.Post("/", h.CreateZone)
	adminZones.Get("/:id", h.GetZone)
	adminZones.Put("/:id", h.UpdateZone)
	adminZones.Delete("/:zoneId", h.DeleteZone)

	// City config endpoints
	cities := router.Group("/delivery/cities")
	cities.Post("/", h.CreateCityConfig)
	cities.Get("/", h.ListCityConfigs)
	cities.Get("/:id", h.GetCityConfig)
	cities.Delete("/:cityId", h.DeleteCityConfig)

	batches := router.Group("/delivery/batches")
	batches.Post("/", h.CreateBatch)
	batches.Post("/:id/orders", h.AddOrderToBatch)
	batches.Patch("/:id/status", h.UpdateBatchStatus)
}

type CreateAgentRequest struct {
	Name  string `json:"name" validate:"required"`
	Phone string `json:"phone"`
}

func (h *Handler) CreateAgent(c *fiber.Ctx) error {
	var req CreateAgentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	agent, err := h.svc.CreateAgent(c.Context(), &delivery_domain.DeliveryAgentCreateRequest{
		Name:  req.Name,
		Phone: req.Phone,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(agent)
}

func (h *Handler) GetAgent(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	agent, err := h.svc.GetAgent(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Agent not found"})
	}

	return c.JSON(agent)
}

func (h *Handler) ListAgents(c *fiber.Ctx) error {
	activeOnly := c.QueryBool("active_only", true)
	agents, err := h.svc.ListAgents(c.Context(), activeOnly)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(agents)
}

func (h *Handler) UpdateAgent(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	var req CreateAgentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateAgent(c.Context(), int64(id), &delivery_domain.DeliveryAgentCreateRequest{
		Name:  req.Name,
		Phone: req.Phone,
	}); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Agent updated"})
}

func (h *Handler) CreateAssignment(c *fiber.Ctx) error {
	type AssignmentRequest struct {
		OrderID int64 `json:"order_id" validate:"required"`
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	var req AssignmentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	assignment, err := h.svc.CreateAssignment(c.Context(), &delivery_domain.DeliveryAssignmentCreateRequest{
		OrderID: req.OrderID,
		AgentID: req.AgentID,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(assignment)
}

func (h *Handler) GetAssignment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid assignment ID"})
	}

	assignment, err := h.svc.GetAssignment(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Assignment not found"})
	}

	return c.JSON(assignment)
}

func (h *Handler) UpdateAssignmentStatus(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid assignment ID"})
	}

	type StatusRequest struct {
		Status string `json:"status" validate:"required"`
	}
	var req StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateAssignmentStatus(c.Context(), int64(id), delivery_domain.AssignmentStatus(req.Status)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Status updated"})
}

func (h *Handler) GetAssignmentsByOrder(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	assignments, err := h.svc.GetAssignmentsByOrder(c.Context(), int64(orderID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(assignments)
}

func (h *Handler) GetAgentAssignments(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	status := c.Query("status", "")
	assignments, err := h.svc.GetAgentAssignments(c.Context(), int64(id), status)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(assignments)
}

func (h *Handler) CreateZone(c *fiber.Ctx) error {
	type polygon struct {
		Type        string            `json:"type"`
		Coordinates [][][]float64     `json:"coordinates"`
	}
	type ZoneRequest struct {
		Name        string   `json:"name" validate:"required"`
		Polygon     *polygon `json:"polygon"`
		CenterLat   *float64 `json:"center_lat"`
		CenterLng   *float64 `json:"center_lng"`
		RadiusKm    *float64 `json:"radius_km"`
		DeliveryFee *float64 `json:"deliveryFee"`
		MinOrderAmt *float64 `json:"minOrderAmount"`
		IsActive    *bool    `json:"isActive"`
	}
	var req ZoneRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	centerLat, centerLng, radiusKm := 0.0, 0.0, 5.0
	if req.Polygon != nil && len(req.Polygon.Coordinates) > 0 && len(req.Polygon.Coordinates[0]) > 0 {
		pt := req.Polygon.Coordinates[0][0] // GeoJSON: [lng, lat]
		if len(pt) >= 2 {
			centerLng, centerLat = pt[0], pt[1]
		}
	} else {
		if req.CenterLat != nil {
			centerLat = *req.CenterLat
		}
		if req.CenterLng != nil {
			centerLng = *req.CenterLng
		}
	}
	if req.RadiusKm != nil {
		radiusKm = *req.RadiusKm
	}

	// Idempotent: if a zone with the same name already exists, return it.
	existing, _ := h.svc.ListZones(c.Context(), true)
	for _, z := range existing {
		if z.Name == req.Name {
			return c.Status(201).JSON(z)
		}
	}

	zone, err := h.svc.CreateZoneWithDetails(c.Context(), req.Name, centerLat, centerLng, radiusKm)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(zone)
}

func (h *Handler) GetZone(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid zone ID"})
	}

	zone, err := h.svc.GetZone(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Zone not found"})
	}

	return c.JSON(zone)
}

func (h *Handler) ListZones(c *fiber.Ctx) error {
	activeOnly := c.QueryBool("active_only", true)
	zones, err := h.svc.ListZones(c.Context(), activeOnly)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if zones == nil {
		return c.JSON([]interface{}{})
	}

	return c.JSON(zones)
}

func (h *Handler) CreateBatch(c *fiber.Ctx) error {
	type BatchRequest struct {
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	var req BatchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	batch, err := h.svc.CreateBatch(c.Context(), int64(req.AgentID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(batch)
}

func (h *Handler) AddOrderToBatch(c *fiber.Ctx) error {
	batchID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid batch ID"})
	}

	type OrderRequest struct {
		OrderID int64 `json:"order_id" validate:"required"`
	}
	var req OrderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.AddOrderToBatch(c.Context(), int64(batchID), req.OrderID); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Order added to batch"})
}

func (h *Handler) UpdateBatchStatus(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid batch ID"})
	}

	type StatusRequest struct {
		Status string `json:"status" validate:"required"`
	}
	var req StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateBatchStatus(c.Context(), int64(id), delivery_domain.BatchStatus(req.Status)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Batch status updated"})
}

func (h *Handler) UpdateLocation(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	type LocationRequest struct {
		Latitude  float64 `json:"latitude" validate:"required"`
		Longitude float64 `json:"longitude" validate:"required"`
	}
	var req LocationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateLocation(c.Context(), int64(id), req.Latitude, req.Longitude); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Location updated"})
}

func (h *Handler) GetAgentLocationHistory(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	limit := c.QueryInt("limit", 100)
	history, err := h.svc.GetAgentLocationHistory(c.Context(), int64(id), limit)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(history)
}

func (h *Handler) GetAgentEarnings(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	earnings, err := h.svc.GetAgentEarnings(c.Context(), int64(id), limit, offset)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(earnings)
}

func (h *Handler) GetAgentEarningsSummary(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	summary, err := h.svc.GetAgentEarningsSummary(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(summary)
}

func (h *Handler) GetCODWallet(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	wallet, err := h.svc.GetCODWallet(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(wallet)
}

func (h *Handler) UpdateCODWallet(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	type WalletRequest struct {
		TotalCashCollected float64 `json:"total_cash_collected"`
		TotalCashDeposited float64 `json:"total_cash_deposited"`
		LastReconciledAt   string  `json:"last_reconciled_at"`
	}
	var req WalletRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	wallet, err := h.svc.GetCODWallet(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	wallet.TotalCashCollected = req.TotalCashCollected
	wallet.TotalCashDeposited = req.TotalCashDeposited
	if req.LastReconciledAt != "" {
		t, _ := time.Parse(time.RFC3339, req.LastReconciledAt)
		wallet.LastReconciledAt = &t
	}

	if err := h.svc.UpdateCODWallet(c.Context(), wallet); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(wallet)
}

// City Config endpoints
func (h *Handler) CreateCityConfig(c *fiber.Ctx) error {
	var req struct {
		CityName string `json:"city_name" validate:"required"`
		Currency string `json:"currency" validate:"required"`
		Timezone string `json:"timezone" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	city, err := h.svc.CreateCityConfig(c.Context(), req.CityName, req.Currency, req.Timezone)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(city)
}

func (h *Handler) ListCityConfigs(c *fiber.Ctx) error {
	cities, err := h.svc.ListCityConfigs(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(cities)
}

func (h *Handler) GetCityConfig(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid city config ID"})
	}

	city, err := h.svc.GetCityConfig(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if city == nil {
		return c.Status(404).JSON(fiber.Map{"error": "City config not found"})
	}

	return c.JSON(city)
}

// Serviceability check endpoints
type ServiceabilityCheckRequest struct {
	CustomerLat  float64 `json:"customer_lat" validate:"required"`
	CustomerLng  float64 `json:"customer_lng" validate:"required"`
	RestaurantID int64   `json:"restaurant_id" validate:"required"`
}

type ServiceabilityCheckResponse struct {
	Serviceable   bool    `json:"serviceable"`
	Distance      float64 `json:"distance_km"`
	EstimatedTime int     `json:"estimated_time_min"`
	ZoneID        int64   `json:"zone_id,omitempty"`
	ZoneName      string  `json:"zone_name,omitempty"`
}

func (h *Handler) CheckServiceability(c *fiber.Ctx) error {
	var req ServiceabilityCheckRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.svc.CheckServiceability(c.Context(), req.CustomerLat, req.CustomerLng, req.RestaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(resp)
}

// Rider self-service endpoints
func (h *Handler) GetRiderProfile(c *fiber.Ctx) error {
	// Get rider ID from auth context
	// For now, use a query param or header
	riderIDStr := c.Query("rider_id")
	if riderIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	riderID, err := strconv.ParseInt(riderIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid rider_id"})
	}

	agent, err := h.svc.GetAgent(c.Context(), riderID)
	if errors.Is(err, delivery_service.ErrAgentNotFound) {
		return c.Status(404).JSON(fiber.Map{"error": "Rider not found"})
	}
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if agent == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Rider not found"})
	}

	return c.JSON(agent)
}

func (h *Handler) GetRiderEarnings(c *fiber.Ctx) error {
	riderIDStr := c.Query("rider_id")
	if riderIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	riderID, err := strconv.ParseInt(riderIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid rider_id"})
	}

	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	earnings, err := h.svc.GetAgentEarnings(c.Context(), riderID, limit, offset)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(earnings)
}

func (h *Handler) GetRiderEarningsSummary(c *fiber.Ctx) error {
	riderIDStr := c.Query("rider_id")
	if riderIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	riderID, err := strconv.ParseInt(riderIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid rider_id"})
	}

	summary, err := h.svc.GetAgentEarningsSummary(c.Context(), riderID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(summary)
}

// Serviceability check endpoint (internal)
func (h *Handler) CheckServiceabilityInternal(c *fiber.Ctx) error {
	var req ServiceabilityCheckRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.svc.CheckServiceability(c.Context(), req.CustomerLat, req.CustomerLng, req.RestaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(resp)
}

// DeleteCityConfig deletes a city configuration.
func (h *Handler) DeleteCityConfig(c *fiber.Ctx) error {
	id, err := c.ParamsInt("cityId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid city config ID"})
	}

	if err := h.svc.DeleteCityConfig(c.Context(), int64(id)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "city deleted"})
}

// DeleteZone deletes a zone.
func (h *Handler) DeleteZone(c *fiber.Ctx) error {
	id, err := c.ParamsInt("zoneId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid zone ID"})
	}

	if err := h.svc.DeleteZone(c.Context(), int64(id)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "zone deleted"})
}

// GetAnalytics returns delivery analytics.
func (h *Handler) GetAnalytics(c *fiber.Ctx) error {
	analytics, err := h.svc.GetAnalytics(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(analytics)
}

// GetMyDeliveries returns deliveries for the current rider.
func (h *Handler) GetMyDeliveries(c *fiber.Ctx) error {
	riderIDStr := c.Query("rider_id")
	if riderIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	riderID, err := strconv.ParseInt(riderIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid rider_id"})
	}

	status := c.Query("status", "")
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	deliveries, err := h.svc.GetMyDeliveries(c.Context(), riderID, status, limit, offset)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(deliveries)
}

// GetMyDeliveriesCursor returns deliveries with cursor pagination.
func (h *Handler) GetMyDeliveriesCursor(c *fiber.Ctx) error {
	riderIDStr := c.Query("rider_id")
	if riderIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	riderID, err := strconv.ParseInt(riderIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid rider_id"})
	}

	status := c.Query("status", "")
	cursor := c.Query("cursor", "")
	limit := c.QueryInt("limit", 20)

	deliveries, nextCursor, err := h.svc.GetMyDeliveriesCursor(c.Context(), riderID, status, cursor, limit)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"deliveries": deliveries, "next_cursor": nextCursor})
}

// GetDeliveryProof returns delivery proof for an order.
func (h *Handler) GetDeliveryProof(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	proof, err := h.svc.GetDeliveryProof(c.Context(), int64(orderID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	if proof == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Delivery proof not found"})
	}

	return c.JSON(proof)
}

// riderIDFromQueryOrHeader resolves the rider ID for self-service
// endpoints the same way the existing rider handlers do (?rider_id=),
// with an X-Rider-ID header fallback.
func riderIDFromQueryOrHeader(c *fiber.Ctx) (int64, error) {
	if s := c.Query("rider_id"); s != "" {
		return strconv.ParseInt(s, 10, 64)
	}
	if s := c.Get("X-Rider-ID"); s != "" {
		return strconv.ParseInt(s, 10, 64)
	}
	return 0, strconv.ErrSyntax
}

type riderLocationRequest struct {
	RiderID   int64   `json:"rider_id"`
	AgentID   int64   `json:"agent_id"`
	Latitude  float64 `json:"latitude"`
	Lat       float64 `json:"lat"`
	Longitude float64 `json:"longitude"`
	Lng       float64 `json:"lng"`
}

func (r *riderLocationRequest) resolveLat() float64 {
	if r.Latitude != 0 {
		return r.Latitude
	}
	return r.Lat
}

func (r *riderLocationRequest) resolveLng() float64 {
	if r.Longitude != 0 {
		return r.Longitude
	}
	return r.Lng
}

func (r *riderLocationRequest) resolveRiderID(c *fiber.Ctx) int64 {
	if r.RiderID != 0 {
		return r.RiderID
	}
	if r.AgentID != 0 {
		return r.AgentID
	}
	if id, err := riderIDFromQueryOrHeader(c); err == nil {
		return id
	}
	return 0
}

// GetAvailableOrders handles GET /delivery/available-orders.
func (h *Handler) GetAvailableOrders(c *fiber.Ctx) error {
	riderID, err := riderIDFromQueryOrHeader(c)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)
	items, err := h.svc.GetAvailableAssignments(c.Context(), riderID, limit, offset)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if items == nil {
		items = []*delivery_domain.DeliveryAssignment{}
	}
	return c.JSON(fiber.Map{"items": items, "count": len(items)})
}

// GetActiveDeliveries handles GET /delivery/active-deliveries.
func (h *Handler) GetActiveDeliveries(c *fiber.Ctx) error {
	riderID, err := riderIDFromQueryOrHeader(c)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	items, err := h.svc.GetActiveAssignments(c.Context(), riderID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if items == nil {
		items = []*delivery_domain.DeliveryAssignment{}
	}
	return c.JSON(fiber.Map{"items": items, "count": len(items)})
}

// GetDeliveryHistory handles GET /delivery/delivery-history.
func (h *Handler) GetDeliveryHistory(c *fiber.Ctx) error {
	riderID, err := riderIDFromQueryOrHeader(c)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)
	items, err := h.svc.GetCompletedAssignments(c.Context(), riderID, limit, offset)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if items == nil {
		items = []*delivery_domain.DeliveryAssignment{}
	}
	return c.JSON(fiber.Map{"items": items, "count": len(items)})
}

// ToggleAvailability handles PUT /delivery/toggle-availability.
func (h *Handler) ToggleAvailability(c *fiber.Ctx) error {
	var req struct {
		RiderID   int64 `json:"rider_id"`
		AgentID   int64 `json:"agent_id"`
		IsActive  *bool `json:"is_active"`
		Active    *bool `json:"active"`
		Available *bool `json:"available"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	riderID := req.RiderID
	if riderID == 0 {
		riderID = req.AgentID
	}
	if riderID == 0 {
		id, err := riderIDFromQueryOrHeader(c)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "rider_id required"})
		}
		riderID = id
	}
	active := req.IsActive
	if active == nil {
		active = req.Available
	}
	if active == nil {
		active = req.Active
	}
	if active == nil {
		return c.Status(400).JSON(fiber.Map{"error": "is_active required"})
	}
	agent, err := h.svc.SetAgentActive(c.Context(), riderID, *active)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(agent)
}

// UpdateRiderLocation handles PUT /delivery/update-location.
func (h *Handler) UpdateRiderLocation(c *fiber.Ctx) error {
	var req riderLocationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	riderID := req.resolveRiderID(c)
	if riderID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id required"})
	}
	if err := h.svc.UpdateLocation(c.Context(), riderID, req.resolveLat(), req.resolveLng()); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "location updated"})
}

// UpdateOrderLocation handles POST /delivery/orders/:orderId/location.
func (h *Handler) UpdateOrderLocation(c *fiber.Ctx) error {
	if _, err := c.ParamsInt("orderId"); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	return h.UpdateRiderLocation(c)
}

// AcceptDelivery handles POST /delivery/:orderId/accept.
func (h *Handler) AcceptDelivery(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	var req riderLocationRequest
	_ = c.BodyParser(&req)
	riderID := req.resolveRiderID(c)
	if riderID == 0 {
		if id, err := riderIDFromQueryOrHeader(c); err == nil {
			riderID = id
		}
	}
	if riderID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id required"})
	}
	assignment, err := h.svc.AcceptAssignment(c.Context(), int64(orderID), riderID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if assignment == nil {
		return c.Status(404).JSON(fiber.Map{"error": "No available assignment for order"})
	}
	return c.JSON(assignment)
}

// GetActiveBatches handles GET /delivery/batches/active.
func (h *Handler) GetActiveBatches(c *fiber.Ctx) error {
	riderID, err := riderIDFromQueryOrHeader(c)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	batches, err := h.svc.GetBatchesByAgent(c.Context(), riderID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	active := make([]*delivery_domain.RiderDeliveryBatch, 0, len(batches))
	for _, b := range batches {
		if b != nil && b.Status != delivery_domain.BatchStatusCompleted && b.Status != delivery_domain.BatchStatusCancelled {
			active = append(active, b)
		}
	}
	return c.JSON(fiber.Map{"items": active, "count": len(active)})
}

// CompleteBatch handles PUT /delivery/batches/:id/complete.
func (h *Handler) CompleteBatch(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid batch ID"})
	}
	if err := h.svc.UpdateBatchStatus(c.Context(), int64(id), delivery_domain.BatchStatusCompleted); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "batch completed"})
}

// UpdateZone handles PUT /admin/zones/:id.
func (h *Handler) UpdateZone(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid zone ID"})
	}
	var req struct {
		Name      string  `json:"name"`
		CenterLat float64 `json:"center_lat"`
		CenterLng float64 `json:"center_lng"`
		RadiusKm  float64 `json:"radius_km"`
		IsActive  *bool   `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}
	zone := &delivery_domain.DeliveryZone{
		ID:        int64(id),
		Name:      req.Name,
		CenterLat: req.CenterLat,
		CenterLng: req.CenterLng,
		RadiusKm:  req.RadiusKm,
		IsActive:  true,
	}
	if req.IsActive != nil {
		zone.IsActive = *req.IsActive
	}
	updated, err := h.svc.UpdateZone(c.Context(), zone)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if updated == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Zone not found"})
	}
	return c.JSON(updated)
}

// CheckServiceabilityGet handles GET /serviceability/check.
func (h *Handler) CheckServiceabilityGet(c *fiber.Ctx) error {
	lat := c.QueryFloat("customer_lat", c.QueryFloat("lat", 0))
	lng := c.QueryFloat("customer_lng", c.QueryFloat("lng", 0))
	restaurantID := int64(c.QueryInt("restaurant_id", 0))
	resp, err := h.svc.CheckServiceability(c.Context(), lat, lng, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(resp)
}

// CreditCODWallet handles POST /internal/delivery/cod-wallet/:agentId/credit.
func (h *Handler) CreditCODWallet(c *fiber.Ctx) error {
	agentID, err := c.ParamsInt("agentId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}
	var req struct {
		Amount float64 `json:"amount" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil || req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "amount must be positive"})
	}
	wallet, err := h.svc.GetCODWallet(c.Context(), int64(agentID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if wallet == nil {
		wallet = &delivery_domain.AgentCODWallet{AgentID: int64(agentID)}
		if err := h.svc.CreateCODWallet(c.Context(), wallet); err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
	}
	wallet.TotalCashCollected += req.Amount
	if err := h.svc.UpdateCODWallet(c.Context(), wallet); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(wallet)
}

// ListZoneSurge handles GET /delivery/zones/:id/surge and /zones/:zoneId/surge.
func (h *Handler) ListZoneSurge(c *fiber.Ctx) error {
	zoneID, err := c.ParamsInt("id")
	if err != nil || zoneID == 0 {
		zoneID, err = c.ParamsInt("zoneId")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid zone ID"})
		}
	}
	rules, err := h.svc.GetZoneSurgeRules(c.Context(), int64(zoneID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if rules == nil {
		rules = []*delivery_domain.ZoneSurgeRule{}
	}
	return c.JSON(rules)
}

// CreateZoneSurge handles POST /delivery/zones/:id/surge (admin only).
func (h *Handler) CreateZoneSurge(c *fiber.Ctx) error {
	roles, _ := c.Locals("roles").([]string)
	allowed := false
	for _, r := range roles {
		if r == "admin" || r == "super_admin" {
			allowed = true
			break
		}
	}
	if !allowed {
		return c.Status(403).JSON(fiber.Map{"error": "admin role required"})
	}
	zoneID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid zone ID"})
	}
	var req struct {
		StartTime  string  `json:"start_time"`
		EndTime    string  `json:"end_time"`
		Multiplier float64 `json:"multiplier"`
		DayOfWeek  *int    `json:"day_of_week"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Multiplier <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Surge multiplier must be positive"})
	}
	rule, err := h.svc.CreateZoneSurgeRule(c.Context(), &delivery_domain.ZoneSurgeRule{
		ZoneID: int64(zoneID), DayOfWeek: req.DayOfWeek, StartTime: req.StartTime,
		EndTime: req.EndTime, Multiplier: req.Multiplier, Active: true,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(rule)
}

// GetRiderEarningsByPath adapts /deliveries/riders/:id/earnings to the
// query-param based earnings handler.
func (h *Handler) GetRiderEarningsByPath(c *fiber.Ctx) error {
	c.Context().URI().QueryArgs().Set("rider_id", c.Params("id"))
	return h.GetRiderEarnings(c)
}

// GetRiderEarningsCursor handles GET /delivery/earnings/cursor.
func (h *Handler) GetRiderEarningsCursor(c *fiber.Ctx) error {
	riderID, err := riderIDFromQueryOrHeader(c)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "rider_id query parameter required"})
	}
	limit := c.QueryInt("limit", 20)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	cursor := int64(c.QueryInt("cursor", 0))
	items, err := h.svc.ListRiderEarningsCursor(c.Context(), riderID, cursor, limit)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if items == nil {
		items = []*delivery_domain.RiderEarning{}
	}
	var nextCursor int64
	if len(items) == limit && limit > 0 {
		nextCursor = items[len(items)-1].ID
	}
	return c.JSON(fiber.Map{"items": items, "next_cursor": nextCursor, "has_next": nextCursor != 0})
}

// CreateRiderEarning handles POST /deliveries/earnings.
func (h *Handler) CreateRiderEarning(c *fiber.Ctx) error {
	var req struct {
		AgentID     int64   `json:"agent_id"`
		OrderID     int64   `json:"order_id"`
		Amount      float64 `json:"amount"`
		BonusAmount float64 `json:"bonus_amount"`
		BonusReason *string `json:"bonus_reason"`
	}
	if err := c.BodyParser(&req); err != nil || req.AgentID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "agent_id is required"})
	}
	e, err := h.svc.CreateRiderEarning(c.Context(), &delivery_domain.RiderEarning{
		AgentID: req.AgentID, OrderID: req.OrderID, Amount: req.Amount,
		BonusAmount: req.BonusAmount, BonusReason: req.BonusReason, Status: "PENDING",
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(e)
}

// MarkEarningPaid handles POST /deliveries/earnings/:id/mark-paid.
func (h *Handler) MarkEarningPaid(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid earning ID"})
	}
	if err := h.svc.MarkEarningPaid(c.Context(), int64(id)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "earning marked paid"})
}

// AssignOrderAlias handles POST /deliveries/orders/:orderId/assign by
// injecting the path order id into the assignment creation body.
func (h *Handler) AssignOrderAlias(c *fiber.Ctx) error {
	orderID := c.Params("orderId")
	if orderID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	var body map[string]interface{}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if body == nil {
		body = map[string]interface{}{}
	}
	body["order_id"] = orderID
	raw, _ := json.Marshal(body)
	c.Context().Request.SetBodyRaw(raw)
	return h.CreateAssignment(c)
}

// DeliverOrderAlias handles POST /deliveries/orders/:orderId/delivered.
func (h *Handler) DeliverOrderAlias(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	assignments, err := h.svc.GetAssignmentsByOrder(c.Context(), int64(orderID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if len(assignments) == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "No assignment for order"})
	}
	// Complete the first non-terminal assignment for the order.
	target := assignments[0]
	for _, a := range assignments {
		if a.Status == delivery_domain.AssignmentStatusAssigned || a.Status == delivery_domain.AssignmentStatusPickedUp {
			target = a
			break
		}
	}
	if err := h.svc.UpdateAssignmentStatus(c.Context(), target.ID, delivery_domain.AssignmentStatusDelivered); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order delivered", "assignment_id": target.ID})
}

// CreditCODWalletByPath adapts /deliveries/riders/:id/cod-wallet/credit
// (param :id) to CreditCODWallet (param :agentId) via the query string.
func (h *Handler) CreditCODWalletByPath(c *fiber.Ctx) error {
	c.Context().URI().QueryArgs().Set("agent_id", c.Params("id"))
	// CreditCODWallet reads ParamsInt("agentId"); route param is named
	// :id here, so rewrite by delegating with the param renamed via
	// a synthetic context value is not possible — instead duplicate the
	// small logic through the query param fallback:
	return h.creditCODWalletByQuery(c, c.Params("id"))
}

func (h *Handler) creditCODWalletByQuery(c *fiber.Ctx, agentIDStr string) error {
	agentID, err := strconv.ParseInt(agentIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}
	var req struct {
		Amount float64 `json:"amount" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil || req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "amount must be positive"})
	}
	wallet, err := h.svc.GetCODWallet(c.Context(), agentID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if wallet == nil {
		wallet = &delivery_domain.AgentCODWallet{AgentID: agentID}
		if err := h.svc.CreateCODWallet(c.Context(), wallet); err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
	}
	wallet.TotalCashCollected += req.Amount
	if err := h.svc.UpdateCODWallet(c.Context(), wallet); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(wallet)
}

// DebitCODWallet handles cod-wallet debit aliases.
func (h *Handler) DebitCODWallet(c *fiber.Ctx) error {
	agentIDStr := c.Params("id")
	if agentIDStr == "" {
		agentIDStr = c.Params("agentId")
	}
	agentID, err := strconv.ParseInt(agentIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}
	var req struct {
		Amount float64 `json:"amount" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil || req.Amount <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "amount must be positive"})
	}
	wallet, err := h.svc.GetCODWallet(c.Context(), agentID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if wallet == nil || wallet.TotalCashCollected < req.Amount {
		return c.Status(400).JSON(fiber.Map{"error": "insufficient cod wallet balance"})
	}
	wallet.TotalCashCollected -= req.Amount
	if err := h.svc.UpdateCODWallet(c.Context(), wallet); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(wallet)
}

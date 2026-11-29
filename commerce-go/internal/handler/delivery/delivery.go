package delivery

import (
	"strconv"
	"time"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_service "github.com/bhukkad/commerce-go/internal/service/delivery"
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

	// Serviceability check
	serviceability := router.Group("/delivery/serviceability")
	serviceability.Post("/check", h.CheckServiceability)
	serviceability.Post("/check/internal", h.CheckServiceabilityInternal)

	assignments := router.Group("/delivery/assignments")
	assignments.Post("/", h.CreateAssignment)
	assignments.Get("/:id", h.GetAssignment)
	assignments.Patch("/:id/status", h.UpdateAssignmentStatus)
	assignments.Get("/order/:orderId", h.GetAssignmentsByOrder)

	zones := router.Group("/delivery/zones")
	zones.Post("/", h.CreateZone)
	zones.Get("/", h.ListZones)
	zones.Get("/:id", h.GetZone)

	// City config endpoints
	cities := router.Group("/delivery/cities")
	cities.Post("/", h.CreateCityConfig)
	cities.Get("/", h.ListCityConfigs)
	cities.Get("/:id", h.GetCityConfig)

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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(assignments)
}

func (h *Handler) CreateZone(c *fiber.Ctx) error {
	type ZoneRequest struct {
		Name string `json:"name" validate:"required"`
	}
	var req ZoneRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	zone, err := h.svc.CreateZone(c.Context(), req.Name)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(wallet)
}

func (h *Handler) UpdateCODWallet(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	type WalletRequest struct {
		TotalCashCollected  float64 `json:"total_cash_collected"`
		TotalCashDeposited  float64 `json:"total_cash_deposited"`
		LastReconciledAt    string  `json:"last_reconciled_at"`
	}
	var req WalletRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	wallet, err := h.svc.GetCODWallet(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	wallet.TotalCashCollected = req.TotalCashCollected
	wallet.TotalCashDeposited = req.TotalCashDeposited
	if req.LastReconciledAt != "" {
		t, _ := time.Parse(time.RFC3339, req.LastReconciledAt)
		wallet.LastReconciledAt = &t
	}

	if err := h.svc.UpdateCODWallet(c.Context(), wallet); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(wallet)
}

// City Config endpoints
func (h *Handler) CreateCityConfig(c *fiber.Ctx) error {
	var req struct {
		CityName  string `json:"city_name" validate:"required"`
		Currency  string `json:"currency" validate:"required"`
		Timezone  string `json:"timezone" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	city, err := h.svc.CreateCityConfig(c.Context(), req.CityName, req.Currency, req.Timezone)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(city)
}

func (h *Handler) ListCityConfigs(c *fiber.Ctx) error {
	cities, err := h.svc.ListCityConfigs(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
	RestaurantID int64  `json:"restaurant_id" validate:"required"`
}

type ServiceabilityCheckResponse struct {
	Serviceable  bool    `json:"serviceable"`
	Distance     float64 `json:"distance_km"`
	EstimatedTime int    `json:"estimated_time_min"`
	ZoneID       int64   `json:"zone_id,omitempty"`
	ZoneName     string  `json:"zone_name,omitempty"`
}

func (h *Handler) CheckServiceability(c *fiber.Ctx) error {
	var req ServiceabilityCheckRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.svc.CheckServiceability(c.Context(), req.CustomerLat, req.CustomerLng, req.RestaurantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}
package delivery

import (
	"net/http"
	"time"

	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	delivery_service "github.com/bhukkad/commerce-go/internal/service/delivery"
	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	svc *delivery_service.Service
}

func NewController(svc *delivery_service.Service) *Controller {
	return &Controller{svc: svc}
}

func (h *Controller) RegisterRoutes(router fiber.Router) {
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

	assignments := router.Group("/delivery/assignments")
	assignments.Post("/", h.CreateAssignment)
	assignments.Get("/:id", h.GetAssignment)
	assignments.Patch("/:id/status", h.UpdateAssignmentStatus)
	assignments.Get("/order/:orderId", h.GetAssignmentsByOrder)

	zones := router.Group("/delivery/zones")
	zones.Post("/", h.CreateZone)
	zones.Get("/", h.ListZones)
	zones.Get("/:id", h.GetZone)

	batches := router.Group("/delivery/batches")
	batches.Post("/", h.CreateBatch)
	batches.Post("/:id/orders", h.AddOrderToBatch)
	batches.Patch("/:id/status", h.UpdateBatchStatus)

shifts := router.Group("/delivery/shifts")
	shifts.Post("/", h.StartShift)
	shifts.Post("/:id/end", h.EndShift)
	shifts.Get("/:id", h.GetShift)
	shifts.Get("/agent/:agentId", h.GetAgentShifts)
	shifts.Get("/agent/:agentId/active", h.GetAgentActiveShift)

	cityConfigs := router.Group("/delivery/cities")
	cityConfigs.Post("/", h.CreateCityConfig)
	cityConfigs.Get("/", h.ListCityConfigs)
	cityConfigs.Get("/:id", h.GetCityConfig)

	surge := router.Group("/delivery/surge")
	surge.Post("/", h.CreateZoneSurgeRule)
	surge.Get("/zone/:zoneId", h.GetZoneSurgeRules)
	surge.Patch("/:id", h.UpdateZoneSurgeRule)

	batches.Post("/", h.CreateBatch)
	batches.Post("/:id/orders", h.AddOrderToBatch)
	batches.Patch("/:id/status", h.UpdateBatchStatus)

	proofs := router.Group("/delivery/proofs")
	proofs.Get("/order/:orderId", h.GetDeliveryProof)
	proofs.Post("/", h.CreateDeliveryProof)
	proofs.Patch("/:id", h.UpdateDeliveryProof)
}

func (h *Controller) CreateAgent(ctx *fiber.Ctx) error {
	var req struct {
		Name  string `json:"name" validate:"required"`
		Phone string `json:"phone"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	agent, err := h.svc.CreateAgent(ctx.Context(), &delivery_domain.DeliveryAgentCreateRequest{
		Name:  req.Name,
		Phone: req.Phone,
	})
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(agent)
}

func (h *Controller) GetAgent(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	agent, err := h.svc.GetAgent(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if agent == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Agent not found"})
	}

	return ctx.JSON(agent)
}

func (h *Controller) ListAgents(ctx *fiber.Ctx) error {
	activeOnly := ctx.QueryBool("active_only", true)
	agents, err := h.svc.ListAgents(ctx.Context(), activeOnly)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(agents)
}

func (h *Controller) UpdateAgent(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	var req struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateAgent(ctx.Context(), int64(id), &delivery_domain.DeliveryAgentCreateRequest{
		Name:  req.Name,
		Phone: req.Phone,
	}); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Agent updated"})
}

func (h *Controller) CreateAssignment(ctx *fiber.Ctx) error {
	type AssignmentRequest struct {
		OrderID int64 `json:"order_id" validate:"required"`
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	var req struct {
		OrderID int64 `json:"order_id" validate:"required"`
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	assignment, err := h.svc.CreateAssignment(ctx.Context(), &delivery_domain.DeliveryAssignmentCreateRequest{
		OrderID: req.OrderID,
		AgentID: req.AgentID,
	})
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(assignment)
}

func (h *Controller) GetAssignment(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid assignment ID"})
	}

	assignment, err := h.svc.GetAssignment(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if assignment == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Assignment not found"})
	}

	return ctx.JSON(assignment)
}

func (h *Controller) UpdateAssignmentStatus(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid assignment ID"})
	}

	type StatusRequest struct {
		Status string `json:"status" validate:"required"`
	}
	var req struct {
		Status string `json:"status" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateAssignmentStatus(ctx.Context(), int64(id), delivery_domain.AssignmentStatus(req.Status)); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Status updated"})
}

func (h *Controller) GetAssignmentsByOrder(ctx *fiber.Ctx) error {
	orderID, err := ctx.ParamsInt("orderId")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	assignments, err := h.svc.GetAssignmentsByOrder(ctx.Context(), int64(orderID))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(assignments)
}

func (h *Controller) GetAgentAssignments(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	status := ctx.Query("status", "")
	assignments, err := h.svc.GetAgentAssignments(ctx.Context(), int64(id), status)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(assignments)
}

func (h *Controller) CreateZone(ctx *fiber.Ctx) error {
	type ZoneRequest struct {
		Name     string `json:"name" validate:"required"`
		IsActive *bool  `json:"is_active"`
	}
	var req struct {
		Name     string `json:"name" validate:"required"`
		IsActive *bool  `json:"is_active"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	zone, err := h.svc.CreateZone(ctx.Context(), req.Name)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(zone)
}

func (h *Controller) GetZone(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid zone ID"})
	}

	zone, err := h.svc.GetZone(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if zone == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Zone not found"})
	}

	return ctx.JSON(zone)
}

func (h *Controller) ListZones(ctx *fiber.Ctx) error {
	activeOnly := ctx.QueryBool("active_only", true)
	zones, err := h.svc.ListZones(ctx.Context(), activeOnly)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(zones)
}

func (h *Controller) CreateBatch(ctx *fiber.Ctx) error {
	type BatchRequest struct {
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	var req struct {
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	batch, err := h.svc.CreateBatch(ctx.Context(), int64(req.AgentID))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(batch)
}

func (h *Controller) AddOrderToBatch(ctx *fiber.Ctx) error {
	batchID, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid batch ID"})
	}

	type OrderRequest struct {
		OrderID int64 `json:"order_id" validate:"required"`
	}
	var req struct {
		OrderID int64 `json:"order_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.AddOrderToBatch(ctx.Context(), int64(batchID), req.OrderID); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Order added to batch"})
}

func (h *Controller) UpdateBatchStatus(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid batch ID"})
	}

	type StatusRequest struct {
		Status string `json:"status" validate:"required"`
	}
	var req struct {
		Status string `json:"status" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateBatchStatus(ctx.Context(), int64(id), delivery_domain.BatchStatus(req.Status)); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Batch status updated"})
}

func (h *Controller) StartShift(ctx *fiber.Ctx) error {
	type ShiftRequest struct {
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	var req struct {
		AgentID int64 `json:"agent_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	shift, err := h.svc.StartShift(ctx.Context(), int64(req.AgentID))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(shift)
}

func (h *Controller) EndShift(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid shift ID"})
	}

	if err := h.svc.EndShift(ctx.Context(), int64(id)); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Shift ended"})
}

func (h *Controller) GetShift(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid shift ID"})
	}

	shift, err := h.svc.GetShift(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(shift)
}

func (h *Controller) GetAgentShifts(ctx *fiber.Ctx) error {
	agentID, err := ctx.ParamsInt("agentId")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	limit := ctx.QueryInt("limit", 20)
	offset := ctx.QueryInt("offset", 0)

	shifts, err := h.svc.GetAgentShifts(ctx.Context(), int64(agentID), limit, offset)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(shifts)
}

func (h *Controller) GetAgentActiveShift(ctx *fiber.Ctx) error {
	agentID, err := ctx.ParamsInt("agentId")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	shift, err := h.svc.GetAgentActiveShift(ctx.Context(), int64(agentID))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(shift)
}

func (h *Controller) CreateCityConfig(ctx *fiber.Ctx) error {
	type CityRequest struct {
		CityName  string `json:"city_name" validate:"required"`
		Currency  string `json:"currency" validate:"required"`
		Timezone  string `json:"timezone" validate:"required"`
	}
	var req struct {
		CityName  string `json:"city_name" validate:"required"`
		Currency  string `json:"currency" validate:"required"`
		Timezone  string `json:"timezone" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	city, err := h.svc.CreateCityConfig(ctx.Context(), req.CityName, req.Currency, req.Timezone)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(city)
}

func (h *Controller) ListCityConfigs(ctx *fiber.Ctx) error {
	cities, err := h.svc.ListCityConfigs(ctx.Context())
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(cities)
}

func (h *Controller) GetCityConfig(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid city config ID"})
	}

	city, err := h.svc.GetCityConfig(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(city)
}

func (h *Controller) CreateZoneSurgeRule(ctx *fiber.Ctx) error {
	var req struct {
		ZoneID     int64   `json:"zone_id" validate:"required"`
		DayOfWeek  *int    `json:"day_of_week"`
		StartTime  string  `json:"start_time" validate:"required"`
		EndTime    string  `json:"end_time" validate:"required"`
		Multiplier float64 `json:"multiplier" validate:"required,gt=0"`
		Active     *bool   `json:"active"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	rule := &delivery_domain.ZoneSurgeRule{
		ZoneID:     req.ZoneID,
		DayOfWeek:  req.DayOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Multiplier: req.Multiplier,
		Active:     true,
	}
	if req.Active != nil {
		rule.Active = *req.Active
	}

	created, err := h.svc.CreateZoneSurgeRule(ctx.Context(), rule)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(created)
}

func (h *Controller) GetZoneSurgeRules(ctx *fiber.Ctx) error {
	zoneID, err := ctx.ParamsInt("zoneId")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid zone ID"})
	}

	rules, err := h.svc.GetZoneSurgeRules(ctx.Context(), int64(zoneID))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(rules)
}

func (h *Controller) UpdateZoneSurgeRule(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid rule ID"})
	}

	var req struct {
		DayOfWeek  *int    `json:"day_of_week"`
		StartTime  string  `json:"start_time"`
		EndTime    string  `json:"end_time"`
		Multiplier float64 `json:"multiplier"`
		Active     *bool   `json:"active"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	rule := &delivery_domain.ZoneSurgeRule{
		ID:         int64(id),
		DayOfWeek:  req.DayOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		Multiplier: req.Multiplier,
		Active:     true,
	}
	if req.Active != nil {
		rule.Active = *req.Active
	}

	if err := h.svc.UpdateZoneSurgeRule(ctx.Context(), rule); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Surge rule updated"})
}

func (h *Controller) GetAgentEarnings(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	limit := ctx.QueryInt("limit", 20)
	offset := ctx.QueryInt("offset", 0)

	earnings, err := h.svc.GetAgentEarnings(ctx.Context(), int64(id), limit, offset)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(earnings)
}

func (h *Controller) GetAgentEarningsSummary(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	summary, err := h.svc.GetAgentEarningsSummary(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(summary)
}

func (h *Controller) GetAgentLocationHistory(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	limit := ctx.QueryInt("limit", 100)
	history, err := h.svc.GetAgentLocationHistory(ctx.Context(), int64(id), limit)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(history)
}

func (h *Controller) UpdateLocation(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	type LocationRequest struct {
		Latitude  float64 `json:"latitude" validate:"required"`
		Longitude float64 `json:"longitude" validate:"required"`
	}
	var req struct {
		Latitude  float64 `json:"latitude" validate:"required"`
		Longitude float64 `json:"longitude" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateLocation(ctx.Context(), int64(id), req.Latitude, req.Longitude); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Location updated"})
}

func (h *Controller) GetCODWallet(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	wallet, err := h.svc.GetCODWallet(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(wallet)
}

func (h *Controller) UpdateCODWallet(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid agent ID"})
	}

	type WalletRequest struct {
		TotalCashCollected  float64 `json:"total_cash_collected"`
		TotalCashDeposited  float64 `json:"total_cash_deposited"`
		LastReconciledAt    string  `json:"last_reconciled_at"`
	}
	var req struct {
		TotalCashCollected  float64 `json:"total_cash_collected"`
		TotalCashDeposited  float64 `json:"total_cash_deposited"`
		LastReconciledAt    string  `json:"last_reconciled_at"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	wallet, err := h.svc.GetCODWallet(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	wallet.TotalCashCollected = req.TotalCashCollected
	wallet.TotalCashDeposited = req.TotalCashDeposited
	if req.LastReconciledAt != "" {
		t, _ := time.Parse(time.RFC3339, req.LastReconciledAt)
		wallet.LastReconciledAt = &t
	}

	if err := h.svc.UpdateCODWallet(ctx.Context(), wallet); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(wallet)
}

func (h *Controller) GetDeliveryProof(ctx *fiber.Ctx) error {
	orderID, err := ctx.ParamsInt("orderId")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	proof, err := h.svc.GetDeliveryProof(ctx.Context(), int64(orderID))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(proof)
}

func (h *Controller) CreateDeliveryProof(ctx *fiber.Ctx) error {
	var req struct {
		OrderID         int64   `json:"order_id" validate:"required"`
		AgentID         *int64   `json:"agent_id"`
		ProofType       string  `json:"proof_type" validate:"required"`
		OTPCodeHash     string  `json:"otp_code_hash"`
		OTPIssuedAt     string  `json:"otp_issued_at"`
		OTPExpiresAt    string  `json:"otp_expires_at"`
		OTPAttempts     int     `json:"otp_attempts"`
		VerifiedAt      string  `json:"verified_at"`
		PhotoStorageKey string  `json:"photo_storage_key"`
		PhotoUploadedAt string  `json:"photo_uploaded_at"`
		RecipientName   string  `json:"recipient_name"`
		CaptureLatitude float64  `json:"capture_latitude"`
		CaptureLongitude float64  `json:"capture_longitude"`
		Notes           string  `json:"notes"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	proof := &delivery_domain.OrderDeliveryProof{
		OrderID:         req.OrderID,
		AgentID:         req.AgentID,
		ProofType:       req.ProofType,
		OTPCodeHash:     req.OTPCodeHash,
		OTPIssuedAt:     parseTimePtr(req.OTPIssuedAt),
		OTPExpiresAt:    parseTimePtr(req.OTPExpiresAt),
		OTPAttempts:     req.OTPAttempts,
		VerifiedAt:      parseTimePtr(req.VerifiedAt),
		PhotoStorageKey: req.PhotoStorageKey,
		PhotoUploadedAt: parseTimePtr(req.PhotoUploadedAt),
		RecipientName:   req.RecipientName,
		CaptureLatitude: &req.CaptureLatitude,
		CaptureLongitude: &req.CaptureLongitude,
		Notes:           req.Notes,
	}

	created, err := h.svc.CreateDeliveryProof(ctx.Context(), proof)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(created)
}

func (h *Controller) UpdateDeliveryProof(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid proof ID"})
	}

	var req struct {
		Status          *string  `json:"status"`
		OTPCodeHash     *string  `json:"otp_code_hash"`
		OTPIssuedAt     *string  `json:"otp_issued_at"`
		OTPExpiresAt    *string  `json:"otp_expires_at"`
		OTPAttempts     *int     `json:"otp_attempts"`
		VerifiedAt      *string  `json:"verified_at"`
		PhotoStorageKey *string  `json:"photo_storage_key"`
		PhotoUploadedAt *string  `json:"photo_uploaded_at"`
		RecipientName   *string  `json:"recipient_name"`
		CaptureLatitude float64  `json:"capture_latitude"`
		CaptureLongitude float64  `json:"capture_longitude"`
		Notes           *string  `json:"notes"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	proof, err := h.svc.GetDeliveryProof(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if proof == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Proof not found"})
	}

	if req.Status != nil {
		proof.Status = *req.Status
	}
	if req.OTPCodeHash != nil {
		proof.OTPCodeHash = *req.OTPCodeHash
	}
	if req.OTPIssuedAt != nil {
		t, _ := time.Parse(time.RFC3339, *req.OTPIssuedAt)
		proof.OTPIssuedAt = &t
	}
	if req.OTPExpiresAt != nil {
		t, _ := time.Parse(time.RFC3339, *req.OTPExpiresAt)
		proof.OTPExpiresAt = &t
	}
	if req.OTPAttempts != nil {
		proof.OTPAttempts = *req.OTPAttempts
	}
	if req.VerifiedAt != nil {
		t, _ := time.Parse(time.RFC3339, *req.VerifiedAt)
		proof.VerifiedAt = &t
	}
	if req.PhotoStorageKey != nil {
		proof.PhotoStorageKey = *req.PhotoStorageKey
	}
	if req.PhotoUploadedAt != nil {
		t, _ := time.Parse(time.RFC3339, *req.PhotoUploadedAt)
		proof.PhotoUploadedAt = &t
	}
	if req.RecipientName != nil {
		proof.RecipientName = *req.RecipientName
	}
	if req.CaptureLatitude != 0 {
		lat := req.CaptureLatitude
		proof.CaptureLatitude = &lat
	}
	if req.CaptureLongitude != 0 {
		lng := req.CaptureLongitude
		proof.CaptureLongitude = &lng
	}
	if req.Notes != nil {
		proof.Notes = *req.Notes
	}

	if err := h.svc.UpdateDeliveryProof(ctx.Context(), proof); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Delivery proof updated"})
}

func parseTimePtr(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, _ := time.Parse(time.RFC3339, s)
	return &t
}
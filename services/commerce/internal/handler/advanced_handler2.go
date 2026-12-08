package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/commerce/internal/service"
)

// GiftCardHandler exposes gift card endpoints.
type GiftCardHandler struct {
	giftCardService *service.GiftCardService
}

// NewGiftCardHandler creates a new GiftCardHandler.
func NewGiftCardHandler(giftCardService *service.GiftCardService) *GiftCardHandler {
	return &GiftCardHandler{giftCardService: giftCardService}
}

// Create handles POST /api/v1/gift-cards.
func (h *GiftCardHandler) Create(c *fiber.Ctx) error {
	var req service.GiftCardRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	resp, err := h.giftCardService.CreateGiftCard(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

// Redeem handles POST /api/v1/gift-cards/redeem.
func (h *GiftCardHandler) Redeem(c *fiber.Ctx) error {
	code := c.Query("code")
	amount, _ := strconv.ParseFloat(c.Query("amount"), 64)
	resp, err := h.giftCardService.RedeemGiftCard(c.Context(), code, amount)
	if err != nil {
		return writeError(c, 400, "REDEEM_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// CreateGiftCard handles POST /api/v1/gift-cards/issue and /api/v1/gift-cards/purchase.
func (h *GiftCardHandler) CreateGiftCard(c *fiber.Ctx) error {
	return h.Create(c)
}

// GetGiftCard handles GET /api/v1/gift-cards/:id.
func (h *GiftCardHandler) GetGiftCard(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	gc, err := h.giftCardService.GetGiftCard(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": gc})
}

// ListGiftCards handles GET /api/v1/gift-cards/my-cards and /received.
func (h *GiftCardHandler) ListGiftCards(c *fiber.Ctx) error {
	purchasedBy, _ := strconv.ParseInt(c.Query("purchased_by", "0"), 10, 64)
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)
	cards, err := h.giftCardService.ListGiftCardsByPurchaser(c.Context(), purchasedBy, offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": cards})
}

// GroupOrderHandler exposes group order endpoints.
type GroupOrderHandler struct {
	groupOrderService *service.GroupOrderService
}

// NewGroupOrderHandler creates a new GroupOrderHandler.
func NewGroupOrderHandler(groupOrderService *service.GroupOrderService) *GroupOrderHandler {
	return &GroupOrderHandler{groupOrderService: groupOrderService}
}

// Create handles POST /api/v1/group-orders.
func (h *GroupOrderHandler) Create(c *fiber.Ctx) error {
	var req service.CreateGroupOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	resp, err := h.groupOrderService.CreateGroupOrder(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

// Place handles POST /api/v1/group-orders/:orderID/place.
func (h *GroupOrderHandler) Place(c *fiber.Ctx) error {
	orderID, _ := strconv.ParseInt(c.Params("orderID"), 10, 64)
	resp, err := h.groupOrderService.PlaceGroupOrder(c.Context(), orderID)
	if err != nil {
		return writeError(c, 400, "PLACE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// CreateGroupOrder handles POST /api/v1/customers/:id/group-orders and /api/v1/customers/group-orders.
func (h *GroupOrderHandler) CreateGroupOrder(c *fiber.Ctx) error {
	return h.Create(c)
}

// GetGroupOrder handles GET /api/v1/customers/:id/group-orders/:gid and /members.
func (h *GroupOrderHandler) GetGroupOrder(c *fiber.Ctx) error {
	orderID, _ := strconv.ParseInt(c.Params("orderID"), 10, 64)
	resp, err := h.groupOrderService.GetGroupOrder(c.Context(), orderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// JoinGroupOrder handles POST /api/v1/customers/:id/group-orders/:gid/join and /invite.
func (h *GroupOrderHandler) JoinGroupOrder(c *fiber.Ctx) error {
	orderID, _ := strconv.ParseInt(c.Params("orderID"), 10, 64)
	if err := h.groupOrderService.JoinGroupOrder(c.Context(), orderID, 0); err != nil {
		return writeError(c, 400, "JOIN_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "message": "joined"})
}

// DunningHandler exposes dunning endpoints.
type DunningHandler struct {
	dunningService *service.DunningService
}

// NewDunningHandler creates a new DunningHandler.
func NewDunningHandler(dunningService *service.DunningService) *DunningHandler {
	return &DunningHandler{dunningService: dunningService}
}

// Schedule handles POST /api/v1/dunning/schedule.
func (h *DunningHandler) Schedule(c *fiber.Ctx) error {
	var req service.ScheduleRetryRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	run, err := h.dunningService.ScheduleRetry(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "SCHEDULE_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": run})
}

// Pending handles GET /api/v1/dunning/pending.
func (h *DunningHandler) Pending(c *fiber.Ctx) error {
	runs, err := h.dunningService.Pending(c.Context())
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": runs})
}

// GetByID handles GET /api/v1/dunning/:id.
func (h *DunningHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid dunning run ID")
	}

	run, err := h.dunningService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": run})
}

// GetByPaymentID handles GET /api/v1/dunning/payment/:paymentID.
func (h *DunningHandler) GetByPaymentID(c *fiber.Ctx) error {
	paymentID, err := strconv.ParseInt(c.Params("paymentID"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid payment ID")
	}

	runs, err := h.dunningService.GetByPaymentID(c.Context(), paymentID)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": runs})
}

// Cancel handles DELETE /api/v1/dunning/:id.
func (h *DunningHandler) Cancel(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid dunning run ID")
	}

	if err := h.dunningService.Cancel(c.Context(), id); err != nil {
		return writeError(c, 400, "CANCEL_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "dunning run cancelled"})
}

// Retry handles POST /api/v1/dunning/:id/retry.
func (h *DunningHandler) Retry(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid dunning run ID")
	}

	run, err := h.dunningService.Retry(c.Context(), id)
	if err != nil {
		return writeError(c, 400, "RETRY_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": run})
}

// ProcessDue handles POST /api/v1/dunning/process-due.
func (h *DunningHandler) ProcessDue(c *fiber.Ctx) error {
	count, err := h.dunningService.ProcessDue(c.Context())
	if err != nil {
		return writeError(c, 400, "PROCESS_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"processed": count}})
}

// SettlementHandler exposes settlement endpoints.
type SettlementHandler struct {
	settlementService *service.SettlementService
}

// NewSettlementHandler creates a new SettlementHandler.
func NewSettlementHandler(settlementService *service.SettlementService) *SettlementHandler {
	return &SettlementHandler{settlementService: settlementService}
}

// Run handles POST /api/v1/settlements/run.
func (h *SettlementHandler) Run(c *fiber.Ctx) error {
	var req service.RunSettlementRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	result, err := h.settlementService.Run(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "RUN_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": result})
}

// GetRun handles GET /api/v1/settlements/runs/:id.
func (h *SettlementHandler) GetRun(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid settlement run ID")
	}

	run, err := h.settlementService.GetRun(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": run})
}

// ListRuns handles GET /api/v1/settlements/runs.
func (h *SettlementHandler) ListRuns(c *fiber.Ctx) error {
	from := c.Query("from")
	to := c.Query("to")
	if from == "" || to == "" {
		return writeError(c, 400, "INVALID_REQUEST", "from and to query parameters required")
	}

	runs, err := h.settlementService.ListRuns(c.Context(), from, to)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": runs})
}

// ListRunsByStatus handles GET /api/v1/settlements/runs/status/:status.
func (h *SettlementHandler) ListRunsByStatus(c *fiber.Ctx) error {
	status := c.Params("status")

	runs, err := h.settlementService.ListRunsByStatus(c.Context(), status)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": runs})
}

// CancelRun handles DELETE /api/v1/settlements/runs/:id.
func (h *SettlementHandler) CancelRun(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid settlement run ID")
	}

	if err := h.settlementService.CancelRun(c.Context(), id); err != nil {
		return writeError(c, 400, "CANCEL_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "settlement run cancelled"})
}

// GetSettlement handles GET /api/v1/settlements/:id.
func (h *SettlementHandler) GetSettlement(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid settlement ID")
	}

	settlement, err := h.settlementService.GetSettlement(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": settlement})
}

// ListSettlementsByRun handles GET /api/v1/settlements/runs/:runID/settlements.
func (h *SettlementHandler) ListSettlementsByRun(c *fiber.Ctx) error {
	runID, err := strconv.ParseInt(c.Params("runID"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid settlement run ID")
	}

	settlements, err := h.settlementService.ListSettlementsByRun(c.Context(), runID)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": settlements})
}

// ListSettlementsByRestaurant handles GET /api/v1/settlements/restaurant/:restaurantID.
func (h *SettlementHandler) ListSettlementsByRestaurant(c *fiber.Ctx) error {
	restaurantID, err := strconv.ParseInt(c.Params("restaurantID"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	settlements, err := h.settlementService.ListSettlementsByRestaurant(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": settlements})
}

// ListSettlementsByDateRange handles GET /api/v1/settlements/date-range.
func (h *SettlementHandler) ListSettlementsByDateRange(c *fiber.Ctx) error {
	from := c.Query("from")
	to := c.Query("to")
	if from == "" || to == "" {
		return writeError(c, 400, "INVALID_REQUEST", "from and to query parameters required")
	}

	settlements, err := h.settlementService.ListSettlementsByDateRange(c.Context(), from, to)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": settlements})
}

// UpdateSettlementStatus handles PUT /api/v1/settlements/:id/status.
func (h *SettlementHandler) UpdateSettlementStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid settlement ID")
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.settlementService.UpdateSettlementStatus(c.Context(), id, req.Status); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "status updated"})
}

// GetSettlementSummary handles GET /api/v1/settlements/runs/:runID/summary.
func (h *SettlementHandler) GetSettlementSummary(c *fiber.Ctx) error {
	runID, err := strconv.ParseInt(c.Params("runID"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid settlement run ID")
	}

	summary, err := h.settlementService.GetSettlementSummary(c.Context(), runID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": summary})
}
package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/engagement/internal/service"
)

// AffiliateHandler exposes affiliate/referral endpoints.
type AffiliateHandler struct {
	affiliateService *service.AffiliateReferralService
}

func NewAffiliateHandler(a *service.AffiliateReferralService) *AffiliateHandler {
	return &AffiliateHandler{affiliateService: a}
}

func (h *AffiliateHandler) CreateCode(c *fiber.Ctx) error {
	var req service.CreateAffiliateCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.affiliateService.CreateAffiliateCode(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "CREATE_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

func (h *AffiliateHandler) ApplyReferral(c *fiber.Ctx) error {
	var req service.ApplyReferralRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	if err := h.affiliateService.ApplyReferral(c.Context(), req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "APPLY_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

func (h *AffiliateHandler) Stats(c *fiber.Ctx) error {
	referrerID, _ := strconv.ParseInt(c.Params("referrerID"), 10, 64)
	count, err := h.affiliateService.GetReferralStats(c.Context(), referrerID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "STATS_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"referral_count": count}})
}

// ListCodes handles GET /api/v1/referrals/affiliates.
func (h *AffiliateHandler) ListCodes(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 50)
	codes, err := h.affiliateService.ListCodes(c.Context(), offset, limit)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": codes})
}

// FraudDetectionHandler exposes fraud detection endpoints.
type FraudDetectionHandler struct {
	fraudDetection *service.FraudDetectionService
}

func NewFraudDetectionHandler(f *service.FraudDetectionService) *FraudDetectionHandler {
	return &FraudDetectionHandler{fraudDetection: f}
}

func (h *FraudDetectionHandler) Evaluate(c *fiber.Ctx) error {
	var req service.EvaluateRiskRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.fraudDetection.EvaluateRisk(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "EVALUATE_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

func (h *FraudDetectionHandler) ListCases(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	cases, err := h.fraudDetection.ListFraudCases(c.Context(), c.Query("status", ""), offset, limit)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": cases})
}

// GetStats handles GET /api/v1/fraud/stats.
func (h *FraudDetectionHandler) GetStats(c *fiber.Ctx) error {
	// Return basic fraud statistics
	// In a real implementation, this would aggregate from the repository
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"total_cases":     0,
			"open_cases":      0,
			"resolved_cases":  0,
			"critical_risk":   0,
			"high_risk":       0,
			"medium_risk":     0,
			"low_risk":        0,
		},
	})
}

// SupportChatHandler exposes support chat room endpoints.
type SupportChatHandler struct {
	supportChat *service.SupportChatService
}

func NewSupportChatHandler(s *service.SupportChatService) *SupportChatHandler {
	return &SupportChatHandler{supportChat: s}
}

func (h *SupportChatHandler) CreateRoom(c *fiber.Ctx) error {
	var req service.CreateSupportRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.supportChat.CreateRoom(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "CREATE_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

func (h *SupportChatHandler) SendMessage(c *fiber.Ctx) error {
	var req service.SendSupportMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.supportChat.SendMessage(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "SEND_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

func (h *SupportChatHandler) RaiseAlert(c *fiber.Ctx) error {
	var req service.RaiseFraudAlertRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.supportChat.RaiseFraudAlert(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ALERT_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

// OrderLiveHandler exposes order live update endpoints.
type OrderLiveHandler struct {
	liveService *service.OrderLiveUpdateService
}

func NewOrderLiveHandler(s *service.OrderLiveUpdateService) *OrderLiveHandler {
	return &OrderLiveHandler{liveService: s}
}

func (h *OrderLiveHandler) Publish(c *fiber.Ctx) error {
	orderID, _ := strconv.ParseInt(c.Params("orderID"), 10, 64)
	var req struct {
		EventType string `json:"event_type"`
		Payload   string `json:"payload"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	if err := h.liveService.Publish(c.Context(), orderID, req.EventType, req.Payload); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "PUBLISH_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true})
}

func (h *OrderLiveHandler) List(c *fiber.Ctx) error {
	orderID, _ := strconv.ParseInt(c.Params("orderID"), 10, 64)
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	updates, err := h.liveService.GetOrderUpdates(c.Context(), orderID, offset, limit)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": updates})
}

// LoyaltyHandler exposes loyalty points + reconciliation.
type LoyaltyHandler struct {
	loyaltyService *service.LoyaltyService
	recon          *service.LoyaltyReconciliationService
}

func NewLoyaltyHandler(s *service.LoyaltyService) *LoyaltyHandler {
	return &LoyaltyHandler{loyaltyService: s, recon: service.NewLoyaltyReconciliationService()}
}

func (h *LoyaltyHandler) GetPoints(c *fiber.Ctx) error {
	customerID, _ := strconv.ParseInt(c.Params("customerID"), 10, 64)
	resp, err := h.loyaltyService.GetLoyaltyPoints(c.Context(), customerID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "NOT_FOUND", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

func (h *LoyaltyHandler) Credit(c *fiber.Ctx) error {
	var req service.CreditPointsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.loyaltyService.CreditPoints(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "CREDIT_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

func (h *LoyaltyHandler) Redeem(c *fiber.Ctx) error {
	customerID, _ := strconv.ParseInt(c.Query("customer_id", "0"), 10, 64)
	points, _ := strconv.Atoi(c.Query("points", "0"))
	if err := h.loyaltyService.RedeemPoints(c.Context(), customerID, points); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "REDEEM_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true})
}

// Reconcile handles GET /api/v1/loyalty/reconcile.
func (h *LoyaltyHandler) Reconcile(c *fiber.Ctx) error {
	ledger, _ := strconv.ParseInt(c.Query("ledger", "0"), 10, 64)
	balance, _ := strconv.ParseInt(c.Query("balance", "0"), 10, 64)
	delta, ok := h.recon.Reconcile(ledger, balance)
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"delta": delta, "balanced": ok}})
}

// GetMyPoints handles GET /api/v1/loyalty/me.
func (h *LoyaltyHandler) GetMyPoints(c *fiber.Ctx) error {
	principalID := c.Locals("principalID")
	if principalID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}
	customerID, ok := principalID.(int64)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "invalid principal",
		})
	}
	resp, err := h.loyaltyService.GetLoyaltyPoints(c.Context(), customerID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "NOT_FOUND", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// ChatSessionHandler exposes chat session endpoints.
type ChatSessionHandler struct {
	sessionService *service.ChatSessionService
}

func NewChatSessionHandler(s *service.ChatSessionService) *ChatSessionHandler {
	return &ChatSessionHandler{sessionService: s}
}

func (h *ChatSessionHandler) Create(c *fiber.Ctx) error {
	var req service.CreateChatSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	resp, err := h.sessionService.CreateSession(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "CREATE_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

func (h *ChatSessionHandler) Get(c *fiber.Ctx) error {
	resp, err := h.sessionService.GetSession(c.Context(), c.Params("sessionID"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "NOT_FOUND", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

func (h *ChatSessionHandler) SendMessage(c *fiber.Ctx) error {
	var req service.SendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	req.SessionID = c.Params("sessionID")
	resp, err := h.sessionService.SendMessage(c.Context(), req)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "SEND_FAILED", "message": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

func (h *ChatSessionHandler) ListMessages(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	msgs, err := h.sessionService.ListMessages(c.Context(), c.Params("sessionID"), offset, limit)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": msgs})
}

// SupportBotHandler exposes the support bot.
type SupportBotHandler struct {
	bot *service.SupportBotService
}

func NewSupportBotHandler(bot *service.SupportBotService) *SupportBotHandler {
	return &SupportBotHandler{bot: bot}
}

func (h *SupportBotHandler) Answer(c *fiber.Ctx) error {
	var req struct {
		Query string `json:"query"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"answer": h.bot.Answer(c.Context(), req.Query)}})
}
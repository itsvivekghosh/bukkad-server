package handler

import (
	"bufio"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type EngagementHandler struct {
	service *service.EngagementService
}

func NewEngagementHandler(s *service.EngagementService) *EngagementHandler {
	return &EngagementHandler{service: s}
}

func (h *EngagementHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1")

	// Loyalty
	api.Get("/customers/:customerId/loyalty", h.GetLoyalty)
	api.Post("/customers/:customerId/loyalty/credit", h.CreditLoyalty)
	api.Post("/customers/:customerId/loyalty/redeem", h.RedeemLoyalty)
	api.Get("/customers/:customerId/loyalty/calculate", h.CalculateLoyalty)

	// Referrals
	api.Get("/customers/:customerId/referral/code", h.GetReferralCode)
	api.Get("/customers/:customerId/referral/stats", h.GetReferralStats)
	api.Post("/referral/apply", h.ApplyReferral)
	api.Get("/referrals/affiliates", h.ListAffiliates)
	api.Post("/referrals/affiliates", h.CreateAffiliate)
	api.Put("/referrals/affiliates/:affiliateId", h.UpdateAffiliate)
	api.Delete("/referrals/affiliates/:affiliateId", h.DeleteAffiliate)
	api.Get("/referrals/affiliates/:affiliateId/stats", h.GetAffiliateStats)
	api.Post("/referrals/customers/:customerId/code", h.GenerateReferralCode)
	api.Get("/referrals/customers/:customerId/info", h.GetReferralInfo)
	api.Post("/referrals/generate", h.GenerateReferral)
	api.Post("/referrals/internal/affiliate-signup", h.InternalAffiliateSignup)
	api.Post("/referrals/internal/apply", h.InternalApplyReferral)
	api.Post("/referrals/internal/code", h.InternalGenerateCode)
	api.Get("/referrals/rewards", h.GetRewards)
	api.Post("/referrals/validate", h.ValidateReferral)
	api.Get("/referrals/validate/:code", h.ValidateReferralCode)

	// Campaigns
	api.Get("/campaigns/active", h.GetActiveCampaigns)
	api.Get("/campaigns/:campaignId", h.GetCampaign)
	api.Get("/campaigns/best-discount", h.GetBestDiscount)

	// Fraud
	api.Get("/fraud/cases", h.GetFraudCases)
	api.Get("/fraud/cases/:caseId", h.GetFraudCase)
	api.Post("/fraud/cases/:caseId/review", h.ReviewFraudCase)
	api.Get("/fraud/config", h.GetFraudConfig)
	api.Get("/fraud/health", h.GetFraudHealth)
	api.Get("/fraud/stats", h.GetFraudStats)
	api.Get("/support/chat/fraud/alerts", h.GetFraudAlerts)
	api.Get("/support/chat/fraud/alerts/stats", h.GetFraudAlertStats)
	api.Post("/support/chat/fraud/alerts/:publicId/review", h.ReviewFraudAlert)
	api.Get("/support/chat/fraud/stats", h.GetSupportFraudStats)

	// Chat
	api.Post("/chat/sessions", h.CreateChatSession)
	api.Get("/chat/sessions/:sessionId", h.GetChatSession)
	api.Post("/chat/sessions/:sessionId/close", h.CloseChatSession)
	api.Post("/chat/sessions/:sessionId/messages", h.SendChatMessage)
	api.Get("/chat/sessions/:sessionId/messages", h.GetChatMessages)
	api.Post("/chat/messages/:messageId/attachments", h.AddMessageAttachments)

	// Social
	api.Post("/social/posts", h.CreatePost)
	api.Get("/social/posts/:id", h.GetPost)
	api.Delete("/social/posts/:id", h.DeletePost)
	api.Post("/social/posts/:postId/comments", h.AddComment)
	api.Get("/social/posts/:postId/comments", h.GetComments)
	api.Post("/social/posts/:postId/like", h.LikePost)
	api.Delete("/social/posts/:postId/like", h.UnlikePost)
	api.Post("/social/posts/:postId/order", h.OrderFromPost)
	api.Get("/social/posts/restaurant/:restaurantId", h.GetPostsByRestaurant)
	api.Get("/social/posts/user/:userId", h.GetPostsByUser)
	api.Get("/social/feed/nearby", h.GetNearbyFeed)

	// Survey
	api.Get("/home/trending", h.GetTrending)
	api.Get("/restaurants/public/:restaurantId/survey-ratings", h.GetSurveyRatings)
	api.Post("/reviews/survey", h.SubmitSurvey)

	// Support chat
	api.Post("/support/chat/rooms", h.CreateSupportRoom)
	api.Get("/support/chat/rooms", h.ListSupportRooms)
	api.Get("/support/chat/rooms/:publicId", h.GetSupportRoom)
	api.Get("/support/chat/rooms/:roomId/messages", h.GetSupportMessages)
	api.Post("/support/chat/rooms/:roomId/messages", h.SendSupportMessage)
	api.Post("/support/chat/rooms/:roomId/messages/:messageId/attachments", h.AddSupportMessageAttachments)

	// Live
	api.Post("/live/chatbot/sessions/:sessionId/message", h.SendBotMessage)
	api.Get("/live/chatbot/sessions/:sessionId/stream", h.ChatbotStream)
	api.Post("/live/kitchen/:restaurantId/broadcast", h.KitchenBroadcast)
	api.Get("/live/kitchen/:restaurantId", h.KitchenStream)
	api.Post("/live/order/:orderId/broadcast", h.OrderBroadcast)
	api.Get("/live/order/:orderId", h.OrderStream)
	api.Post("/live/rider/:agentId/broadcast", h.RiderBroadcast)
	api.Get("/live/rider/:agentId", h.RiderStream)
	api.Get("/live/stats/connections", h.GetLiveConnectionStats)

	// Support tickets (Java SupportTicketController: /api/v1/support/tickets)
	api.Get("/support/tickets", h.ListSupportTickets)
	api.Post("/support/tickets", h.CreateSupportTicket)

	// Notifications
	api.Post("/notifications/test", h.TestNotification)

	// Loyalty points alias (Java LoyaltySelfController: /api/v1/customers/loyalty-points)
	api.Get("/customers/loyalty-points", h.GetLoyaltyPoints)
}

// ==================== LOYALTY HANDLERS ====================

func (h *EngagementHandler) GetLoyalty(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	points, err := h.service.GetLoyaltyPoints(c.Context(), customerID)
	if err != nil {
		// No loyalty account yet -> return 0 points (not an error)
		if strings.Contains(err.Error(), "no rows") {
			return c.JSON(fiber.Map{"customer_id": customerID, "points": 0})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"customer_id": customerID, "points": points})
}

func (h *EngagementHandler) CreditLoyalty(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	var req struct {
		Points int `json:"points" validate:"required,gt=0"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	newTotal, err := h.service.CreditLoyaltyPoints(c.Context(), customerID, req.Points)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"customer_id": customerID, "points": newTotal})
}

func (h *EngagementHandler) RedeemLoyalty(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	var req struct {
		Points int `json:"points" validate:"required,gt=0"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	newTotal, err := h.service.RedeemLoyaltyPoints(c.Context(), customerID, req.Points)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"customer_id": customerID, "points": newTotal})
}

func (h *EngagementHandler) CalculateLoyalty(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	points, err := h.service.CalculateLoyaltyPoints(c.Context(), customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"customer_id": customerID, "calculated_points": points})
}

// ==================== REFERRAL HANDLERS ====================

func (h *EngagementHandler) GetReferralCode(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	rc, err := h.service.GetReferralCode(c.Context(), customerID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "referral code not found"})
	}
	return c.JSON(rc)
}

func (h *EngagementHandler) GetReferralStats(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	stats, err := h.service.GetReferralStats(c.Context(), customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

func (h *EngagementHandler) ApplyReferral(c *fiber.Ctx) error {
	var req struct {
		CustomerID string `json:"customer_id" validate:"required"`
		Code       string `json:"code" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.ApplyReferral(c.Context(), req.CustomerID, req.Code)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "referral applied successfully"})
}

func (h *EngagementHandler) ListAffiliates(c *fiber.Ctx) error {
	affiliates, err := h.service.ListAffiliates(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"affiliates": affiliates})
}

func (h *EngagementHandler) CreateAffiliate(c *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	rc, err := h.service.CreateAffiliate(c.Context(), req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(rc)
}

func (h *EngagementHandler) UpdateAffiliate(c *fiber.Ctx) error {
	affiliateID := c.Params("affiliateId")
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.UpdateAffiliate(c.Context(), affiliateID, req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "affiliate updated"})
}

func (h *EngagementHandler) DeleteAffiliate(c *fiber.Ctx) error {
	affiliateID := c.Params("affiliateId")
	err := h.service.DeleteAffiliate(c.Context(), affiliateID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "affiliate deleted"})
}

func (h *EngagementHandler) GetAffiliateStats(c *fiber.Ctx) error {
	affiliateID := c.Params("affiliateId")
	stats, err := h.service.GetAffiliateStats(c.Context(), affiliateID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

func (h *EngagementHandler) GenerateReferralCode(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	code, err := h.service.GenerateReferralCode(c.Context(), customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"code": code})
}

func (h *EngagementHandler) GetReferralInfo(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	rc, err := h.service.GetReferralCode(c.Context(), customerID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "referral code not found"})
	}
	return c.JSON(rc)
}

func (h *EngagementHandler) GenerateReferral(c *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	rc, err := h.service.GenerateReferral(c.Context(), req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(rc)
}

func (h *EngagementHandler) InternalAffiliateSignup(c *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	rc, err := h.service.InternalAffiliateSignup(c.Context(), req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(rc)
}

func (h *EngagementHandler) InternalApplyReferral(c *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
		Code   string `json:"code" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.InternalApplyReferral(c.Context(), req.UserID, req.Code)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "referral applied"})
}

func (h *EngagementHandler) InternalGenerateCode(c *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	code, err := h.service.InternalGenerateCode(c.Context(), req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"code": code})
}

func (h *EngagementHandler) GetRewards(c *fiber.Ctx) error {
	rewards, err := h.service.GetRewards(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"rewards": rewards})
}

func (h *EngagementHandler) ValidateReferral(c *fiber.Ctx) error {
	var req struct {
		Code string `json:"code" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	valid, err := h.service.ValidateReferral(c.Context(), req.Code)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"valid": valid})
}

func (h *EngagementHandler) ValidateReferralCode(c *fiber.Ctx) error {
	code := c.Params("code")
	valid, err := h.service.ValidateReferralCode(c.Context(), code)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"valid": valid})
}

// ==================== CAMPAIGN HANDLERS ====================

func (h *EngagementHandler) GetActiveCampaigns(c *fiber.Ctx) error {
	campaigns, err := h.service.GetActiveCampaigns(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"campaigns": campaigns})
}

func (h *EngagementHandler) GetCampaign(c *fiber.Ctx) error {
	campaignID := c.Params("campaignId")
	campaign, err := h.service.GetCampaign(c.Context(), campaignID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "campaign not found"})
	}
	return c.JSON(campaign)
}

func (h *EngagementHandler) GetBestDiscount(c *fiber.Ctx) error {
	discount, err := h.service.GetBestDiscount(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"best_discount": discount})
}

// ==================== FRAUD HANDLERS ====================

func (h *EngagementHandler) GetFraudCases(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	cases, err := h.service.GetFraudCases(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"cases": cases})
}

func (h *EngagementHandler) GetFraudCase(c *fiber.Ctx) error {
	caseID := c.Params("caseId")
	caseData, err := h.service.GetFraudCase(c.Context(), caseID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "case not found"})
	}
	return c.JSON(caseData)
}

func (h *EngagementHandler) ReviewFraudCase(c *fiber.Ctx) error {
	caseID := c.Params("caseId")
	var req struct {
		Status string `json:"status" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.ReviewFraudCase(c.Context(), caseID, req.Status)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "case reviewed"})
}

func (h *EngagementHandler) GetFraudConfig(c *fiber.Ctx) error {
	config, err := h.service.GetFraudConfig(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(config)
}

func (h *EngagementHandler) GetFraudHealth(c *fiber.Ctx) error {
	health, err := h.service.GetFraudHealth(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(health)
}

func (h *EngagementHandler) GetFraudStats(c *fiber.Ctx) error {
	stats, err := h.service.GetFraudStats(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

func (h *EngagementHandler) GetFraudAlerts(c *fiber.Ctx) error {
	alerts, err := h.service.GetFraudAlerts(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"alerts": alerts})
}

func (h *EngagementHandler) GetFraudAlertStats(c *fiber.Ctx) error {
	stats, err := h.service.GetFraudAlertStats(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

func (h *EngagementHandler) ReviewFraudAlert(c *fiber.Ctx) error {
	alertID := c.Params("publicId")
	var req struct {
		Status string `json:"status" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.ReviewFraudAlert(c.Context(), alertID, req.Status)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "alert reviewed"})
}

func (h *EngagementHandler) GetSupportFraudStats(c *fiber.Ctx) error {
	stats, err := h.service.GetSupportFraudStats(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

// ==================== CHAT HANDLERS ====================

func (h *EngagementHandler) CreateChatSession(c *fiber.Ctx) error {
	var req struct {
		UserID       string `json:"user_id" validate:"required"`
		RestaurantID string `json:"restaurant_id" validate:"required"`
		AgentID      string `json:"agent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	session, err := h.service.CreateChatSession(c.Context(), req.UserID, req.RestaurantID, req.AgentID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(session)
}

func (h *EngagementHandler) GetChatSession(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	session, err := h.service.GetChatSession(c.Context(), sessionID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "session not found"})
	}
	return c.JSON(session)
}

func (h *EngagementHandler) CloseChatSession(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	err := h.service.CloseChatSession(c.Context(), sessionID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "session closed"})
}

func (h *EngagementHandler) SendChatMessage(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	var req struct {
		SenderID   string                 `json:"sender_id" validate:"required"`
		SenderType string                 `json:"sender_type" validate:"required"`
		Content    string                 `json:"content" validate:"required"`
		Metadata   map[string]interface{} `json:"metadata"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	msg, err := h.service.SendChatMessage(c.Context(), sessionID, req.SenderID, req.SenderType, req.Content, req.Metadata)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(msg)
}

func (h *EngagementHandler) GetChatMessages(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	messages, err := h.service.GetChatMessages(c.Context(), sessionID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"messages": messages})
}

func (h *EngagementHandler) AddMessageAttachments(c *fiber.Ctx) error {
	messageID := c.Params("messageId")
	var req struct {
		Attachments []string `json:"attachments" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.AddMessageAttachments(c.Context(), messageID, req.Attachments)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "attachments added"})
}

// ==================== SOCIAL HANDLERS ====================

func (h *EngagementHandler) CreatePost(c *fiber.Ctx) error {
	var req struct {
		UserID       string   `json:"user_id" validate:"required"`
		Content      string   `json:"content" validate:"required"`
		RestaurantID string   `json:"restaurant_id"`
		MediaURLs    []string `json:"media_urls"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	post, err := h.service.CreatePost(c.Context(), req.UserID, req.Content, req.RestaurantID, req.MediaURLs)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(post)
}

func (h *EngagementHandler) GetPost(c *fiber.Ctx) error {
	postID := c.Params("id")
	post, err := h.service.GetPost(c.Context(), postID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "post not found"})
	}
	return c.JSON(post)
}

func (h *EngagementHandler) DeletePost(c *fiber.Ctx) error {
	postID := c.Params("id")
	userID := c.Query("user_id")
	err := h.service.DeletePost(c.Context(), postID, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "post deleted"})
}

func (h *EngagementHandler) AddComment(c *fiber.Ctx) error {
	postID := c.Params("postId")
	var req struct {
		UserID  string `json:"user_id" validate:"required"`
		Content string `json:"content" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	comment, err := h.service.AddComment(c.Context(), postID, req.UserID, req.Content)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(comment)
}

func (h *EngagementHandler) GetComments(c *fiber.Ctx) error {
	postID := c.Params("postId")
	comments, err := h.service.GetComments(c.Context(), postID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"comments": comments})
}

func (h *EngagementHandler) LikePost(c *fiber.Ctx) error {
	postID := c.Params("postId")
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.LikePost(c.Context(), postID, req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "post liked"})
}

func (h *EngagementHandler) UnlikePost(c *fiber.Ctx) error {
	postID := c.Params("postId")
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.UnlikePost(c.Context(), postID, req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "post unliked"})
}

func (h *EngagementHandler) OrderFromPost(c *fiber.Ctx) error {
	postID := c.Params("postId")
	userID := c.Query("user_id")
	orderID, err := h.service.OrderFromPost(c.Context(), postID, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"order_id": orderID})
}

// ==================== SURVEY HANDLERS ====================

func (h *EngagementHandler) GetTrending(c *fiber.Ctx) error {
	posts, err := h.service.GetTrending(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"trending": posts})
}

func (h *EngagementHandler) GetSurveyRatings(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	ratings, err := h.service.GetSurveyRatings(c.Context(), restaurantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(ratings)
}

func (h *EngagementHandler) SubmitSurvey(c *fiber.Ctx) error {
	var req struct {
		UserID    string                 `json:"user_id" validate:"required"`
		SurveyID  string                 `json:"survey_id" validate:"required"`
		Answers   map[string]interface{} `json:"answers" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	response, err := h.service.SubmitSurvey(c.Context(), req.UserID, req.SurveyID, req.Answers)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(response)
}

// ==================== SUPPORT CHAT HANDLERS ====================

func (h *EngagementHandler) CreateSupportRoom(c *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	room, err := h.service.CreateSupportRoom(c.Context(), req.UserID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(room)
}

func (h *EngagementHandler) ListSupportRooms(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	rooms, err := h.service.ListSupportRooms(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"rooms": rooms})
}

func (h *EngagementHandler) GetSupportRoom(c *fiber.Ctx) error {
	roomID := c.Params("publicId")
	room, err := h.service.GetSupportRoom(c.Context(), roomID)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "room not found"})
	}
	return c.JSON(room)
}

func (h *EngagementHandler) GetSupportMessages(c *fiber.Ctx) error {
	roomID := c.Params("roomId")
	messages, err := h.service.GetSupportMessages(c.Context(), roomID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"messages": messages})
}

func (h *EngagementHandler) SendSupportMessage(c *fiber.Ctx) error {
	roomID := c.Params("roomId")
	var req struct {
		SenderID string `json:"sender_id" validate:"required"`
		Content  string `json:"content" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.SendSupportMessage(c.Context(), roomID, req.SenderID, req.Content)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "message sent"})
}

// ==================== LIVE HANDLERS ====================

func (h *EngagementHandler) SendBotMessage(c *fiber.Ctx) error {
	sessionID := c.Params("sessionId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.SendBotMessage(c.Context(), sessionID, req.Message)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "bot message sent"})
}

func (h *EngagementHandler) KitchenBroadcast(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.KitchenBroadcast(c.Context(), restaurantID, req.Message)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "broadcast sent"})
}

func (h *EngagementHandler) OrderBroadcast(c *fiber.Ctx) error {
	orderID := c.Params("orderId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.OrderBroadcast(c.Context(), orderID, req.Message)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "broadcast sent"})
}

func (h *EngagementHandler) RiderBroadcast(c *fiber.Ctx) error {
	agentID := c.Params("agentId")
	var req struct {
		Message string `json:"message" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.RiderBroadcast(c.Context(), agentID, req.Message)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "broadcast sent"})
}

// ==================== NOTIFICATION HANDLERS ====================

func (h *EngagementHandler) TestNotification(c *fiber.Ctx) error {
	var req struct {
		UserID   string `json:"user_id" validate:"required"`
		Channel  string `json:"channel" validate:"required"`
		Template string `json:"template" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	err := h.service.TestNotification(c.Context(), req.UserID, req.Channel, req.Template)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "notification sent"})
}

func (h *EngagementHandler) InternalAffiliateSignupDuplicate(c *fiber.Ctx) error {
	return h.InternalAffiliateSignup(c)
}

func (h *EngagementHandler) InternalApplyReferralDuplicate(c *fiber.Ctx) error {
	return h.InternalApplyReferral(c)
}

func (h *EngagementHandler) InternalGenerateCodeDuplicate(c *fiber.Ctx) error {
	return h.InternalGenerateCode(c)
}

func (h *EngagementHandler) GetRewardsDuplicate(c *fiber.Ctx) error {
	return h.GetRewards(c)
}

func (h *EngagementHandler) ValidateReferralDuplicate(c *fiber.Ctx) error {
	return h.ValidateReferral(c)
}

func (h *EngagementHandler) ValidateReferralCodeDuplicate(c *fiber.Ctx) error {
	return h.ValidateReferralCode(c)
}

// ==================== CAMPAIGN HANDLERS (duplicate) ====================

func (h *EngagementHandler) GetActiveCampaignsDuplicate(c *fiber.Ctx) error {
	return h.GetActiveCampaigns(c)
}

func (h *EngagementHandler) GetCampaignDuplicate(c *fiber.Ctx) error {
	return h.GetCampaign(c)
}

func (h *EngagementHandler) GetBestDiscountDuplicate(c *fiber.Ctx) error {
	return h.GetBestDiscount(c)
}

// ==================== FRAUD HANDLERS (duplicate) ====================

func (h *EngagementHandler) GetFraudCasesDuplicate(c *fiber.Ctx) error {
	return h.GetFraudCases(c)
}

func (h *EngagementHandler) GetFraudCaseDuplicate(c *fiber.Ctx) error {
	return h.GetFraudCase(c)
}

func (h *EngagementHandler) ReviewFraudCaseDuplicate(c *fiber.Ctx) error {
	return h.ReviewFraudCase(c)
}

func (h *EngagementHandler) GetFraudConfigDuplicate(c *fiber.Ctx) error {
	return h.GetFraudConfig(c)
}

func (h *EngagementHandler) GetFraudHealthDuplicate(c *fiber.Ctx) error {
	return h.GetFraudHealth(c)
}

func (h *EngagementHandler) GetFraudStatsDuplicate(c *fiber.Ctx) error {
	return h.GetFraudStats(c)
}

func (h *EngagementHandler) GetFraudAlertsDuplicate(c *fiber.Ctx) error {
	return h.GetFraudAlerts(c)
}

func (h *EngagementHandler) GetFraudAlertStatsDuplicate(c *fiber.Ctx) error {
	return h.GetFraudAlertStats(c)
}

func (h *EngagementHandler) ReviewFraudAlertDuplicate(c *fiber.Ctx) error {
	return h.ReviewFraudAlert(c)
}

func (h *EngagementHandler) GetSupportFraudStatsDuplicate(c *fiber.Ctx) error {
	return h.GetSupportFraudStats(c)
}

// ==================== CHAT HANDLERS (duplicate) ====================

func (h *EngagementHandler) CreateChatSessionDuplicate(c *fiber.Ctx) error {
	return h.CreateChatSession(c)
}

func (h *EngagementHandler) GetChatSessionDuplicate(c *fiber.Ctx) error {
	return h.GetChatSession(c)
}

func (h *EngagementHandler) CloseChatSessionDuplicate(c *fiber.Ctx) error {
	return h.CloseChatSession(c)
}

func (h *EngagementHandler) SendChatMessageDuplicate(c *fiber.Ctx) error {
	return h.SendChatMessage(c)
}

func (h *EngagementHandler) GetChatMessagesDuplicate(c *fiber.Ctx) error {
	return h.GetChatMessages(c)
}

func (h *EngagementHandler) AddMessageAttachmentsDuplicate(c *fiber.Ctx) error {
	return h.AddMessageAttachments(c)
}

// ==================== SOCIAL HANDLERS (duplicate) ====================

func (h *EngagementHandler) CreatePostDuplicate(c *fiber.Ctx) error {
	return h.CreatePost(c)
}

func (h *EngagementHandler) GetPostDuplicate(c *fiber.Ctx) error {
	return h.GetPost(c)
}

func (h *EngagementHandler) DeletePostDuplicate(c *fiber.Ctx) error {
	return h.DeletePost(c)
}

func (h *EngagementHandler) AddCommentDuplicate(c *fiber.Ctx) error {
	return h.AddComment(c)
}

func (h *EngagementHandler) GetCommentsDuplicate(c *fiber.Ctx) error {
	return h.GetComments(c)
}

func (h *EngagementHandler) LikePostDuplicate(c *fiber.Ctx) error {
	return h.LikePost(c)
}

func (h *EngagementHandler) UnlikePostDuplicate(c *fiber.Ctx) error {
	return h.UnlikePost(c)
}

func (h *EngagementHandler) OrderFromPostDuplicate(c *fiber.Ctx) error {
	return h.OrderFromPost(c)
}

// ==================== SURVEY HANDLERS (duplicate) ====================

func (h *EngagementHandler) GetTrendingDuplicate(c *fiber.Ctx) error {
	return h.GetTrending(c)
}

func (h *EngagementHandler) ValidateReferralDuplicate2(c *fiber.Ctx) error {
	return h.ValidateReferral(c)
}

func (h *EngagementHandler) ValidateReferralCodeDuplicate2(c *fiber.Ctx) error {
	return h.ValidateReferralCode(c)
}
// ==================== MISSING SOCIAL HANDLERS ====================

// GetPostsByRestaurant handles GET /api/v1/social/posts/restaurant/:restaurantId.
func (h *EngagementHandler) GetPostsByRestaurant(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	posts, err := h.service.GetPostsByRestaurant(c.Context(), restaurantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"posts": posts})
}

// GetPostsByUser handles GET /api/v1/social/posts/user/:userId.
func (h *EngagementHandler) GetPostsByUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	posts, err := h.service.GetPostsByUser(c.Context(), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"posts": posts})
}

// GetNearbyFeed handles GET /api/v1/social/feed/nearby.
func (h *EngagementHandler) GetNearbyFeed(c *fiber.Ctx) error {
	lat := c.QueryFloat("lat", 0)
	lng := c.QueryFloat("lng", 0)
	radius := c.QueryFloat("radius", 5)
	posts, err := h.service.GetNearbyFeed(c.Context(), lat, lng, radius)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"posts": posts})
}

// GetLiveConnectionStats handles GET /api/v1/live/stats/connections.
func (h *EngagementHandler) GetLiveConnectionStats(c *fiber.Ctx) error {
	stats, err := h.service.GetLiveConnectionStats(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

// AddSupportMessageAttachments handles POST /api/v1/support/chat/rooms/:roomId/messages/:messageId/attachments.
func (h *EngagementHandler) AddSupportMessageAttachments(c *fiber.Ctx) error {
	messageID := c.Params("messageId")
	// Multipart file upload handling would go here; accept JSON list of URLs as fallback.
	var req struct {
		Attachments []string `json:"attachments"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.service.AddMessageAttachments(c.Context(), messageID, req.Attachments); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "attachments added"})
}

// ==================== MISSING LIVE STREAM / SUPPORT TICKET HANDLERS ====================

// SSEConnection represents a Server-Sent Events connection
type SSEConnection struct {
	ID       string
	Channel  string
	Key      string
	Messages chan string
	Done     chan struct{}
}

// SSEBroker manages SSE connections
type SSEBroker struct {
	mu            sync.RWMutex
	connections   map[string]map[string]map[string]*SSEConnection // channel -> key -> id -> connection
}

func NewSSEBroker() *SSEBroker {
	return &SSEBroker{
		connections: make(map[string]map[string]map[string]*SSEConnection),
	}
}

func (b *SSEBroker) Subscribe(channel, key string) *SSEConnection {
	conn := &SSEConnection{
		ID:       generateConnectionID(),
		Channel:  channel,
		Key:      key,
		Messages: make(chan string, 256),
		Done:     make(chan struct{}),
	}

	b.mu.Lock()
	if b.connections[channel] == nil {
		b.connections[channel] = make(map[string]map[string]*SSEConnection)
	}
	if b.connections[channel][key] == nil {
		b.connections[channel][key] = make(map[string]*SSEConnection)
	}
	b.connections[channel][key][conn.ID] = conn
	b.mu.Unlock()

	return conn
}

func (b *SSEBroker) Unsubscribe(conn *SSEConnection) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if channelConns, ok := b.connections[conn.Channel]; ok {
		if keyConns, ok := channelConns[conn.Key]; ok {
			delete(keyConns, conn.ID)
			if len(keyConns) == 0 {
				delete(channelConns, conn.Key)
			}
		}
		if len(channelConns) == 0 {
			delete(b.connections, conn.Channel)
		}
	}
	close(conn.Done)
}

func (b *SSEBroker) Broadcast(channel, key, message string) {
	b.mu.RLock()
	conns := b.connections[channel][key]
	b.mu.RUnlock()

	for _, conn := range conns {
		select {
		case conn.Messages <- message:
		case <-conn.Done:
		default:
			// Channel full, skip this connection
		}
	}
}

func (b *SSEBroker) GetActiveCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	count := 0
	for _, channelConns := range b.connections {
		for _, keyConns := range channelConns {
			count += len(keyConns)
		}
	}
	return count
}

var sseBroker = NewSSEBroker()

func generateConnectionID() string {
	return time.Now().Format("20060102150405.000000000") + "-" + randomString(8)
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(time.Nanosecond)
	}
	return string(b)
}

// SSEStreamHandler handles Server-Sent Events streaming
func (h *EngagementHandler) SSEStreamHandler(c *fiber.Ctx) error {
	channel := c.Params("channel") // kitchen, rider, order
	key := c.Params("key")         // restaurantId, agentId, orderId

	// Set SSE headers
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	// Get last event ID for replay
	lastEventID := c.Get("Last-Event-ID")

	conn := sseBroker.Subscribe(channel, key)
	defer sseBroker.Unsubscribe(conn)

	// Send initial connection event
	conn.Messages <- "event: connected\ndata: {\"channel\":\"" + channel + "\",\"key\":\"" + key + "\"}\n\n"

	// If there's a last event ID, we could replay missed events here
	if lastEventID != "" {
		conn.Messages <- "event: replay\ndata: {\"last_event_id\":\"" + lastEventID + "\"}\n\n"
	}

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(30 * time.Second) // Heartbeat
		defer ticker.Stop()

		for {
			select {
			case msg := <-conn.Messages:
				if _, err := w.WriteString(msg + "\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-conn.Done:
				return
			case <-ticker.C:
				// Send heartbeat
				if _, err := w.WriteString(": heartbeat\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-c.Context().Done():
				return
			}
		}
	})

	return nil
}

// KitchenStream handles GET /api/v1/live/kitchen/:restaurantId (SSE)
func (h *EngagementHandler) KitchenStream(c *fiber.Ctx) error {
	c.Params("channel", "kitchen")
	c.Params("key", c.Params("restaurantId"))
	return h.SSEStreamHandler(c)
}

// OrderStream handles GET /api/v1/live/order/:orderId (SSE)
func (h *EngagementHandler) OrderStream(c *fiber.Ctx) error {
	c.Params("channel", "order")
	c.Params("key", c.Params("orderId"))
	return h.SSEStreamHandler(c)
}

// RiderStream handles GET /api/v1/live/rider/:agentId (SSE)
func (h *EngagementHandler) RiderStream(c *fiber.Ctx) error {
	c.Params("channel", "rider")
	c.Params("key", c.Params("agentId"))
	return h.SSEStreamHandler(c)
}

// ChatbotStream handles GET /api/v1/live/chatbot/sessions/:sessionId/stream (SSE)
func (h *EngagementHandler) ChatbotStream(c *fiber.Ctx) error {
	c.Params("channel", "chatbot")
	c.Params("key", c.Params("sessionId"))
	return h.SSEStreamHandler(c)
}

func (h *EngagementHandler) ListSupportTickets(c *fiber.Ctx) error {
	tickets, err := h.service.ListSupportTickets(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"tickets": tickets})
}

func (h *EngagementHandler) CreateSupportTicket(c *fiber.Ctx) error {
	var req struct {
		UserID  int64  `json:"user_id"`
		Subject string `json:"subject" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if req.Subject == "" {
		return c.Status(400).JSON(fiber.Map{"error": "subject is required"})
	}
	ticket, err := h.service.CreateSupportTicket(c.Context(), req.UserID, req.Subject)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(ticket)
}

func (h *EngagementHandler) GetLoyaltyPoints(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	if userID == "" {
		userID = c.Params("customerId")
	}
	if userID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "user_id required"})
	}
	points, err := h.service.GetLoyaltyPoints(c.Context(), userID)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return c.JSON(fiber.Map{"user_id": userID, "points": 0})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"user_id": userID, "points": points})
}

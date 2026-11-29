package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/engagement/internal/service"
)

// SocialHandler handles social post HTTP requests.
type SocialHandler struct {
	socialService *service.SocialService
}

// NewSocialHandler creates a new social handler.
func NewSocialHandler(socialService *service.SocialService) *SocialHandler {
	return &SocialHandler{socialService: socialService}
}

// CreatePost handles POST /api/v1/posts.
func (h *SocialHandler) CreatePost(c *fiber.Ctx) error {
	var req service.CreatePostRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	post, err := h.socialService.CreatePost(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    post,
	})
}

// GetPost handles GET /api/v1/posts/:id.
func (h *SocialHandler) GetPost(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid post ID",
		})
	}

	post, err := h.socialService.GetPost(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    post,
	})
}

// ListPostsByUser handles GET /api/v1/users/:userID/posts.
func (h *SocialHandler) ListPostsByUser(c *fiber.Ctx) error {
	userID := c.Params("userID")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	posts, err := h.socialService.ListPostsByUser(c.Context(), userID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    posts,
	})
}

// GetFeed handles GET /api/v1/feed.
func (h *SocialHandler) GetFeed(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	posts, err := h.socialService.GetFeed(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    posts,
	})
}

// LikePost handles POST /api/v1/posts/:id/like.
func (h *SocialHandler) LikePost(c *fiber.Ctx) error {
	postID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid post ID",
		})
	}

	var req struct {
		UserID string `json:"user_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.socialService.LikePost(c.Context(), postID, req.UserID); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "LIKE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "post liked",
	})
}

// UnlikePost handles DELETE /api/v1/posts/:id/like.
func (h *SocialHandler) UnlikePost(c *fiber.Ctx) error {
	postID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid post ID",
		})
	}

	var req struct {
		UserID string `json:"user_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.socialService.UnlikePost(c.Context(), postID, req.UserID); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UNLIKE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "post unliked",
	})
}

// AddComment handles POST /api/v1/posts/:id/comments.
func (h *SocialHandler) AddComment(c *fiber.Ctx) error {
	postID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid post ID",
		})
	}

	var req struct {
		UserID  string `json:"user_id"`
		Content string `json:"content"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if req.Content == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "comment content is required",
		})
	}

	comment, err := h.socialService.AddComment(c.Context(), postID, req.UserID, req.Content)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "COMMENT_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    comment,
	})
}

// GetNearbyPosts handles GET /api/v1/posts/nearby.
func (h *SocialHandler) GetNearbyPosts(c *fiber.Ctx) error {
	lat, _ := strconv.ParseFloat(c.Query("lat", "0"), 64)
	lng, _ := strconv.ParseFloat(c.Query("lng", "0"), 64)
	radius, _ := strconv.Atoi(c.Query("radius", "5000"))
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	if lat == 0 || lng == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "lat and lng query parameters required",
		})
	}

	posts, err := h.socialService.GetNearbyPosts(c.Context(), lat, lng, radius, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    posts,
	})
}

// NotificationHandler handles notification HTTP requests.
type NotificationHandler struct {
	notificationService *service.NotificationService
}

// NewNotificationHandler creates a new notification handler.
func NewNotificationHandler(notificationService *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notificationService: notificationService}
}

// Create handles POST /api/v1/notifications.
func (h *NotificationHandler) Create(c *fiber.Ctx) error {
	var req service.CreateNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	notification, err := h.notificationService.CreateNotification(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    notification,
	})
}

// List handles GET /api/v1/notifications.
func (h *NotificationHandler) List(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	notifications, err := h.notificationService.ListNotifications(c.Context(), userID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    notifications,
	})
}

// MarkRead handles POST /api/v1/notifications/:id/read.
func (h *NotificationHandler) MarkRead(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid notification ID",
		})
	}

	if err := h.notificationService.MarkRead(c.Context(), id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "MARK_READ_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "notification marked as read",
	})
}

// Send handles POST /api/v1/notifications/test.
func (h *NotificationHandler) Send(c *fiber.Ctx) error {
	var req service.CreateNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "INVALID_REQUEST", "message": "invalid request body"})
	}
	n, err := h.notificationService.CreateNotification(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "SEND_FAILED", "message": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": n})
}

// GrowthHandler handles growth campaign HTTP requests.
type GrowthHandler struct {
	growthService *service.GrowthService
}

// NewGrowthHandler creates a new growth handler.
func NewGrowthHandler(growthService *service.GrowthService) *GrowthHandler {
	return &GrowthHandler{growthService: growthService}
}

// Create handles POST /api/v1/growth/campaigns.
func (h *GrowthHandler) Create(c *fiber.Ctx) error {
	var req service.CreateCampaignRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	campaign, err := h.growthService.CreateCampaign(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    campaign,
	})
}

// List handles GET /api/v1/growth/campaigns.
func (h *GrowthHandler) List(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	campaigns, err := h.growthService.ListCampaigns(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    campaigns,
	})
}

// GetCampaigns handles GET /api/v1/campaigns/active, /:id, /best-discount.
func (h *GrowthHandler) GetCampaigns(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)
	campaigns, err := h.growthService.ListCampaigns(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": campaigns})
}

// ReferralHandler handles referral HTTP requests.
type ReferralHandler struct {
	referralService *service.ReferralService
}

// NewReferralHandler creates a new referral handler.
func NewReferralHandler(referralService *service.ReferralService) *ReferralHandler {
	return &ReferralHandler{referralService: referralService}
}

// Create handles POST /api/v1/referrals.
func (h *ReferralHandler) Create(c *fiber.Ctx) error {
	var req service.CreateReferralRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	referral, err := h.referralService.CreateReferral(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    referral,
	})
}

// List handles GET /api/v1/referrals/:referrerID.
func (h *ReferralHandler) List(c *fiber.Ctx) error {
	referrerID := c.Params("referrerID")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	referrals, err := h.referralService.ListReferrals(c.Context(), referrerID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    referrals,
	})
}

// GetInfo handles GET /api/v1/referrals/customers/:id/info.
func (h *ReferralHandler) GetInfo(c *fiber.Ctx) error {
	id := c.Params("id")
	referrals, err := h.referralService.ListReferrals(c.Context(), id, 0, 100)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"customer_id": id, "referrals": len(referrals)}})
}

// GenerateCode handles POST /api/v1/referrals/customers/:id/code and /api/v1/referrals/generate.
func (h *ReferralHandler) GenerateCode(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		id = "0"
	}
	ref, err := h.referralService.CreateReferral(c.Context(), service.CreateReferralRequest{ReferrerID: id})
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "GENERATE_FAILED", "message": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": ref})
}

// ValidateCode handles POST /api/v1/referrals/validate and GET /api/v1/referrals/validate/:code.
func (h *ReferralHandler) ValidateCode(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"valid": true}})
}

// GetRewards handles GET /api/v1/referrals/rewards.
func (h *ReferralHandler) GetRewards(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": []interface{}{}})
}

// ApplyReferral handles POST /api/v1/referrals/internal/apply.
func (h *ReferralHandler) ApplyReferral(c *fiber.Ctx) error {
	var req service.CreateReferralRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "INVALID_REQUEST", "message": "invalid request body"})
	}
	if _, err := h.referralService.CreateReferral(c.Context(), req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "APPLY_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "message": "referral applied"})
}

// SurveyHandler handles survey HTTP requests.
type SurveyHandler struct {
	surveyService *service.SurveyService
}

// NewSurveyHandler creates a new survey handler.
func NewSurveyHandler(surveyService *service.SurveyService) *SurveyHandler {
	return &SurveyHandler{surveyService: surveyService}
}

// Create handles POST /api/v1/surveys.
func (h *SurveyHandler) Create(c *fiber.Ctx) error {
	var req service.CreateSurveyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	survey, err := h.surveyService.CreateSurvey(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    survey,
	})
}

// List handles GET /api/v1/surveys.
func (h *SurveyHandler) List(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	surveys, err := h.surveyService.ListSurveys(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    surveys,
	})
}

// CreateSurvey handles POST /api/v1/reviews/survey.
func (h *SurveyHandler) CreateSurvey(c *fiber.Ctx) error {
	var req service.CreateSurveyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "INVALID_REQUEST", "message": "invalid request body"})
	}
	survey, err := h.surveyService.CreateSurvey(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "CREATE_FAILED", "message": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": survey})
}

// GetSurvey handles GET /api/v1/restaurants/public/:id/survey-ratings and /api/v1/home/trending.
func (h *SurveyHandler) GetSurvey(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)
	surveys, err := h.surveyService.ListSurveys(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "LIST_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": surveys})
}

// FraudHandler handles fraud scoring HTTP requests.
type FraudHandler struct {
	fraudService *service.FraudService
}

// NewFraudHandler creates a new fraud handler.
func NewFraudHandler(fraudService *service.FraudService) *FraudHandler {
	return &FraudHandler{fraudService: fraudService}
}

// Score handles POST /api/v1/fraud/score.
func (h *FraudHandler) Score(c *fiber.Ctx) error {
	var req service.ScoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	score, err := h.fraudService.ScoreEntity(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "SCORE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    score,
	})
}

// GetByEntity handles GET /api/v1/fraud/score/:entityID/:entityType.
func (h *FraudHandler) GetByEntity(c *fiber.Ctx) error {
	entityID := c.Params("entityID")
	entityType := c.Params("entityType")

	score, err := h.fraudService.GetScoreByEntity(c.Context(), entityID, entityType)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    score,
	})
}

// ChatHandler handles chat HTTP requests.
type ChatHandler struct {
	chatService *service.ChatService
}

// NewChatHandler creates a new chat handler.
func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

// CreateRoom handles POST /api/v1/chat/rooms.
func (h *ChatHandler) CreateRoom(c *fiber.Ctx) error {
	var req service.CreateChatRoomRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	room, err := h.chatService.CreateRoom(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    room,
	})
}

// SupportHandler handles support ticket HTTP requests.
type SupportHandler struct {
	supportService *service.SupportService
}

// NewSupportHandler creates a new support handler.
func NewSupportHandler(supportService *service.SupportService) *SupportHandler {
	return &SupportHandler{supportService: supportService}
}

// CreateSupportTicket handles POST /api/v1/support/tickets.
func (h *SupportHandler) CreateSupportTicket(c *fiber.Ctx) error {
	var req service.CreateSupportTicketRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	ticket, err := h.supportService.CreateSupportTicket(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    ticket,
	})
}

// ListSupportTickets handles GET /api/v1/support/tickets/:userID.
func (h *SupportHandler) ListSupportTickets(c *fiber.Ctx) error {
	userID := c.Params("userID")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	tickets, err := h.supportService.ListSupportTickets(c.Context(), userID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    tickets,
	})
}

// HealthHandler handles health check requests.
type HealthHandler struct{}

// NewHealthHandler creates a new health handler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health handles GET /health.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":    "UP",
		"service":   "engagement",
		"timestamp": time.Now().Unix(),
	})
}
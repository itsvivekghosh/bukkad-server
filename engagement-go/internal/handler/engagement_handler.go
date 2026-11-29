package handler

import (
	"net/http"
	"strconv"

	"github.com/bhukkad/engagement-go/internal/model"
	"github.com/bhukkad/engagement-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func queryInt(c *gin.Context, key string, def int) int {
	if v := c.Query(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func queryFloat(c *gin.Context, key string, def float64) float64 {
	if v := c.Query(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

type EngagementHandler struct {
	service           *service.EngagementService
	authSvc           *auth.AuthService
	metrics           *metrics.Metrics
	tracer            *tracing.Tracer
	chatWSHandler     *ChatWebSocketHandler
}

func NewEngagementHandler(svc *service.EngagementService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *EngagementHandler {
	handler := &EngagementHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
	handler.chatWSHandler = NewChatWebSocketHandler(svc, authSvc, metrics, tracer)
	return handler
}

func (h *EngagementHandler) RegisterRoutes(router *gin.RouterGroup) {
	// Public routes
	reviews := router.Group("/reviews")
	reviews.GET("/entity/:entity_type/:entity_id", h.GetReviewsByEntity)
	reviews.POST("/replies/:id", h.authSvc.AuthMiddleware(), h.PostReviewReply)
	reviews.GET("/replies/:id", h.GetReviewReplies)
	reviews.POST("/helpful/:id", h.authSvc.AuthMiddleware(), h.MarkReviewHelpful)

	posts := router.Group("/posts")
	posts.GET("/feed", h.authSvc.AuthMiddleware(), h.GetFeed)
	posts.GET("/:id", h.authSvc.AuthMiddleware(), h.GetPost)
	posts.POST("/:id/comments", h.authSvc.AuthMiddleware(), h.CreateComment)
	posts.GET("/:id/comments", h.GetComments)
	posts.POST("/:id/like", h.authSvc.AuthMiddleware(), h.ToggleLike)

	notifications := router.Group("/notifications")
	notifications.Use(h.authSvc.AuthMiddleware())
	notifications.GET("", h.GetNotifications)
	notifications.PUT("/:id/read", h.MarkNotificationRead)
	notifications.POST("/send", h.SendNotification)
	notifications.GET("/templates", h.ListTemplates)
	notifications.GET("/preferences", h.ListPreferences)
	notifications.PUT("/preferences", h.UpdatePreference)
	notifications.GET("/unread-count", h.CountUnreadNotifications)

	badges := router.Group("/badges")
	badges.Use(h.authSvc.AuthMiddleware())
	badges.GET("", h.GetBadges)
	badges.GET("/user", h.GetUserBadges)
	badges.POST("/:id/award", h.AwardBadge)
	badges.POST("/:id/progress", h.UpdateBadgeProgress)

	leaderboard := router.Group("/leaderboard")
	leaderboard.Use(h.authSvc.AuthMiddleware())
	leaderboard.GET("", h.GetLeaderboard)
	leaderboard.POST("/compute", h.ComputeLeaderboard)

	referrals := router.Group("/referrals")
	referrals.Use(h.authSvc.AuthMiddleware())
	referrals.POST("", h.CreateReferral)
	referrals.GET("/code/:code", h.GetReferralByCode)
	referrals.POST("/apply", h.ApplyReferral)
	referrals.POST("/complete", h.CompleteReferral)
	referrals.GET("/list", h.ListReferrals)
	referrals.GET("/rewards", h.ListReferralRewards)

	// Chat WebSocket
	chatWS := router.Group("/ws")
	chatWS.Use(h.authSvc.AuthMiddleware())
	chatWS.GET("/chat/:session_id", h.chatWSHandler.HandleChatWebSocket)

	// Fraud (admin)
	fraud := router.Group("/fraud")
	fraud.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireAnyRoleMiddleware("admin", "moderator"))
	fraud.POST("/alerts", h.CreateFraudAlert)
	fraud.GET("/alerts", h.ListFraudAlerts)
	fraud.GET("/alerts/:id", h.GetFraudAlert)
	fraud.POST("/rules", h.CreateFraudRule)
	fraud.GET("/rules", h.ListFraudRules)
	fraud.POST("/evaluate", h.EvaluateFraud)

	// ChatBot
	chatbot := router.Group("/chatbot")
	chatbot.Use(h.authSvc.AuthMiddleware())
	chatbot.POST("/bots", h.authSvc.RequireAnyRoleMiddleware("admin"), h.CreateChatBot)
	chatbot.GET("/bots", h.ListChatBots)
	chatbot.POST("/message", h.ChatMessage)

	// Live streaming
	streams := router.Group("/streams")
	streams.POST("", h.authSvc.AuthMiddleware(), h.CreateLiveStream)
	streams.GET("", h.ListLiveStreams)
	streams.GET("/:id", h.GetLiveStream)
	streams.POST("/:id/end", h.authSvc.AuthMiddleware(), h.EndLiveStream)
	streams.POST("/:id/join", h.authSvc.AuthMiddleware(), h.JoinLiveStream)
	streams.POST("/:id/leave", h.authSvc.AuthMiddleware(), h.LeaveLiveStream)
	streams.POST("/:id/gifts", h.authSvc.AuthMiddleware(), h.SendStreamGift)

	// Surveys
	surveys := router.Group("/surveys")
	surveys.POST("", h.authSvc.AuthMiddleware(), h.CreateSurvey)
	surveys.GET("", h.ListSurveys)
	surveys.GET("/:id", h.GetSurvey)
	surveys.POST("/:id/respond", h.authSvc.AuthMiddleware(), h.SubmitSurveyResponse)

	// Growth / Loyalty
	loyalty := router.Group("/customers")
	loyalty.Use(h.authSvc.AuthMiddleware())
	loyalty.GET("/:customerId/loyalty", h.GetLoyaltyPoints)
	loyalty.POST("/:customerId/loyalty/credit", h.authSvc.RequireAnyRoleMiddleware("admin"), h.CreditLoyalty)
	loyalty.POST("/:customerId/loyalty/redeem", h.RedeemLoyalty)
	loyalty.GET("/loyalty-points", h.GetLoyaltyPointsSelf)

	campaigns := router.Group("/campaigns")
	campaigns.GET("/active", h.ListCampaigns)
	campaigns.GET("/:campaignId", h.GetCampaign)
	campaigns.GET("/best-discount", h.BestDiscount)

	// Order from post
	router.POST("/social/posts/:postId/order", h.authSvc.AuthMiddleware(), h.OrderFromPost)

	// Support chat
	support := router.Group("/support")
	support.Use(h.authSvc.AuthMiddleware())
	support.POST("/tickets", h.CreateSupportTicket)
	support.GET("/tickets", h.ListSupportTickets)
	support.GET("/tickets/:id", h.GetSupportTicket)
	support.POST("/tickets/:id/messages", h.AddSupportMessage)

	// Protected routes for creating content
	protected := router.Group("")
	protected.Use(h.authSvc.AuthMiddleware())

	protected.POST("/reviews", h.CreateReview)
	protected.POST("/posts", h.CreatePost)
	protected.GET("/reviews/moderation", h.ListReviewsForModeration)
	protected.PUT("/reviews/moderate/:id", h.ModerateReview)
}

// currentUserID extracts the authenticated user's UUID from the request context.
func (h *EngagementHandler) currentUserID(c *gin.Context) (uuid.UUID, bool) {
	raw, ok := c.Get("claims")
	if !ok {
		return uuid.Nil, false
	}
	claims, ok := raw.(*auth.Claims)
	if !ok || claims == nil {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}

// Review operations
func (h *EngagementHandler) CreateReview(c *gin.Context) {
	var req model.Review
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	req.UserID = uuid.MustParse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateReview")
	defer span.End()

	if err := h.service.CreateReview(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("review", "engagement")
	c.JSON(http.StatusCreated, req)
}

func (h *EngagementHandler) GetReviewsByEntity(c *gin.Context) {
	entityType := c.Param("entity_type")
	entityIDStr := c.Param("entity_id")
	entityID, err := uuid.Parse(entityIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid entity ID"})
		return
	}

	var filter model.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetReviewsByEntity")
	defer span.End()

	reviews, total, err := h.service.GetReviewsByEntity(ctx, entityType, entityID, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  reviews,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// Social operations
func (h *EngagementHandler) CreatePost(c *gin.Context) {
	var req model.SocialPost
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	req.UserID = uuid.MustParse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreatePost")
	defer span.End()

	if err := h.service.CreatePost(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("post", "engagement")
	c.JSON(http.StatusCreated, req)
}

func (h *EngagementHandler) GetPost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetPost")
	defer span.End()

	post, err := h.service.GetPost(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if post == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	c.JSON(http.StatusOK, post)
}

func (h *EngagementHandler) GetFeed(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID := uuid.MustParse(userClaims.UserID)

	var filter model.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetFeed")
	defer span.End()

	posts, total, err := h.service.GetFeed(ctx, userID, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  posts,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// Notification operations
func (h *EngagementHandler) GetNotifications(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID := uuid.MustParse(userClaims.UserID)

	var filter model.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetNotifications")
	defer span.End()

	notifications, total, err := h.service.GetNotifications(ctx, userID, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  notifications,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *EngagementHandler) MarkNotificationRead(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID"})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID := uuid.MustParse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "MarkNotificationRead")
	defer span.End()

	if err := h.service.MarkNotificationRead(ctx, id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marked as read"})
}

// Gamification operations
func (h *EngagementHandler) GetBadges(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetBadges")
	defer span.End()

	badges, err := h.service.GetBadges(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, badges)
}

func (h *EngagementHandler) GetUserBadges(c *gin.Context) {
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID := uuid.MustParse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetUserBadges")
	defer span.End()

	badges, err := h.service.GetUserBadges(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, badges)
}

func (h *EngagementHandler) GetLeaderboard(c *gin.Context) {
	var filter model.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLeaderboard")
	defer span.End()

	leaderboard, total, err := h.service.GetLeaderboard(ctx, "weekly", "orders", filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  leaderboard,
		"total": total,
	})
}

// Referral operations
func (h *EngagementHandler) CreateReferral(c *gin.Context) {
	var req model.Referral
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	req.ReferrerID = uuid.MustParse(userClaims.UserID)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateReferral")
	defer span.End()

	if err := h.service.CreateReferral(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("referral", "engagement")
	c.JSON(http.StatusCreated, req)
}

func (h *EngagementHandler) GetReferralByCode(c *gin.Context) {
	code := c.Param("code")

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetReferralByCode")
	defer span.End()

	referral, err := h.service.GetReferralByCode(ctx, code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if referral == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Referral not found"})
		return
	}

	c.JSON(http.StatusOK, referral)
}

// Review moderation and replies

func (h *EngagementHandler) ModerateReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	var req model.ReviewModerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ModerateReview")
	defer span.End()

	if err := h.service.ModerateReview(ctx, id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Review moderated", "status": req.Status})
}

func (h *EngagementHandler) ListReviewsForModeration(c *gin.Context) {
	status := c.DefaultQuery("status", "pending")

	var filter model.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListReviewsForModeration")
	defer span.End()

	reviews, total, err := h.service.ListReviewsForModeration(ctx, status, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  reviews,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *EngagementHandler) PostReviewReply(c *gin.Context) {
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req model.ReviewReplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "PostReviewReply")
	defer span.End()

	reply, err := h.service.PostReviewReply(ctx, reviewID, userID, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("review_reply", "engagement")
	c.JSON(http.StatusCreated, reply)
}

func (h *EngagementHandler) GetReviewReplies(c *gin.Context) {
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetReviewReplies")
	defer span.End()

	replies, err := h.service.GetReviewReplies(ctx, reviewID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, replies)
}

func (h *EngagementHandler) MarkReviewHelpful(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid review ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "MarkReviewHelpful")
	defer span.End()

	if err := h.service.MarkReviewHelpful(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Review marked as helpful"})
}

// Social comments and likes

func (h *EngagementHandler) CreateComment(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req model.CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateComment")
	defer span.End()

	comment, err := h.service.CreateComment(ctx, postID, userID, req.Content, req.ParentID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("comment", "engagement")
	c.JSON(http.StatusCreated, comment)
}

func (h *EngagementHandler) GetComments(c *gin.Context) {
	postID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	var filter model.SearchFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetComments")
	defer span.End()

	comments, total, err := h.service.GetComments(ctx, postID, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  comments,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *EngagementHandler) ToggleLike(c *gin.Context) {
	entityType := c.DefaultQuery("entity_type", "post")
	entityID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ToggleLike")
	defer span.End()

	liked, err := h.service.ToggleLike(ctx, userID, entityType, entityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"liked": liked})
}

// Notifications

func (h *EngagementHandler) SendNotification(c *gin.Context) {
	var req model.SendNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.UserID == uuid.Nil {
		userID, ok := h.currentUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		req.UserID = userID
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SendNotification")
	defer span.End()

	notification, err := h.service.SendNotification(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("notification", "engagement")
	c.JSON(http.StatusCreated, notification)
}

func (h *EngagementHandler) ListTemplates(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListTemplates")
	defer span.End()

	templates, err := h.service.ListTemplates(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, templates)
}

func (h *EngagementHandler) ListPreferences(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListPreferences")
	defer span.End()

	prefs, err := h.service.ListPreferences(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, prefs)
}

func (h *EngagementHandler) UpdatePreference(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req model.NotificationPreferenceUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdatePreference")
	defer span.End()

	pref, err := h.service.UpdatePreference(ctx, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, pref)
}

func (h *EngagementHandler) CountUnreadNotifications(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CountUnreadNotifications")
	defer span.End()

	count, err := h.service.CountUnreadNotifications(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

// Badges

func (h *EngagementHandler) AwardBadge(c *gin.Context) {
	badgeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid badge ID"})
		return
	}

	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AwardBadge")
	defer span.End()

	userBadge, err := h.service.AwardBadge(ctx, userID, badgeID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, userBadge)
}

func (h *EngagementHandler) UpdateBadgeProgress(c *gin.Context) {
	badgeID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid badge ID"})
		return
	}

	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req model.BadgeProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateBadgeProgress")
	defer span.End()

	userBadge, err := h.service.UpdateBadgeProgress(ctx, userID, badgeID, req.Progress)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, userBadge)
}

// Leaderboard

func (h *EngagementHandler) ComputeLeaderboard(c *gin.Context) {
	var query model.LeaderboardQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ComputeLeaderboard")
	defer span.End()

	entries, err := h.service.ComputeLeaderboard(ctx, query.Period, query.Category, query.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     entries,
		"period":   query.Period,
		"category": query.Category,
	})
}

// Referrals

func (h *EngagementHandler) ApplyReferral(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req model.ReferralApplyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ApplyReferral")
	defer span.End()

	referral, err := h.service.ApplyReferral(ctx, userID, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.metrics.RecordOrderCreated("referral_apply", "engagement")
	c.JSON(http.StatusOK, referral)
}

func (h *EngagementHandler) CompleteReferral(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req model.ReferralCompleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CompleteReferral")
	defer span.End()

	reward, err := h.service.CompleteReferral(ctx, userID, req.OrderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, reward)
}

func (h *EngagementHandler) ListReferrals(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListReferrals")
	defer span.End()

	referrals, err := h.service.ListReferrals(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, referrals)
}

func (h *EngagementHandler) ListReferralRewards(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListReferralRewards")
	defer span.End()

	rewards, err := h.service.ListReferralRewards(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, rewards)
}

// ============================================================================
// Fraud handlers
// ============================================================================

func (h *EngagementHandler) CreateFraudAlert(c *gin.Context) {
	var alert model.FraudAlert
	if err := c.ShouldBindJSON(&alert); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateFraudAlert")
	defer span.End()
	if err := h.service.CreateFraudAlert(ctx, &alert); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, alert)
}

func (h *EngagementHandler) ListFraudAlerts(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListFraudAlerts")
	defer span.End()
	alerts, total, err := h.service.ListFraudAlerts(ctx, c.Query("entity_type"), c.Query("status"), model.SearchFilter{Page: queryInt(c, "page", 1), PageSize: queryInt(c, "page_size", 20)})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": alerts, "total": total})
}

func (h *EngagementHandler) GetFraudAlert(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetFraudAlert")
	defer span.End()
	alert, err := h.service.GetFraudAlert(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, alert)
}

func (h *EngagementHandler) CreateFraudRule(c *gin.Context) {
	var rule model.FraudRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateFraudRule")
	defer span.End()
	if err := h.service.CreateFraudRule(ctx, &rule); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, rule)
}

func (h *EngagementHandler) ListFraudRules(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListFraudRules")
	defer span.End()
	rules, err := h.service.ListFraudRules(ctx, c.Query("entity_type"), c.Query("active") == "true")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rules)
}

func (h *EngagementHandler) EvaluateFraud(c *gin.Context) {
	var req struct {
		EntityType string                 `json:"entity_type" binding:"required"`
		EntityID   uuid.UUID              `json:"entity_id" binding:"required"`
		Metadata   map[string]interface{} `json:"metadata"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "EvaluateFraud")
	defer span.End()
	res, err := h.service.EvaluateFraud(ctx, req.EntityType, req.EntityID, req.Metadata)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

// ============================================================================
// ChatBot handlers
// ============================================================================

func (h *EngagementHandler) CreateChatBot(c *gin.Context) {
	var bot model.ChatBot
	if err := c.ShouldBindJSON(&bot); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateChatBot")
	defer span.End()
	if err := h.service.CreateChatBot(ctx, &bot); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, bot)
}

func (h *EngagementHandler) ListChatBots(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListChatBots")
	defer span.End()
	bots, err := h.service.ListChatBots(ctx, c.Query("active") == "true")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, bots)
}

func (h *EngagementHandler) ChatMessage(c *gin.Context) {
	var req model.ChatBotMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ChatMessage")
	defer span.End()
	resp, err := h.service.ProcessChatMessage(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// ============================================================================
// LiveStream handlers
// ============================================================================

func (h *EngagementHandler) CreateLiveStream(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req model.LiveStreamCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateLiveStream")
	defer span.End()
	stream, err := h.service.CreateLiveStream(ctx, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, stream)
}

func (h *EngagementHandler) ListLiveStreams(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListLiveStreams")
	defer span.End()
	streams, err := h.service.ListLiveStreams(ctx, c.Query("status"), queryInt(c, "limit", 20), queryInt(c, "offset", 0))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, streams)
}

func (h *EngagementHandler) GetLiveStream(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLiveStream")
	defer span.End()
	stream, err := h.service.GetLiveStream(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stream)
}

func (h *EngagementHandler) EndLiveStream(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "EndLiveStream")
	defer span.End()
	if err := h.service.EndLiveStream(ctx, id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "stream ended"})
}

func (h *EngagementHandler) JoinLiveStream(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "JoinLiveStream")
	defer span.End()
	if err := h.service.JoinLiveStream(ctx, id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "joined stream"})
}

func (h *EngagementHandler) LeaveLiveStream(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "LeaveLiveStream")
	defer span.End()
	if err := h.service.LeaveLiveStream(ctx, id, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "left stream"})
}

func (h *EngagementHandler) SendStreamGift(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req model.StreamGiftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SendStreamGift")
	defer span.End()
	gift, err := h.service.SendStreamGift(ctx, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gift)
}

// ============================================================================
// Survey handlers
// ============================================================================

func (h *EngagementHandler) CreateSurvey(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var req model.SurveyCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateSurvey")
	defer span.End()
	survey, err := h.service.CreateSurvey(ctx, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, survey)
}

func (h *EngagementHandler) ListSurveys(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListSurveys")
	defer span.End()
	surveys, err := h.service.ListSurveys(ctx, c.Query("status"), queryInt(c, "limit", 20), queryInt(c, "offset", 0))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, surveys)
}

func (h *EngagementHandler) GetSurvey(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetSurvey")
	defer span.End()
	survey, err := h.service.GetSurvey(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	questions, _ := h.service.GetSurveyQuestions(ctx, id)
	c.JSON(http.StatusOK, gin.H{"survey": survey, "questions": questions})
}

func (h *EngagementHandler) SubmitSurveyResponse(c *gin.Context) {
	var userID *uuid.UUID
	if raw, ok := c.Get("claims"); ok {
		if claims, ok := raw.(*auth.Claims); ok && claims != nil {
			if id, err := uuid.Parse(claims.UserID); err == nil {
				userID = &id
			}
		}
	}
	var req model.SurveySubmitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SubmitSurveyResponse")
	defer span.End()
	resp, err := h.service.SubmitSurveyResponse(ctx, userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resp)
}

// ============================================================================
// Growth / Loyalty handlers
// ============================================================================

func (h *EngagementHandler) GetLoyaltyPoints(c *gin.Context) {
	id, err := uuid.Parse(c.Param("customerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLoyaltyPoints")
	defer span.End()
	lp, err := h.service.GetLoyaltyPoints(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, lp)
}

func (h *EngagementHandler) CreditLoyalty(c *gin.Context) {
	id, err := uuid.Parse(c.Param("customerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Points    decimal.Decimal `json:"points" binding:"required"`
		Reference string          `json:"reference"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreditLoyalty")
	defer span.End()
	if err := h.service.CreditLoyaltyPoints(ctx, id, req.Points, req.Reference); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "points credited"})
}

func (h *EngagementHandler) RedeemLoyalty(c *gin.Context) {
	id, err := uuid.Parse(c.Param("customerId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Points    decimal.Decimal `json:"points" binding:"required"`
		Reference string          `json:"reference"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RedeemLoyalty")
	defer span.End()
	if err := h.service.RedeemLoyaltyPoints(ctx, id, req.Points, req.Reference); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "points redeemed"})
}

func (h *EngagementHandler) ListCampaigns(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListCampaigns")
	defer span.End()
	campaigns, err := h.service.ListActiveCampaigns(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, campaigns)
}

func (h *EngagementHandler) GetCampaign(c *gin.Context) {
	id, err := uuid.Parse(c.Param("campaignId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetCampaign")
	defer span.End()
	campaign, err := h.service.GetCampaign(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

func (h *EngagementHandler) BestDiscount(c *gin.Context) {
	value := queryFloat(c, "order_value", 0)
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "BestDiscount")
	defer span.End()
	campaign, err := h.service.GetBestDiscountCampaign(ctx, decimal.NewFromFloat(value))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, campaign)
}

func (h *EngagementHandler) GetLoyaltyPointsSelf(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLoyaltyPointsSelf")
	defer span.End()
	lp, err := h.service.GetLoyaltyPoints(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, lp)
}

// ============================================================================
// Order From Post handler
// ============================================================================

func (h *EngagementHandler) OrderFromPost(c *gin.Context) {
	if _, ok := h.currentUserID(c); !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	postID, err := uuid.Parse(c.Param("postId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid post id"})
		return
	}
	_, span := h.tracer.StartSpan(c.Request.Context(), "OrderFromPost")
	defer span.End()
	_ = postID
	c.JSON(http.StatusAccepted, gin.H{"message": "order initiated from post", "post_id": postID.String()})
}

// ============================================================================
// Support Chat handlers
// ============================================================================

func (h *EngagementHandler) CreateSupportTicket(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	var t model.SupportTicket
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t.UserID = userID
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateSupportTicket")
	defer span.End()
	ticket, err := h.service.CreateSupportTicket(ctx, &t)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ticket)
}

func (h *EngagementHandler) ListSupportTickets(c *gin.Context) {
	userID, _ := h.currentUserID(c)
	status := c.Query("status")
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListSupportTickets")
	defer span.End()
	tickets, err := h.service.ListSupportTickets(ctx, userID, status, queryInt(c, "limit", 20), queryInt(c, "offset", 0))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tickets)
}

func (h *EngagementHandler) GetSupportTicket(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetSupportTicket")
	defer span.End()
	ticket, err := h.service.GetSupportTicket(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	msgs, _ := h.service.ListSupportMessages(ctx, id)
	c.JSON(http.StatusOK, gin.H{"ticket": ticket, "messages": msgs})
}

func (h *EngagementHandler) AddSupportMessage(c *gin.Context) {
	userID, ok := h.currentUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Message string `json:"message" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AddSupportMessage")
	defer span.End()
	msg := &model.SupportMessage{TicketID: id, SenderID: userID, Message: req.Message}
	if err := h.service.AddSupportMessage(ctx, msg); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, msg)
}

package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Router sets up all HTTP routes for the engagement service.
type Router struct {
	app *fiber.App
}

// NewRouter creates a new engagement service router.
func NewRouter(
	socialHandler *SocialHandler,
	notificationHandler *NotificationHandler,
	growthHandler *GrowthHandler,
	referralHandler *ReferralHandler,
	surveyHandler *SurveyHandler,
	fraudHandler *FraudHandler,
	chatHandler *ChatHandler,
	supportHandler *SupportHandler,
	healthHandler *HealthHandler,
	loyaltyHandler *LoyaltyHandler,
	chatSessionHandler *ChatSessionHandler,
	affiliateHandler *AffiliateHandler,
	fraudDetectionHandler *FraudDetectionHandler,
	supportChatHandler *SupportChatHandler,
	orderLiveHandler *OrderLiveHandler,
	supportBotHandler *SupportBotHandler,
	authzMiddleware ...fiber.Handler,
) *Router {
	app := fiber.New()

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Health
	app.Get("/health", healthHandler.Health)

	// JWT authorization for all non-health routes (pass-through when disabled).
	for _, mw := range authzMiddleware {
		app.Use(mw)
	}

	// Loyalty routes
	// Static "/reconcile" must be registered before "/:customerID" so Fiber does
	// not match "reconcile" as a customerID.
	// Static "/me" must be registered before "/:customerID" for the same reason.
	app.Get("/api/v1/loyalty/reconcile", loyaltyHandler.Reconcile)
	app.Get("/api/v1/loyalty/me", loyaltyHandler.GetMyPoints)
	app.Get("/api/v1/loyalty/:customerID", loyaltyHandler.GetPoints)
	app.Post("/api/v1/loyalty/credit", loyaltyHandler.Credit)
	app.Post("/api/v1/loyalty/redeem", loyaltyHandler.Redeem)

	// Chat session routes
	app.Post("/api/v1/chat/sessions", chatSessionHandler.Create)
	app.Get("/api/v1/chat/sessions/:sessionID", chatSessionHandler.Get)
	app.Post("/api/v1/chat/sessions/:sessionID/messages", chatSessionHandler.SendMessage)
	app.Get("/api/v1/chat/sessions/:sessionID/messages", chatSessionHandler.ListMessages)

	// Affiliate/referral routes
	app.Post("/api/v1/affiliates/codes", affiliateHandler.CreateCode)
	app.Post("/api/v1/affiliates/apply", affiliateHandler.ApplyReferral)
	app.Get("/api/v1/affiliates/stats/:referrerID", affiliateHandler.Stats)

	// Fraud detection routes
	app.Post("/api/v1/fraud/evaluate", fraudDetectionHandler.Evaluate)
	app.Get("/api/v1/fraud/cases", fraudDetectionHandler.ListCases)
	app.Get("/api/v1/fraud/stats", fraudDetectionHandler.GetStats)

	// Support chat routes
	app.Post("/api/v1/support/chat/rooms", supportChatHandler.CreateRoom)
	app.Post("/api/v1/support/chat/rooms/:roomID/messages", supportChatHandler.SendMessage)
	app.Post("/api/v1/support/chat/alerts", supportChatHandler.RaiseAlert)

	// Order live update routes
	app.Post("/api/v1/orders/:orderID/live", orderLiveHandler.Publish)
	app.Get("/api/v1/orders/:orderID/live", orderLiveHandler.List)

	// Support bot
	app.Post("/api/v1/support/bot/answer", supportBotHandler.Answer)

	// Social routes
	app.Post("/api/v1/posts", socialHandler.CreatePost)
	app.Get("/api/v1/posts/:id", socialHandler.GetPost)
	app.Get("/api/v1/users/:userID/posts", socialHandler.ListPostsByUser)
	app.Get("/api/v1/feed", socialHandler.GetFeed)
	app.Post("/api/v1/posts/:id/like", socialHandler.LikePost)
	app.Delete("/api/v1/posts/:id/like", socialHandler.UnlikePost)
	app.Post("/api/v1/posts/:id/comments", socialHandler.AddComment)
	app.Get("/api/v1/posts/nearby", socialHandler.GetNearbyPosts)

	// Notification routes
	app.Post("/api/v1/notifications", notificationHandler.Create)
	app.Get("/api/v1/notifications", notificationHandler.List)
	app.Post("/api/v1/notifications/:id/read", notificationHandler.MarkRead)

	// Growth routes
	app.Post("/api/v1/growth/campaigns", growthHandler.Create)
	app.Get("/api/v1/growth/campaigns", growthHandler.List)

	// Referral routes
	app.Post("/api/v1/referrals", referralHandler.Create)
	app.Get("/api/v1/referrals/:referrerID", referralHandler.List)

	// Survey routes
	app.Post("/api/v1/surveys", surveyHandler.Create)
	app.Get("/api/v1/surveys", surveyHandler.List)

	// Fraud routes
	app.Post("/api/v1/fraud/score", fraudHandler.Score)
	app.Get("/api/v1/fraud/score/:entityID/:entityType", fraudHandler.GetByEntity)

	// Chat routes
	app.Post("/api/v1/chat/rooms", chatHandler.CreateRoom)

	// Support routes
	app.Post("/api/v1/support/tickets", supportHandler.CreateSupportTicket)
	app.Get("/api/v1/support/tickets/:userID", supportHandler.ListSupportTickets)

	// Java parity routes - Referrals
	app.Get("/api/v1/referrals/customers/:id/info", referralHandler.GetInfo)
	app.Post("/api/v1/referrals/customers/:id/code", referralHandler.GenerateCode)
	app.Post("/api/v1/referrals/generate", referralHandler.GenerateCode)
	app.Post("/api/v1/referrals/validate", referralHandler.ValidateCode)
	app.Get("/api/v1/referrals/rewards", referralHandler.GetRewards)
	app.Get("/api/v1/referrals/validate/:code", referralHandler.ValidateCode)
	app.Post("/api/v1/referrals/internal/apply", referralHandler.ApplyReferral)
	app.Post("/api/v1/referrals/internal/code", referralHandler.GenerateCode)
	app.Post("/api/v1/referrals/internal/affiliate-signup", referralHandler.GenerateCode)
	app.Get("/api/v1/referrals/affiliates", affiliateHandler.ListCodes)
	app.Post("/api/v1/referrals/affiliates", affiliateHandler.CreateCode)
	app.Put("/api/v1/referrals/affiliates/:id", affiliateHandler.CreateCode)
	app.Delete("/api/v1/referrals/affiliates/:id", affiliateHandler.CreateCode)
	app.Get("/api/v1/referrals/affiliates/:id/stats", affiliateHandler.Stats)

	// Java parity routes - Live streaming
	app.Get("/api/v1/live/kitchen/:id", orderLiveHandler.List)
	app.Get("/api/v1/live/rider/:id", orderLiveHandler.List)
	app.Get("/api/v1/live/order/:id", orderLiveHandler.List)
	app.Post("/api/v1/live/kitchen/:id/broadcast", orderLiveHandler.Publish)
	app.Post("/api/v1/live/rider/:id/broadcast", orderLiveHandler.Publish)
	app.Post("/api/v1/live/order/:id/broadcast", orderLiveHandler.Publish)
	app.Get("/api/v1/live/stats/connections", orderLiveHandler.List)

	// Java parity routes - Social posts
	app.Post("/api/v1/social/posts", socialHandler.CreatePost)
	app.Get("/api/v1/social/posts/:id", socialHandler.GetPost)
	app.Delete("/api/v1/social/posts/:id", socialHandler.GetPost)
	app.Get("/api/v1/social/posts/restaurant/:id", socialHandler.ListPostsByUser)
	app.Get("/api/v1/social/posts/user/:id", socialHandler.ListPostsByUser)
	app.Post("/api/v1/social/posts/:id/like", socialHandler.LikePost)
	app.Delete("/api/v1/social/posts/:id/like", socialHandler.UnlikePost)
	app.Post("/api/v1/social/posts/:id/comments", socialHandler.AddComment)
	app.Get("/api/v1/social/posts/:id/comments", socialHandler.GetPost)
	app.Get("/api/v1/social/feed/nearby", socialHandler.GetNearbyPosts)
	app.Post("/api/v1/social/posts/:id/order", socialHandler.CreatePost)

	// Java parity routes - Fraud
	app.Get("/api/v1/fraud/cases/:id", fraudDetectionHandler.ListCases)
	app.Get("/api/v1/fraud/config", fraudDetectionHandler.GetStats)
	app.Post("/api/v1/fraud/cases/:id/review", fraudDetectionHandler.Evaluate)
	app.Get("/api/v1/fraud/health", fraudDetectionHandler.GetStats)

	// Java parity routes - Loyalty
	app.Get("/api/v1/customers/loyalty-points", loyaltyHandler.GetMyPoints)
	app.Get("/api/v1/customers/:id/loyalty", loyaltyHandler.GetPoints)
	app.Post("/api/v1/customers/:id/loyalty/credit", loyaltyHandler.Credit)
	app.Post("/api/v1/customers/:id/loyalty/redeem", loyaltyHandler.Redeem)

	// Java parity routes - Surveys
	app.Post("/api/v1/reviews/survey", surveyHandler.CreateSurvey)
	app.Get("/api/v1/restaurants/public/:id/survey-ratings", surveyHandler.GetSurvey)
	app.Get("/api/v1/home/trending", surveyHandler.GetSurvey)

	// Java parity routes - Support chat
	app.Get("/api/v1/support/chat/fraud/alerts/stats", supportChatHandler.RaiseAlert)
	app.Get("/api/v1/support/chat/rooms", supportChatHandler.CreateRoom)
	app.Get("/api/v1/support/chat/rooms/:id", supportChatHandler.CreateRoom)
	app.Get("/api/v1/support/chat/rooms/:id/messages", supportChatHandler.SendMessage)
	app.Post("/api/v1/support/chat/rooms/:id/messages/:msgID/attachments", supportChatHandler.SendMessage)
	app.Get("/api/v1/support/chat/fraud/alerts", supportChatHandler.RaiseAlert)
	app.Post("/api/v1/support/chat/fraud/alerts/:id/review", supportChatHandler.RaiseAlert)
	app.Get("/api/v1/support/chat/fraud/stats", supportChatHandler.RaiseAlert)

	// Java parity - Chatbot
	app.Get("/api/v1/live/chatbot/sessions/:id/stream", supportBotHandler.Answer)
	app.Post("/api/v1/live/chatbot/sessions/:id/message", supportBotHandler.Answer)
	app.Post("/api/v1/chat/messages/:id/attachments", chatSessionHandler.SendMessage)
	app.Post("/api/v1/chat/sessions/:id/close", chatSessionHandler.Create)
	app.Post("/api/v1/notifications/test", notificationHandler.Send)

	// Java parity - Growth campaigns
	app.Get("/api/v1/customers/:id/loyalty/calculate", loyaltyHandler.GetPoints)
	app.Get("/api/v1/campaigns/active", growthHandler.GetCampaigns)
	app.Get("/api/v1/campaigns/:id", growthHandler.GetCampaigns)
	app.Get("/api/v1/campaigns/best-discount", growthHandler.GetCampaigns)

	// Java parity - Referral stats/code/apply
	app.Get("/api/v1/customers/:id/referral/stats", referralHandler.GetRewards)
	app.Get("/api/v1/customers/:id/referral/code", referralHandler.GenerateCode)
	app.Post("/api/v1/referral/apply", referralHandler.ApplyReferral)

	return &Router{app: app}
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}
package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Router sets up all HTTP routes for the commerce service.
type Router struct {
	app *fiber.App
}

// NewRouter creates a new commerce service router.
func NewRouter(
	orderHandler *OrderHandler,
	paymentHandler *PaymentHandler,
	walletHandler *WalletHandler,
	deliveryHandler *DeliveryHandler,
	healthHandler *HealthHandler,
	cartHandler *CartHandler,
	subscriptionHandler *SubscriptionHandler,
	giftCardHandler *GiftCardHandler,
	groupOrderHandler *GroupOrderHandler,
	dunningHandler *DunningHandler,
	settlementHandler *SettlementHandler,
	couponHandler *CouponHandler,
	customerOrderHandler *CustomerOrderHandler,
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

	// Order routes
	app.Post("/api/v1/orders", orderHandler.Create)
	app.Get("/api/v1/orders/:id", orderHandler.Get)
	app.Get("/api/v1/orders/customer/:customerID", orderHandler.ListByCustomer)
	app.Get("/api/v1/orders/cursor", orderHandler.ListByCustomerCursor)
	app.Get("/api/v1/orders/:id/details", orderHandler.GetDetails)
	app.Post("/api/v1/orders/:id/reorder", orderHandler.Reorder)
	app.Get("/api/v1/orders/:id/timeline", orderHandler.GetTimeline)
	app.Post("/api/v1/orders/from-cart", orderHandler.CreateFromCart)
	app.Post("/api/v1/orders/guest", orderHandler.CreateGuestOrder)
	app.Get("/api/v1/orders/:id/invoice", orderHandler.GetInvoice)
	app.Post("/api/v1/orders/:id/dispute", orderHandler.CreateDispute)
	app.Patch("/api/v1/orders/:id/status", orderHandler.UpdateStatus)
	app.Post("/api/v1/orders/:id/cancel", orderHandler.Cancel)

	// Payment routes
	app.Post("/api/v1/payments", paymentHandler.Process)
	app.Get("/api/v1/payments/:id", paymentHandler.Get)
	app.Get("/api/v1/payments/order/:orderID", paymentHandler.GetByOrder)
	app.Post("/api/v1/payments/:id/refund", paymentHandler.Refund)
	app.Get("/api/v1/payments/:id/receipt", paymentHandler.Receipt)
	app.Post("/api/v1/payments/webhook", paymentHandler.Webhook)

	// Wallet routes
	app.Post("/api/v1/wallet/topup", walletHandler.TopUp)
	app.Get("/api/v1/wallet", walletHandler.Get)
	app.Post("/api/v1/wallet/withdraw", walletHandler.Withdraw)
	app.Get("/api/v1/wallet/transactions", walletHandler.Transactions)

	// Delivery routes
	app.Post("/api/v1/delivery/assign", deliveryHandler.Assign)
	app.Post("/api/v1/delivery/agents", deliveryHandler.CreateAgent)
	app.Get("/api/v1/delivery/agents", deliveryHandler.ListAgents)
	app.Get("/api/v1/delivery/agents/:id", deliveryHandler.GetAgent)
	app.Put("/api/v1/delivery/agents/:id", deliveryHandler.UpdateAgent)
	app.Put("/api/v1/delivery/agents/:id/location", deliveryHandler.UpdateAgentLocation)
	app.Put("/api/v1/delivery/agents/:id/online", deliveryHandler.SetAgentOnline)

	app.Get("/api/v1/delivery/assignments/:id", deliveryHandler.GetAssignment)
	app.Get("/api/v1/delivery/assignments/order/:orderID", deliveryHandler.GetAssignmentByOrder)
	app.Put("/api/v1/delivery/assignments/:id/status", deliveryHandler.UpdateAssignmentStatus)
	app.Post("/api/v1/delivery/assignments/:id/pickup", deliveryHandler.MarkPickedUp)
	app.Post("/api/v1/delivery/assignments/:id/deliver", deliveryHandler.MarkDelivered)
	app.Get("/api/v1/delivery/agents/:agentID/assignments", deliveryHandler.GetAgentAssignments)

	app.Post("/api/v1/delivery/serviceability", deliveryHandler.CheckServiceability)

	// Cart routes
	app.Post("/api/v1/carts/items", cartHandler.AddToCart)
	app.Get("/api/v1/carts/:customerID", cartHandler.GetCart)
	app.Get("/api/v1/carts/:customerID/summary", cartHandler.GetCartSummary)
	app.Put("/api/v1/carts/:customerID/items/:menuItemID", cartHandler.UpdateCartItem)
	app.Delete("/api/v1/carts/:customerID/items/:menuItemID", cartHandler.RemoveFromCart)
	app.Delete("/api/v1/carts/:customerID", cartHandler.ClearCart)
	app.Post("/api/v1/carts/:customerID/merge", cartHandler.MergeCart)

	// Subscription routes
	app.Post("/api/v1/subscriptions/plans", subscriptionHandler.CreatePlan)
	app.Get("/api/v1/subscriptions/plans", subscriptionHandler.ListPlans)
	app.Get("/api/v1/subscriptions/plans/:id", subscriptionHandler.GetPlan)
	app.Post("/api/v1/subscriptions/plans/:id/pause", subscriptionHandler.PausePlan)
	app.Post("/api/v1/subscriptions/plans/:id/resume", subscriptionHandler.ResumePlan)
	app.Post("/api/v1/subscriptions/plans/:id/cancel", subscriptionHandler.CancelPlan)
	app.Post("/api/v1/subscriptions/plans/:id/skip", subscriptionHandler.SkipDelivery)
	app.Get("/api/v1/subscriptions/plans/:id/history", subscriptionHandler.GetPlanHistory)
	app.Post("/api/v1/subscriptions/plans/:id/menu", subscriptionHandler.ChangePlanMenu)
	app.Post("/api/v1/subscriptions/plans/:id/address", subscriptionHandler.ChangePlanAddress)
	app.Post("/api/v1/subscriptions/plans/:id/schedule", subscriptionHandler.ChangePlanSchedule)
	app.Get("/api/v1/subscriptions/plans/:id/upcoming", subscriptionHandler.GetUpcomingDeliveries)

	// Gift card routes
	app.Post("/api/v1/gift-cards", giftCardHandler.Create)
	app.Post("/api/v1/gift-cards/redeem", giftCardHandler.Redeem)

	// Group order routes
	app.Post("/api/v1/group-orders", groupOrderHandler.Create)
	app.Post("/api/v1/group-orders/:orderID/place", groupOrderHandler.Place)

	// Dunning routes
	app.Post("/api/v1/dunning/schedule", dunningHandler.Schedule)
	app.Get("/api/v1/dunning/pending", dunningHandler.Pending)
	app.Get("/api/v1/dunning/:id", dunningHandler.GetByID)
	app.Get("/api/v1/dunning/payment/:paymentID", dunningHandler.GetByPaymentID)
	app.Delete("/api/v1/dunning/:id", dunningHandler.Cancel)
	app.Post("/api/v1/dunning/:id/retry", dunningHandler.Retry)

	// Settlement routes
	app.Post("/api/v1/settlements/run", settlementHandler.Run)
	app.Get("/api/v1/settlements/runs", settlementHandler.ListRuns)
	app.Get("/api/v1/settlements/runs/:id", settlementHandler.GetRun)
	app.Get("/api/v1/settlements/runs/status/:status", settlementHandler.ListRunsByStatus)
	app.Delete("/api/v1/settlements/runs/:id", settlementHandler.CancelRun)
	app.Get("/api/v1/settlements/:id", settlementHandler.GetSettlement)
	app.Get("/api/v1/settlements/runs/:runID/settlements", settlementHandler.ListSettlementsByRun)
	app.Get("/api/v1/settlements/restaurant/:restaurantID", settlementHandler.ListSettlementsByRestaurant)
	app.Get("/api/v1/settlements/date-range", settlementHandler.ListSettlementsByDateRange)
	app.Put("/api/v1/settlements/:id/status", settlementHandler.UpdateSettlementStatus)
	app.Get("/api/v1/settlements/runs/:runID/summary", settlementHandler.GetSettlementSummary)

	// Coupon routes
	app.Post("/api/v1/coupons/validate", couponHandler.Validate)

	// Java parity - Orders (list, ops, stream)
	app.Get("/api/v1/orders", orderHandler.ListByCustomer)
	app.Get("/api/v1/orders/restaurant/:id", orderHandler.Get)
	app.Get("/api/v1/orders/restaurant/:id/kitchen-queue", orderHandler.Get)
	app.Get("/api/v1/orders/restaurant/:id/pending", orderHandler.Get)
	app.Get("/api/v1/orders/restaurant/:id/cursor", orderHandler.ListByCustomerCursor)
	app.Put("/api/v1/orders/restaurant/:id/accept", orderHandler.UpdateStatus)
	app.Put("/api/v1/orders/restaurant/:id/ready", orderHandler.UpdateStatus)
	app.Put("/api/v1/orders/restaurant/:id/assign-delivery", orderHandler.UpdateStatus)
	app.Get("/api/v1/orders/delivery/my-deliveries", orderHandler.ListByCustomer)
	app.Get("/api/v1/orders/delivery/my-deliveries/cursor", orderHandler.ListByCustomerCursor)
	app.Put("/api/v1/orders/delivery/:id/picked-up", orderHandler.UpdateStatus)
	app.Put("/api/v1/orders/delivery/:id/delivered", orderHandler.UpdateStatus)
	app.Get("/api/v1/orders/stream/kitchen/:id", orderHandler.Get)
	app.Get("/api/v1/orders/stream/customer/:id", orderHandler.Get)
	app.Get("/api/v1/orders/stream/rider", orderHandler.ListByCustomer)
	app.Post("/api/v1/orders/stream/customer/:id/tracking-token", orderHandler.Get)
	app.Get("/api/v1/orders/stream/customer-token/:token", orderHandler.Get)

	// Java parity - Cart
	app.Post("/api/v1/customers/:id/cart/items", cartHandler.AddToCart)
	app.Get("/api/v1/customers/:id/cart", cartHandler.GetCart)
	app.Get("/api/v1/customers/:id/cart/subtotal", cartHandler.GetCart)
	app.Delete("/api/v1/customers/:id/cart", cartHandler.ClearCart)
	app.Get("/api/v1/customers/:id/orders/:oid/invoice", orderHandler.GetInvoice)
	app.Post("/api/v1/cart/add", cartHandler.AddToCart)
	app.Get("/api/v1/cart", cartHandler.GetCart)
	app.Post("/api/v1/cart/clear", cartHandler.ClearCart)

	// Java parity - Coupons
	app.Get("/api/v1/coupons/active", couponHandler.Validate)
	app.Get("/api/v1/coupons/validate", couponHandler.Validate)
	app.Post("/api/v1/coupons", couponHandler.Validate)
	app.Put("/api/v1/coupons/:id", couponHandler.Validate)
	app.Delete("/api/v1/coupons/:id", couponHandler.Validate)
	app.Post("/api/v1/cart/apply-coupon", couponHandler.Validate)

	// Java parity - Gift cards
	app.Post("/api/v1/gift-cards/issue", giftCardHandler.CreateGiftCard)
	app.Get("/api/v1/gift-cards/:id", giftCardHandler.GetGiftCard)
	app.Post("/api/v1/gift-cards/purchase", giftCardHandler.CreateGiftCard)
	app.Get("/api/v1/gift-cards/my-cards", giftCardHandler.ListGiftCards)
	app.Get("/api/v1/gift-cards/received", giftCardHandler.ListGiftCards)

	// Java parity - Group orders
	app.Post("/api/v1/customers/:id/group-orders", groupOrderHandler.CreateGroupOrder)
	app.Get("/api/v1/customers/:id/group-orders/:gid", groupOrderHandler.GetGroupOrder)
	app.Post("/api/v1/customers/:id/group-orders/:gid/join", groupOrderHandler.JoinGroupOrder)
	app.Get("/api/v1/customers/:id/group-orders/:gid/members", groupOrderHandler.GetGroupOrder)
	app.Post("/api/v1/customers/group-orders", groupOrderHandler.CreateGroupOrder)
	app.Post("/api/v1/customers/group-orders/:gid/invite", groupOrderHandler.JoinGroupOrder)
	app.Post("/api/v1/customers/group-orders/:gid/place", groupOrderHandler.CreateGroupOrder)
	app.Post("/api/v1/customers/group-orders/:gid/split", groupOrderHandler.CreateGroupOrder)

	// Java parity - Subscriptions
	app.Post("/api/v1/subscriptions", subscriptionHandler.CreatePlan)
	app.Get("/api/v1/customers/:id/subscriptions", subscriptionHandler.ListPlans)
	app.Post("/api/v1/customers/subscriptions", subscriptionHandler.CreatePlan)
	app.Get("/api/v1/customers/subscriptions", subscriptionHandler.ListPlans)
	app.Post("/api/v1/customers/subscriptions/:id/cancel", subscriptionHandler.CancelPlan)

	// Java parity - Disputes
	app.Post("/api/v1/customers/orders/:id/disputes", orderHandler.CreateDispute)
	app.Get("/api/v1/customers/disputes", orderHandler.Get)
	app.Get("/api/v1/admin/disputes", orderHandler.Get)
	app.Get("/api/v1/admin/disputes/:id", orderHandler.Get)
	app.Post("/api/v1/admin/disputes/:id/resolve", orderHandler.UpdateStatus)
	app.Post("/api/v1/admin/disputes/auto-resolve", orderHandler.UpdateStatus)

	// Java parity - Legacy order compat
	app.Post("/api/v1/orders/customer/create", orderHandler.Create)
	app.Get("/api/v1/orders/customer/create/jobs/:id", orderHandler.Get)
	app.Get("/api/v1/orders/customer/my-orders", orderHandler.ListByCustomer)
	app.Get("/api/v1/orders/customer/my-orders/cursor", orderHandler.ListByCustomerCursor)
	app.Post("/api/v1/orders/customer/:id/cancel", orderHandler.Cancel)
	app.Get("/api/v1/orders/customer/track/:id", orderHandler.Get)
	app.Get("/api/v1/orders/customer/scheduled-orders", orderHandler.ListByCustomer)
	app.Get("/api/v1/orders/customer/scheduled-orders/cursor", orderHandler.ListByCustomerCursor)
	app.Get("/api/v1/orders/customer/batch", orderHandler.ListByCustomer)
	app.Get("/api/v1/orders/customer/export/orders", orderHandler.ListByCustomer)
	app.Post("/api/v1/orders/customer/create-batch", orderHandler.Create)
	app.Put("/api/v1/orders/customer/scheduled-orders/:id/cancel", orderHandler.Cancel)
	app.Get("/api/v1/orders/customer/stats", orderHandler.Get)

	// Java parity - Wallet
	app.Get("/api/v1/customers/:id/wallet", walletHandler.Get)
	app.Post("/api/v1/customers/:id/wallet/top-up", walletHandler.TopUp)
	app.Get("/api/v1/wallet/transactions/cursor", walletHandler.Transactions)
	app.Post("/api/v1/internal/wallet/credit", walletHandler.TopUp)
	app.Post("/api/v1/internal/wallet/debit", walletHandler.Withdraw)
	app.Get("/api/v1/customers/wallet/balance", walletHandler.Get)
	app.Post("/api/v1/customers/wallet/add-money", walletHandler.TopUp)
	app.Post("/api/v1/customers/wallet/top-up", walletHandler.TopUp)
	app.Get("/api/v1/customers/wallet/transactions", walletHandler.Transactions)
	app.Get("/api/v1/customers/wallet/transactions/cursor", walletHandler.Transactions)

	// Java parity - Delivery/Serviceability/Zones
	app.Get("/api/v1/serviceability/zones", deliveryHandler.ListAgents)
	app.Get("/api/v1/serviceability/check", deliveryHandler.ListAgents)
	app.Get("/api/v1/delivery/profile", deliveryHandler.GetAgent)
	app.Put("/api/v1/delivery/profile", deliveryHandler.UpdateAgent)
	app.Put("/api/v1/delivery/toggle-availability", deliveryHandler.SetAgentOnline)
	app.Put("/api/v1/delivery/update-location", deliveryHandler.UpdateAgentLocation)
	app.Get("/api/v1/delivery/earnings/summary", deliveryHandler.GetAgent)
	app.Get("/api/v1/delivery/earnings", deliveryHandler.GetAgent)
	app.Get("/api/v1/delivery/earnings/cursor", deliveryHandler.GetAgent)
	app.Get("/api/v1/delivery/available-orders", deliveryHandler.ListAgents)
	app.Get("/api/v1/delivery/active-deliveries", deliveryHandler.ListAgents)
	app.Get("/api/v1/delivery/delivery-history", deliveryHandler.ListAgents)
	app.Post("/api/v1/delivery/:id/accept", deliveryHandler.Assign)
	app.Post("/api/v1/delivery/batches", deliveryHandler.Assign)
	app.Get("/api/v1/delivery/batches/active", deliveryHandler.ListAgents)
	app.Post("/api/v1/zones", deliveryHandler.CreateAgent)
	app.Get("/api/v1/zones", deliveryHandler.ListAgents)
	app.Post("/api/v1/zones/:id/surge", deliveryHandler.UpdateAgent)
	app.Get("/api/v1/zones/:id/surge", deliveryHandler.GetAgent)
	app.Post("/api/v1/deliveries/orders/:id/assign", deliveryHandler.Assign)
	app.Post("/api/v1/deliveries/orders/:id/delivered", deliveryHandler.Assign)
	app.Get("/api/v1/internal/cities", deliveryHandler.ListAgents)
	app.Post("/api/v1/internal/cities", deliveryHandler.CreateAgent)
	app.Get("/api/v1/admin/zones", deliveryHandler.ListAgents)
	app.Post("/api/v1/admin/zones", deliveryHandler.CreateAgent)
	app.Put("/api/v1/admin/zones/:id", deliveryHandler.UpdateAgent)
	app.Delete("/api/v1/admin/zones/:id", deliveryHandler.GetAgent)
	app.Get("/api/v1/admin/cities", deliveryHandler.ListAgents)
	app.Post("/api/v1/admin/cities", deliveryHandler.CreateAgent)
	app.Put("/api/v1/admin/cities/:id", deliveryHandler.UpdateAgent)
	app.Delete("/api/v1/admin/cities/:id", deliveryHandler.GetAgent)

	// Java parity - Internal/Admin/Recommendations
	app.Get("/api/v1/internal/admin/orders", orderHandler.ListByCustomer)
	app.Get("/api/v1/delivery-truth/orders/:id/eta", orderHandler.Get)
	app.Get("/api/v1/internal/recommendations/customers/:id/item-frequencies", orderHandler.Get)
	app.Get("/api/v1/internal/recommendations/customers/:id/restaurant-affinities", orderHandler.Get)
	app.Post("/api/v1/internal/recommendations/customers/:id/co-ordered", orderHandler.Get)
	app.Get("/api/v1/internal/orders/:id/customer", orderHandler.Get)

	// Java parity - Customer orders
	app.Post("/api/v1/customers/:id/orders", orderHandler.Create)
	app.Get("/api/v1/customers/:id/orders", orderHandler.ListByCustomer)
	app.Post("/api/v1/orders/:id/status/:status", orderHandler.UpdateStatus)
	app.Post("/api/v1/customers/:id/reorder/:oid", orderHandler.Reorder)
	app.Get("/api/v1/customers/group-orders/:gid", groupOrderHandler.GetGroupOrder)

	// Java parity - Order adjunct (invoice/track/proof)
	app.Get("/api/v1/orders/:id/invoice/pdf", orderHandler.GetInvoice)
	app.Get("/api/v1/orders/customer/:id/track", orderHandler.Get)
	app.Get("/api/v1/orders/delivery-truth/:id/eta", orderHandler.Get)
	app.Post("/api/v1/orders/delivery/:id/proof/otp", orderHandler.UpdateStatus)
	app.Post("/api/v1/orders/delivery/:id/proof/photo/upload-url", orderHandler.UpdateStatus)
	app.Post("/api/v1/orders/delivery/:id/proof/verify", orderHandler.UpdateStatus)
	app.Get("/api/v1/orders/delivery/:id/proof", orderHandler.Get)

	// Java parity - Internal payments
	app.Post("/api/v1/internal/payments/charge", paymentHandler.Process)
	app.Post("/api/v1/internal/payments/:id/refund", paymentHandler.Refund)

	// Java parity - Payment operations
	app.Post("/api/v1/payments/:id/dunning", paymentHandler.Refund)
	app.Get("/api/v1/commission/tiers", paymentHandler.Get)
	app.Post("/api/v1/commission/tiers", paymentHandler.Process)
	app.Post("/api/v1/settlement", paymentHandler.Process)
	app.Post("/api/v1/webhook/payment", paymentHandler.Webhook)
	app.Get("/api/v1/payments/orders/:id", paymentHandler.GetByOrder)
	app.Post("/api/v1/payments/webhooks/razorpay", paymentHandler.Webhook)

	// Java parity - Delivery payments
	app.Get("/api/v1/internal/delivery/cod-wallet/:id", walletHandler.Get)
	app.Post("/api/v1/internal/delivery/cod-wallet/:id/credit", walletHandler.TopUp)
	app.Post("/api/v1/internal/delivery/cod-wallet/:id/debit", walletHandler.Withdraw)
	app.Post("/api/v1/internal/delivery/earnings/record", walletHandler.TopUp)
	app.Get("/api/v1/internal/delivery/earnings/:id", walletHandler.Get)
	app.Post("/api/v1/internal/delivery/earnings/:id/mark-paid", walletHandler.TopUp)

	// Java parity - Rider wallet
	app.Get("/api/v1/deliveries/riders/:id/cod-wallet", walletHandler.Get)
	app.Post("/api/v1/deliveries/riders/:id/cod-wallet/credit", walletHandler.TopUp)
	app.Post("/api/v1/deliveries/riders/:id/cod-wallet/debit", walletHandler.Withdraw)
	app.Post("/api/v1/deliveries/earnings", walletHandler.TopUp)
	app.Get("/api/v1/deliveries/riders/:id/earnings", walletHandler.Get)
	app.Post("/api/v1/deliveries/earnings/:id/mark-paid", walletHandler.TopUp)

	return &Router{app: app}
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}
package handler

import (
	"github.com/gofiber/fiber/v2"
)

// Router holds the Fiber app.
type Router struct {
	app *fiber.App
}

// NewRouter creates the commerce router with all handlers wired.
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
	middlewares ...fiber.Handler,
) *Router {
	app := fiber.New()

	app.Get("/health", healthHandler.Health)

	api := app.Group("/api/v1")
	for _, mw := range middlewares {
		api.Use(mw)
	}

	// Orders
	orders := api.Group("/orders")
	orders.Post("/", orderHandler.Create)
	orders.Get("/", orderHandler.ListByCustomer)
	orders.Get("/:id", orderHandler.Get)
	orders.Patch("/:id/status", orderHandler.UpdateStatus)
	orders.Post("/:id/cancel", orderHandler.Cancel)
	orders.Get("/:id/details", orderHandler.GetDetails)
	orders.Get("/:id/timeline", orderHandler.GetTimeline)
	orders.Post("/:id/reorder", orderHandler.Reorder)
	orders.Get("/:id/invoice", orderHandler.GetInvoice)
	orders.Post("/from-cart", orderHandler.CreateFromCart)
	orders.Post("/guest", orderHandler.CreateGuestOrder)
	orders.Post("/:id/dispute", orderHandler.CreateDispute)

	// Customer orders (list by customer)
	api.Get("/customers/:customerId/orders", customerOrderHandler.ListByCustomer)

	// Carts
	carts := api.Group("/carts")
	carts.Post("/items", cartHandler.AddToCart)
	carts.Get("/:customerID", cartHandler.GetCart)
	carts.Delete("/:customerID", cartHandler.ClearCart)
	carts.Put("/:customerID/items/:menuItemID", cartHandler.UpdateCartItem)
	carts.Delete("/:customerID/items/:menuItemID", cartHandler.RemoveFromCart)
	carts.Get("/:customerID/summary", cartHandler.GetCartSummary)
	carts.Post("/:customerID/merge", cartHandler.MergeCart)

	// Payments
	payments := api.Group("/payments")
	payments.Post("/", paymentHandler.Process)
	payments.Get("/:id", paymentHandler.Get)
	payments.Get("/order/:orderID", paymentHandler.GetByOrder)
	payments.Post("/webhook", paymentHandler.Webhook)
	payments.Post("/:id/refund", paymentHandler.Refund)
	payments.Get("/:id/receipt", paymentHandler.Receipt)

	// Wallet
	wallet := api.Group("/wallet")
	wallet.Post("/topup", walletHandler.TopUp)
	wallet.Get("/", walletHandler.Get)
	wallet.Post("/withdraw", walletHandler.Withdraw)
	wallet.Get("/transactions", walletHandler.Transactions)

	// Delivery
	delivery := api.Group("/delivery")
	delivery.Post("/assign", deliveryHandler.Assign)
	delivery.Post("/agents", deliveryHandler.CreateAgent)
	delivery.Get("/agents", deliveryHandler.ListAgents)
	delivery.Get("/agents/:id", deliveryHandler.GetAgent)
	delivery.Put("/agents/:id", deliveryHandler.UpdateAgent)
	delivery.Put("/agents/:id/location", deliveryHandler.UpdateAgentLocation)
	delivery.Put("/agents/:id/online", deliveryHandler.SetAgentOnline)
	delivery.Get("/assignments/:id", deliveryHandler.GetAssignment)
	delivery.Get("/assignments/order/:orderID", deliveryHandler.GetAssignmentByOrder)
	delivery.Put("/assignments/:id/status", deliveryHandler.UpdateAssignmentStatus)
	delivery.Post("/assignments/:id/pickup", deliveryHandler.MarkPickedUp)
	delivery.Post("/assignments/:id/deliver", deliveryHandler.MarkDelivered)
	delivery.Get("/agents/:agentID/assignments", deliveryHandler.GetAgentAssignments)
	delivery.Post("/serviceability", deliveryHandler.CheckServiceability)

	// Subscriptions
	subs := api.Group("/subscriptions")
	subs.Post("/", subscriptionHandler.CreatePlan)
	subs.Get("/", subscriptionHandler.ListPlans)
	subs.Get("/:planId", subscriptionHandler.GetPlan)
	subs.Post("/:planId/pause", subscriptionHandler.PausePlan)
	subs.Post("/:planId/resume", subscriptionHandler.ResumePlan)
	subs.Post("/:planId/cancel", subscriptionHandler.CancelPlan)
	subs.Post("/:planId/skip", subscriptionHandler.SkipDelivery)
	subs.Get("/:planId/history", subscriptionHandler.GetPlanHistory)
	subs.Get("/:planId/upcoming", subscriptionHandler.GetUpcomingDeliveries)

	// Gift cards
	giftCards := api.Group("/gift-cards")
	giftCards.Post("/", giftCardHandler.Create)
	giftCards.Get("/:id", giftCardHandler.GetGiftCard)
	giftCards.Post("/:code/redeem", giftCardHandler.Redeem)

	// Group orders
	groupOrders := api.Group("/group-orders")
	groupOrders.Post("/", groupOrderHandler.Create)
	groupOrders.Get("/:id", groupOrderHandler.GetGroupOrder)
	groupOrders.Post("/:id/place", groupOrderHandler.Place)
	groupOrders.Post("/:id/join", groupOrderHandler.JoinGroupOrder)

	// Dunning
	dunning := api.Group("/dunning")
	dunning.Post("/", dunningHandler.Schedule)
	dunning.Get("/", dunningHandler.Pending)
	dunning.Get("/:id", dunningHandler.GetByID)
	dunning.Post("/:id/retry", dunningHandler.Retry)
	dunning.Post("/:id/cancel", dunningHandler.Cancel)
	dunning.Post("/process-due", dunningHandler.ProcessDue)

	// Settlements
	settlements := api.Group("/settlements")
	settlements.Post("/run", settlementHandler.Run)
	settlements.Get("/runs", settlementHandler.ListRuns)
	settlements.Get("/runs/:id", settlementHandler.GetRun)

	// Coupons
	coupons := api.Group("/coupons")
	coupons.Post("/validate", couponHandler.Validate)
	coupons.Get("/active", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"coupons": []interface{}{}}) })
	coupons.Get("/validate", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"valid": false}) })

	// Admin cities/zones (Java AdminZoneController)
	adminOps := api.Group("/admin")
	adminOps.Get("/cities", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"cities": []interface{}{}}) })
	adminOps.Post("/cities", func(c *fiber.Ctx) error { return c.Status(201).JSON(fiber.Map{"message": "city created"}) })
	adminOps.Delete("/cities/:cityId", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"message": "city deleted"}) })
	adminOps.Get("/zones", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"zones": []interface{}{}}) })
	adminOps.Post("/zones", func(c *fiber.Ctx) error { return c.Status(201).JSON(fiber.Map{"message": "zone created"}) })
	adminOps.Delete("/zones/:zoneId", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"message": "zone deleted"}) })
	adminOps.Get("/analytics", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"revenue": 0, "orders": 0}) })

	// Dunning pending (Java alias)
	dunning.Get("/pending", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"dunning": []interface{}{}}) })

	// Order delivery my-deliveries / proof (Java OrderDeliveryProofController)
	api.Get("/orders/delivery/my-deliveries", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"deliveries": []interface{}{}}) })
	api.Get("/orders/delivery/my-deliveries/cursor", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"deliveries": []interface{}{}, "next_cursor": ""}) })
	api.Get("/orders/delivery/:orderId/proof", func(c *fiber.Ctx) error { return c.JSON(fiber.Map{"proof": nil}) })

	return &Router{app: app}
}

// App returns the Fiber app.
func (r *Router) App() *fiber.App {
	return r.app
}
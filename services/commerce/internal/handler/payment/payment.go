package payment

import (
	"strconv"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

type Handler struct {
	svc *payment_service.Service
}

func New(svc *payment_service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	payments := router.Group("/payments")
	payments.Post("/", h.CreatePayment)
	payments.Get("/:id", h.GetPayment)
	payments.Post("/:id/complete", h.CompletePayment)
	payments.Post("/:id/fail", h.FailPayment)
	payments.Post("/:id/refund", h.RefundPayment)

	// Dispute routes
	disputes := router.Group("/disputes")
	disputes.Post("/", h.CreateDispute)
	disputes.Get("/:id", h.GetDispute)
	disputes.Get("/", h.ListDisputes)
	disputes.Post("/:id/resolve", h.ResolveDispute)
	disputes.Post("/:id/reject", h.RejectDispute)

	// Settlement routes
	settlements := router.Group("/settlements")
	settlements.Post("/runs", h.CreateSettlementRun)
	settlements.Get("/runs", h.ListSettlementRuns)
	settlements.Get("/runs/:id", h.GetSettlementRun)
	settlements.Post("/runs/:id/process", h.ProcessSettlementRun)
	settlements.Post("/restaurant", h.CreateRestaurantSettlement)
	settlements.Get("/runs/:id/restaurant", h.GetRestaurantSettlements)

	// Webhook endpoint
	router.Post("/webhooks/payment", h.HandleWebhook)

	wallets := router.Group("/wallets")
	wallets.Get("/balance", h.GetWalletBalance)
	wallets.Post("/topup", h.TopUpWallet)
	wallets.Get("/transactions", h.GetWalletTransactions)

	// Customer wallet aliases
	customersWallet := router.Group("/customers/wallet")
	customersWallet.Get("/balance", h.GetWalletBalance)
	customersWallet.Get("/transactions", h.GetWalletTransactions)
	customersWallet.Post("/top-up", h.TopUpWallet)
	customersWallet.Post("/add-money", h.TopUpWallet)

	// Provider webhook alias (Razorpay)
	router.Post("/payments/webhooks/razorpay", h.HandleWebhook)

	// Payment by order alias
	payments.Get("/orders/:orderId", h.GetPaymentByOrder)
}

type CreatePaymentRequest struct {
	OrderID        int64  `json:"order_id" validate:"required"`
	CustomerID     int64  `json:"customer_id" validate:"required"`
	Amount         string `json:"amount" validate:"required"`
	Currency       string `json:"currency"`
	Purpose        string `json:"purpose"`
	PaymentMethod  string `json:"payment_method"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
	WalletAmount   string `json:"wallet_amount"`
	GatewayAmount  string `json:"gateway_amount"`
}

func (h *Handler) CreatePayment(c *fiber.Ctx) error {
	var req CreatePaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	amount, _ := decimal.NewFromString(req.Amount)
	walletAmount := decimal.Zero
	if req.WalletAmount != "" {
		walletAmount, _ = decimal.NewFromString(req.WalletAmount)
	}
	gatewayAmount := decimal.Zero
	if req.GatewayAmount != "" {
		gatewayAmount, _ = decimal.NewFromString(req.GatewayAmount)
	}

	paymentReq := &payment_domain.PaymentCreateRequest{
		OrderID:        req.OrderID,
		CustomerID:     req.CustomerID,
		Amount:         amount,
		Currency:       req.Currency,
		Purpose:        payment_domain.PaymentPurpose(req.Purpose),
		PaymentMethod:  payment_domain.PaymentMethod(req.PaymentMethod),
		IdempotencyKey: req.IdempotencyKey,
		WalletAmount:   walletAmount,
		GatewayAmount:  gatewayAmount,
	}

	resp, err := h.svc.CreatePayment(c.Context(), paymentReq)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(resp)
}

func (h *Handler) GetPayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	resp, err := h.svc.GetPayment(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Payment not found"})
	}

	return c.JSON(resp)
}

func (h *Handler) GetPaymentByOrder(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	resp, err := h.svc.GetPaymentByOrder(c.Context(), int64(orderID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if resp == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Payment not found for order"})
	}
	return c.JSON(resp)
}

func (h *Handler) CompletePayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	type CompleteRequest struct {
		Provider      string `json:"provider"`
		ProviderRef   string `json:"provider_ref"`
		TransactionID string `json:"transaction_id"`
	}
	var req CompleteRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	resp, err := h.svc.CompletePayment(c.Context(), int64(id), req.Provider, req.ProviderRef, req.TransactionID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

func (h *Handler) FailPayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	type FailRequest struct {
		Reason string `json:"reason" validate:"required"`
	}
	var req FailRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.FailPayment(c.Context(), int64(id), req.Reason); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Payment marked as failed"})
}

func (h *Handler) GetWalletBalance(c *fiber.Ctx) error {
	customerIDStr := c.Query("customer_id")
	if customerIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid customer_id"})
	}

	balance, err := h.svc.GetWalletBalance(c.Context(), customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"balance": balance})
}

func (h *Handler) TopUpWallet(c *fiber.Ctx) error {
	type TopUpRequest struct {
		CustomerID    int64  `json:"customer_id" validate:"required"`
		Amount        string `json:"amount" validate:"required"`
		PaymentMethod string `json:"payment_method" validate:"required"`
	}
	var req TopUpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, _ := decimal.NewFromString(req.Amount)
	if err := h.svc.TopUpWallet(c.Context(), req.CustomerID, amount, req.PaymentMethod); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Wallet topped up successfully"})
}

func (h *Handler) GetWalletTransactions(c *fiber.Ctx) error {
	customerIDStr := c.Query("customer_id")
	if customerIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid customer_id"})
	}

	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	txs, err := h.svc.GetWalletTransactions(c.Context(), customerID, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(txs)
}

// Refund endpoints
type RefundRequest struct {
	Amount   string `json:"amount" validate:"required"`
	Reason   string `json:"reason" validate:"required"`
}

func (h *Handler) RefundPayment(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	var req RefundRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid amount"})
	}

	resp, err := h.svc.RefundPayment(c.Context(), int64(id), amount, req.Reason)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(resp)
}

// Dispute endpoints
type CreateDisputeRequest struct {
	PaymentID  int64  `json:"payment_id" validate:"required"`
	CustomerID int64  `json:"customer_id" validate:"required"`
	Reason     string `json:"reason" validate:"required"`
	Amount     string `json:"amount" validate:"required"`
}

func (h *Handler) CreateDispute(c *fiber.Ctx) error {
	var req CreateDisputeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, err := decimal.NewFromString(req.Amount)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid amount"})
	}

	dispute := &payment_domain.Dispute{
		PaymentID:  req.PaymentID,
		CustomerID: req.CustomerID,
		Reason:     req.Reason,
		Amount:     amount,
		Status:     "OPEN",
	}

	dispute, err = h.svc.CreateDispute(c.Context(), dispute)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(dispute)
}

func (h *Handler) GetDispute(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	dispute, err := h.svc.GetDispute(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if dispute == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Dispute not found"})
	}

	return c.JSON(dispute)
}

func (h *Handler) ListDisputes(c *fiber.Ctx) error {
	customerIDStr := c.Query("customer_id")
	if customerIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid customer_id"})
	}

	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	disputes, err := h.svc.ListDisputes(c.Context(), customerID, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(disputes)
}

type ResolveDisputeRequest struct {
	Resolution string `json:"resolution" validate:"required"`
	AdminID    int64  `json:"admin_id" validate:"required"`
}

func (h *Handler) ResolveDispute(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	var req ResolveDisputeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	err = h.svc.ResolveDispute(c.Context(), int64(id), req.Resolution, req.AdminID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Dispute resolved successfully"})
}

func (h *Handler) RejectDispute(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	var req struct {
		Reason  string `json:"reason" validate:"required"`
		AdminID int64  `json:"admin_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	err = h.svc.RejectDispute(c.Context(), int64(id), req.Reason, req.AdminID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Dispute rejected successfully"})
}

// Webhook endpoints
func (h *Handler) HandleWebhook(c *fiber.Ctx) error {
	eventType := c.Get("X-Event-Type")
	signature := c.Get("X-Signature")
	payload := c.Body()

	if eventType == "" {
		return c.Status(400).JSON(fiber.Map{"error": "X-Event-Type header required"})
	}

	if err := h.svc.VerifyAndProcessWebhook(c.Context(), payload, signature, eventType); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Webhook processed successfully"})
}

// Settlement endpoints
func (h *Handler) CreateSettlementRun(c *fiber.Ctx) error {
	var req struct {
		RunDate string `json:"run_date" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	runDate, err := time.Parse(time.RFC3339, req.RunDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid date format, use RFC3339"})
	}

	run, err := h.svc.CreateSettlementRun(c.Context(), runDate)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(run)
}

func (h *Handler) ListSettlementRuns(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	runs, err := h.svc.ListSettlementRuns(c.Context(), limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(runs)
}

func (h *Handler) GetSettlementRun(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	run, err := h.svc.GetSettlementRun(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if run == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Settlement run not found"})
	}

	return c.JSON(run)
}

func (h *Handler) ProcessSettlementRun(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	err = h.svc.ProcessSettlementRun(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Settlement run processed successfully"})
}

func (h *Handler) CreateRestaurantSettlement(c *fiber.Ctx) error {
	var req payment_domain.RestaurantSettlement
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	settlement, err := h.svc.CreateRestaurantSettlement(c.Context(), &req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(settlement)
}

func (h *Handler) GetRestaurantSettlements(c *fiber.Ctx) error {
	runID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	settlements, err := h.svc.GetRestaurantSettlements(c.Context(), int64(runID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(settlements)
}
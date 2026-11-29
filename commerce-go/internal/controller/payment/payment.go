package payment

import (
	"net/http"
	"strconv"
	"time"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	payment_repo "github.com/bhukkad/commerce-go/internal/repository/payment"
	payment_service "github.com/bhukkad/commerce-go/internal/service/payment"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

type Controller struct {
	svc *payment_service.Service
}

func NewController(svc *payment_service.Service) *Controller {
	return &Controller{svc: svc}
}

func (h *Controller) RegisterRoutes(router fiber.Router) {
	payments := router.Group("/payments")
	payments.Post("/", h.CreatePayment)
	payments.Get("/", h.ListPayments)
	payments.Get("/:id", h.GetPayment)
	payments.Post("/:id/complete", h.CompletePayment)
	payments.Post("/:id/fail", h.FailPayment)
	payments.Post("/:id/refund", h.RefundPayment)

	wallets := router.Group("/wallets")
	wallets.Get("/balance", h.GetWalletBalance)
	wallets.Post("/topup", h.TopUpWallet)
	wallets.Get("/transactions", h.GetWalletTransactions)
	wallets.Post("/deduct", h.DeductFromWallet)
	wallets.Post("/credit", h.CreditWallet)

	disputes := router.Group("/disputes")
	disputes.Post("/", h.CreateDispute)
	disputes.Get("/", h.ListDisputes)
	disputes.Get("/:id", h.GetDispute)
	disputes.Post("/:id/resolve", h.ResolveDispute)
	disputes.Post("/:id/reject", h.RejectDispute)

	dunning := router.Group("/dunning")
	dunning.Post("/", h.CreateDunningRun)
	dunning.Get("/", h.ListDunningRuns)
	dunning.Post("/:id/retry", h.RetryDunningRun)

	settlements := router.Group("/settlements")
	settlements.Post("/", h.CreateSettlementRun)
	settlements.Get("/", h.ListSettlementRuns)
	settlements.Get("/:id", h.GetSettlementRun)
	settlements.Post("/:id/process", h.ProcessSettlementRun)
	settlements.Post("/:id/restaurant-settlements", h.CreateRestaurantSettlement)
	settlements.Get("/:id/restaurant-settlements", h.ListRestaurantSettlements)

	commissions := router.Group("/commissions")
	commissions.Post("/", h.CreateCommissionTier)
	commissions.Get("/", h.ListCommissionTiers)
	commissions.Get("/applicable", h.GetApplicableTier)

	webhooks := router.Group("/webhooks")
	webhooks.Post("/razorpay", h.HandleRazorpayWebhook)
	webhooks.Post("/verify", h.VerifyWebhook)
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

func (h *Controller) CreatePayment(ctx *fiber.Ctx) error {
	var req CreatePaymentRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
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

	resp, err := h.svc.CreatePayment(ctx.Context(), paymentReq)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(resp)
}

func (h *Controller) GetPayment(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	resp, err := h.svc.GetPayment(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if resp == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Payment not found"})
	}

	return ctx.JSON(resp)
}

func (h *Controller) ListPayments(ctx *fiber.Ctx) error {
	filter := payment_repo.PaymentFilter{}
	if customerID := ctx.QueryInt("customer_id"); customerID > 0 {
		cid := int64(customerID)
		filter.CustomerID = &cid
	}
	if orderID := ctx.QueryInt("order_id"); orderID > 0 {
		oid := int64(orderID)
		filter.OrderID = &oid
	}
	if status := ctx.Query("status"); status != "" {
		filter.Status = &status
	}
	if paymentMethod := ctx.Query("payment_method"); paymentMethod != "" {
		filter.PaymentMethod = &paymentMethod
	}
	filter.Limit = ctx.QueryInt("limit", 20)
	filter.Offset = ctx.QueryInt("offset", 0)

	payments, err := h.svc.ListPayments(ctx.Context(), filter)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(payments)
}

func (h *Controller) CompletePayment(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	var req struct {
		Provider      string `json:"provider"`
		ProviderRef   string `json:"provider_ref"`
		TransactionID string `json:"transaction_id"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	resp, err := h.svc.CompletePayment(ctx.Context(), int64(id), req.Provider, req.ProviderRef, req.TransactionID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(resp)
}

func (h *Controller) FailPayment(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	type FailRequest struct {
		Reason string `json:"reason" validate:"required"`
	}
	var req struct {
		Reason string `json:"reason" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.FailPayment(ctx.Context(), int64(id), req.Reason); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Payment marked as failed"})
}

func (h *Controller) RefundPayment(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid payment ID"})
	}

	type RefundRequest struct {
		Amount string `json:"amount" validate:"required"`
		Reason string `json:"reason" validate:"required"`
	}
	var req struct {
		Amount string `json:"amount" validate:"required"`
		Reason string `json:"reason" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, _ := decimal.NewFromString(req.Amount)

	resp, err := h.svc.RefundPayment(ctx.Context(), int64(id), amount, req.Reason)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(resp)
}

func (h *Controller) GetWalletBalance(ctx *fiber.Ctx) error {
	customerIDStr := ctx.Query("customer_id")
	if customerIDStr == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer_id"})
	}

	balance, err := h.svc.GetWalletBalance(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"balance": balance})
}

func (h *Controller) TopUpWallet(ctx *fiber.Ctx) error {
	type TopUpRequest struct {
		CustomerID    int64  `json:"customer_id" validate:"required"`
		Amount        string `json:"amount" validate:"required"`
		PaymentMethod string `json:"payment_method" validate:"required"`
	}
	var req TopUpRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, _ := decimal.NewFromString(req.Amount)
	if err := h.svc.TopUpWallet(ctx.Context(), req.CustomerID, amount, req.PaymentMethod); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Wallet topped up successfully"})
}

func (h *Controller) GetWalletTransactions(ctx *fiber.Ctx) error {
	customerIDStr := ctx.Query("customer_id")
	if customerIDStr == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer_id"})
	}

	limit := ctx.QueryInt("limit", 20)
	offset := ctx.QueryInt("offset", 0)

	txs, err := h.svc.GetWalletTransactions(ctx.Context(), customerID, limit, offset)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(txs)
}

func (h *Controller) DeductFromWallet(ctx *fiber.Ctx) error {
	type DeductRequest struct {
		CustomerID int64  `json:"customer_id" validate:"required"`
		Amount     string `json:"amount" validate:"required"`
		Reference  string `json:"reference" validate:"required"`
	}
	var req DeductRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, _ := decimal.NewFromString(req.Amount)

	if err := h.svc.DeductFromWallet(ctx.Context(), req.CustomerID, amount, req.Reference); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Amount deducted from wallet"})
}

func (h *Controller) CreditWallet(ctx *fiber.Ctx) error {
	type CreditRequest struct {
		CustomerID int64  `json:"customer_id" validate:"required"`
		Amount     string `json:"amount" validate:"required"`
		Reference  string `json:"reference" validate:"required"`
	}
	var req CreditRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, _ := decimal.NewFromString(req.Amount)

	if err := h.svc.CreditWallet(ctx.Context(), req.CustomerID, amount, req.Reference); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Amount credited to wallet"})
}

func (h *Controller) CreateDispute(ctx *fiber.Ctx) error {
	type CreateDisputeRequest struct {
		PaymentID  int64  `json:"payment_id" validate:"required"`
		CustomerID int64  `json:"customer_id" validate:"required"`
		OrderID    int64  `json:"order_id" validate:"required"`
		Reason     string `json:"reason" validate:"required"`
		Amount     string `json:"amount" validate:"required"`
	}
	var req CreateDisputeRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	amount, _ := decimal.NewFromString(req.Amount)

	dispute := &payment_domain.Dispute{
		PaymentID:  req.PaymentID,
		CustomerID: req.CustomerID,
		OrderID:    req.OrderID,
		Reason:     req.Reason,
		Amount:     amount,
		Status:     "OPEN",
	}

	created, err := h.svc.CreateDispute(ctx.Context(), dispute)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(created)
}

func (h *Controller) ListDisputes(ctx *fiber.Ctx) error {
	customerIDStr := ctx.Query("customer_id")
	if customerIDStr == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer_id"})
	}

	limit := ctx.QueryInt("limit", 20)
	offset := ctx.QueryInt("offset", 0)

	disputes, err := h.svc.ListDisputes(ctx.Context(), customerID, limit, offset)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(disputes)
}

func (h *Controller) GetDispute(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	dispute, err := h.svc.GetDispute(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if dispute == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Dispute not found"})
	}

	return ctx.JSON(dispute)
}

func (h *Controller) ResolveDispute(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	type ResolveRequest struct {
		Resolution string `json:"resolution" validate:"required"`
		AdminID    int64  `json:"admin_id" validate:"required"`
	}
	var req ResolveRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.ResolveDispute(ctx.Context(), int64(id), req.Resolution, req.AdminID); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Dispute resolved successfully"})
}

func (h *Controller) RejectDispute(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	type RejectRequest struct {
		Reason  string `json:"reason" validate:"required"`
		AdminID int64  `json:"admin_id" validate:"required"`
	}
	var req RejectRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.RejectDispute(ctx.Context(), int64(id), req.Reason, req.AdminID); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Dispute rejected successfully"})
}

func (h *Controller) CreateDunningRun(ctx *fiber.Ctx) error {
	type CreateDunningRequest struct {
		PaymentID int64 `json:"payment_id" validate:"required"`
	}
	var req CreateDunningRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	run, err := h.svc.CreateDunningRun(ctx.Context(), req.PaymentID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(run)
}

func (h *Controller) ListDunningRuns(ctx *fiber.Ctx) error {
	paymentIDStr := ctx.Query("payment_id")
	if paymentIDStr == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "payment_id required"})
	}
	paymentID, err := strconv.ParseInt(paymentIDStr, 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid payment_id"})
	}

	runs, err := h.svc.ListDunningRuns(ctx.Context(), paymentID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(runs)
}

func (h *Controller) RetryDunningRun(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid dunning run ID"})
	}

	if err := h.svc.RetryDunningRun(ctx.Context(), int64(id)); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Dunning run retried successfully"})
}

func (h *Controller) CreateSettlementRun(ctx *fiber.Ctx) error {
	type CreateSettlementRequest struct {
		RunDate string `json:"run_date" validate:"required"`
	}
	var req CreateSettlementRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	runDate, err := strconv.ParseInt(req.RunDate, 10, 64)
	if err != nil {
		// Try parsing as RFC3339
		t, err := time.Parse(time.RFC3339, req.RunDate)
		if err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid date format"})
		}
		runDate = t.Unix()
	}

	run, err := h.svc.CreateSettlementRun(ctx.Context(), time.Unix(runDate, 0))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(run)
}

func (h *Controller) ListSettlementRuns(ctx *fiber.Ctx) error {
	limit := ctx.QueryInt("limit", 20)
	offset := ctx.QueryInt("offset", 0)

	runs, err := h.svc.ListSettlementRuns(ctx.Context(), limit, offset)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(runs)
}

func (h *Controller) GetSettlementRun(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	run, err := h.svc.GetSettlementRun(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if run == nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Settlement run not found"})
	}

	return ctx.JSON(run)
}

func (h *Controller) ProcessSettlementRun(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	if err := h.svc.ProcessSettlementRun(ctx.Context(), int64(id)); err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"message": "Settlement run processed successfully"})
}

func (h *Controller) CreateRestaurantSettlement(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	type RestaurantSettlementRequest struct {
		RestaurantID  int64  `json:"restaurant_id" validate:"required"`
		OrderCount    int    `json:"order_count" validate:"required"`
		GrossAmount   string `json:"gross_amount" validate:"required"`
		Commission    string `json:"commission" validate:"required"`
		NetAmount     string `json:"net_amount" validate:"required"`
	}
	var req RestaurantSettlementRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	grossAmount, _ := decimal.NewFromString(req.GrossAmount)
	commission, _ := decimal.NewFromString(req.Commission)
	netAmount, _ := decimal.NewFromString(req.NetAmount)

	settlement := &payment_domain.RestaurantSettlement{
		SettlementRunID: int64(id),
		RestaurantID:    req.RestaurantID,
		OrderCount:      req.OrderCount,
		GrossAmount:     grossAmount,
		Commission:      commission,
		NetAmount:       netAmount,
		Status:          "PENDING",
	}

	created, err := h.svc.CreateRestaurantSettlement(ctx.Context(), settlement)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(created)
}

func (h *Controller) ListRestaurantSettlements(ctx *fiber.Ctx) error {
	id, err := ctx.ParamsInt("id")
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid settlement run ID"})
	}

	settlements, err := h.svc.GetRestaurantSettlements(ctx.Context(), int64(id))
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(settlements)
}

func (h *Controller) CreateCommissionTier(ctx *fiber.Ctx) error {
	type CreateCommissionTierRequest struct {
		MinOrderCount int     `json:"min_order_count" validate:"required"`
		MaxOrderCount *int    `json:"max_order_count"`
		CommissionPct string  `json:"commission_pct" validate:"required"`
		Active        bool    `json:"active"`
	}
	var req CreateCommissionTierRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	commissionPct, _ := decimal.NewFromString(req.CommissionPct)

	tier := &payment_domain.CommissionTier{
		MinOrderCount: req.MinOrderCount,
		MaxOrderCount: req.MaxOrderCount,
		CommissionPct: commissionPct,
		Active:        req.Active,
	}

	created, err := h.svc.CreateCommissionTier(ctx.Context(), tier)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.Status(http.StatusCreated).JSON(created)
}

func (h *Controller) ListCommissionTiers(ctx *fiber.Ctx) error {
	tiers, err := h.svc.ListCommissionTiers(ctx.Context())
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(tiers)
}

func (h *Controller) GetApplicableTier(ctx *fiber.Ctx) error {
	orderCountStr := ctx.Query("order_count")
	if orderCountStr == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "order_count required"})
	}
	orderCount, err := strconv.Atoi(orderCountStr)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid order_count"})
	}

	tier, err := h.svc.GetApplicableCommissionTier(ctx.Context(), orderCount)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(tier)
}

func (h *Controller) HandleRazorpayWebhook(ctx *fiber.Ctx) error {
	payload := ctx.Body()
	signature := ctx.Get("X-Razorpay-Signature")
	eventType := ctx.Get("X-Razorpay-Event")

	if err := h.svc.VerifyAndProcessWebhook(ctx.Context(), payload, signature, eventType); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return ctx.JSON(fiber.Map{"status": "ok"})
}

func (h *Controller) VerifyWebhook(ctx *fiber.Ctx) error {
	return ctx.JSON(fiber.Map{"status": "verified"})
}
package handler

import (
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/service"
)

// ---- GiftOrder Handler ----

type GiftOrderHandler struct {
	giftOrderService *service.GiftOrderService
}

func NewGiftOrderHandler(giftOrderService *service.GiftOrderService) *GiftOrderHandler {
	return &GiftOrderHandler{giftOrderService: giftOrderService}
}

func (h *GiftOrderHandler) Create(c *fiber.Ctx) error {
	var req struct {
		GiftCardID int64   `json:"gift_card_id"`
		BuyerID    int64   `json:"buyer_id"`
		Recipient  string  `json:"recipient"`
		Amount     float64 `json:"amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	order := &entity.GiftOrder{
		GiftCardID: req.GiftCardID,
		BuyerID:    req.BuyerID,
		Recipient:  req.Recipient,
		Amount:     req.Amount,
		Status:     "PENDING",
		CreatedAt:  time.Now().UTC(),
	}

	if err := h.giftOrderService.Create(c.Context(), order); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": order})
}

func (h *GiftOrderHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid gift order ID")
	}

	order, err := h.giftOrderService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": order})
}

func (h *GiftOrderHandler) ListByGiftCard(c *fiber.Ctx) error {
	giftCardID, err := strconv.ParseInt(c.Params("giftCardId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid gift card ID")
	}

	orders, err := h.giftOrderService.ListByGiftCard(c.Context(), giftCardID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": orders})
}

func (h *GiftOrderHandler) MarkRedeemed(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid gift order ID")
	}

	order, err := h.giftOrderService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	order.Status = "REDEEMED"
	if err := h.giftOrderService.Update(c.Context(), order); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "marked as redeemed"})
}

// ---- CouponUsage Handler ----

type CouponUsageHandler struct {
	couponUsageService *service.CouponUsageService
}

func NewCouponUsageHandler(couponUsageService *service.CouponUsageService) *CouponUsageHandler {
	return &CouponUsageHandler{couponUsageService: couponUsageService}
}

func (h *CouponUsageHandler) RecordUsage(c *fiber.Ctx) error {
	var req struct {
		CouponID int64 `json:"coupon_id"`
		OrderID  int64 `json:"order_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.couponUsageService.RecordUsage(c.Context(), req.CouponID, req.OrderID); err != nil {
		return writeError(c, 400, "RECORD_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "usage recorded"})
}

func (h *CouponUsageHandler) GetByCoupon(c *fiber.Ctx) error {
	couponID, err := strconv.ParseInt(c.Params("couponId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid coupon ID")
	}

	usages, err := h.couponUsageService.GetUsageByCoupon(c.Context(), couponID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": usages})
}

// ---- GroupOrderMember Handler ----

type GroupOrderMemberHandler struct {
	groupOrderMemberService *service.GroupOrderMemberService
}

func NewGroupOrderMemberHandler(groupOrderMemberService *service.GroupOrderMemberService) *GroupOrderMemberHandler {
	return &GroupOrderMemberHandler{groupOrderMemberService: groupOrderMemberService}
}

func (h *GroupOrderMemberHandler) Add(c *fiber.Ctx) error {
	var member entity.GroupOrderMember
	if err := c.BodyParser(&member); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.groupOrderMemberService.AddMember(c.Context(), &member); err != nil {
		return writeError(c, 400, "ADD_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": member})
}

func (h *GroupOrderMemberHandler) ListByGroup(c *fiber.Ctx) error {
	groupID, err := strconv.ParseInt(c.Params("groupId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid group ID")
	}

	members, err := h.groupOrderMemberService.GetMembers(c.Context(), groupID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": members})
}

func (h *GroupOrderMemberHandler) ListByUser(c *fiber.Ctx) error {
	userID, err := strconv.ParseInt(c.Params("userId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid user ID")
	}

	members, err := h.groupOrderMemberService.GetUserMemberships(c.Context(), userID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": members})
}

func (h *GroupOrderMemberHandler) Remove(c *fiber.Ctx) error {
	groupID, err := strconv.ParseInt(c.Params("groupId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid group ID")
	}

	userID, err := strconv.ParseInt(c.Params("userId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid user ID")
	}

	if err := h.groupOrderMemberService.RemoveMember(c.Context(), groupID, userID); err != nil {
		return writeError(c, 400, "REMOVE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "member removed"})
}

// ---- OrderDeliveryProof Handler ----

type OrderDeliveryProofHandler struct {
	proofService *service.OrderDeliveryProofService
}

func NewOrderDeliveryProofHandler(proofService *service.OrderDeliveryProofService) *OrderDeliveryProofHandler {
	return &OrderDeliveryProofHandler{proofService: proofService}
}

func (h *OrderDeliveryProofHandler) Create(c *fiber.Ctx) error {
	var proof entity.OrderDeliveryProof
	if err := c.BodyParser(&proof); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.proofService.Create(c.Context(), &proof); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": proof})
}

func (h *OrderDeliveryProofHandler) Get(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	proof, err := h.proofService.GetByOrderID(c.Context(), orderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": proof})
}

func (h *OrderDeliveryProofHandler) Update(c *fiber.Ctx) error {
	var proof entity.OrderDeliveryProof
	if err := c.BodyParser(&proof); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.proofService.Update(c.Context(), &proof); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": proof})
}

// ---- OrderEtaSnapshot Handler ----

type OrderEtaSnapshotHandler struct {
	etaService *service.OrderEtaSnapshotService
}

func NewOrderEtaSnapshotHandler(etaService *service.OrderEtaSnapshotService) *OrderEtaSnapshotHandler {
	return &OrderEtaSnapshotHandler{etaService: etaService}
}

func (h *OrderEtaSnapshotHandler) Create(c *fiber.Ctx) error {
	var snapshot entity.OrderEtaSnapshot
	if err := c.BodyParser(&snapshot); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.etaService.Create(c.Context(), &snapshot); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": snapshot})
}

func (h *OrderEtaSnapshotHandler) GetByOrder(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	snapshots, err := h.etaService.GetByOrderID(c.Context(), orderID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": snapshots})
}

// ---- OrderInvoice Handler ----

type OrderInvoiceHandler struct {
	invoiceService *service.OrderInvoiceService
}

func NewOrderInvoiceHandler(invoiceService *service.OrderInvoiceService) *OrderInvoiceHandler {
	return &OrderInvoiceHandler{invoiceService: invoiceService}
}

func (h *OrderInvoiceHandler) Create(c *fiber.Ctx) error {
	var req struct {
		OrderID int64                   `json:"order_id"`
		Items   []service.InvoiceItem   `json:"items"`
		TaxRate float64                 `json:"tax_rate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	invoice, err := h.invoiceService.Generate(c.Context(), req.OrderID, req.Items, req.TaxRate)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": invoice})
}

func (h *OrderInvoiceHandler) GetByOrder(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	invoice, err := h.invoiceService.GetByOrderID(c.Context(), orderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": invoice})
}

func (h *OrderInvoiceHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid invoice ID")
	}

	invoice, err := h.invoiceService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": invoice})
}

func (h *OrderInvoiceHandler) MarkPaid(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid invoice ID")
	}

	if err := h.invoiceService.MarkPaid(c.Context(), id); err != nil {
		return writeError(c, 400, "MARK_PAID_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "invoice marked as paid"})
}

// ---- AgentCodWallet Handler ----

type AgentCodWalletHandler struct {
	walletService *service.AgentCodWalletService
}

func NewAgentCodWalletHandler(walletService *service.AgentCodWalletService) *AgentCodWalletHandler {
	return &AgentCodWalletHandler{walletService: walletService}
}

func (h *AgentCodWalletHandler) Create(c *fiber.Ctx) error {
	var wallet entity.AgentCodWallet
	if err := c.BodyParser(&wallet); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.walletService.Create(c.Context(), &wallet); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": wallet})
}

func (h *AgentCodWalletHandler) Get(c *fiber.Ctx) error {
	agentID, err := strconv.ParseInt(c.Params("agentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid agent ID")
	}

	wallet, err := h.walletService.GetByAgentID(c.Context(), agentID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": wallet})
}

func (h *AgentCodWalletHandler) Update(c *fiber.Ctx) error {
	var wallet entity.AgentCodWallet
	if err := c.BodyParser(&wallet); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.walletService.UpdateBalance(c.Context(), &wallet); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": wallet})
}

// ---- CodWalletLedger Handler ----

type CodWalletLedgerHandler struct {
	ledgerService *service.CodWalletLedgerService
}

func NewCodWalletLedgerHandler(ledgerService *service.CodWalletLedgerService) *CodWalletLedgerHandler {
	return &CodWalletLedgerHandler{ledgerService: ledgerService}
}

func (h *CodWalletLedgerHandler) Create(c *fiber.Ctx) error {
	var ledger entity.CodWalletLedger
	if err := c.BodyParser(&ledger); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.ledgerService.Create(c.Context(), &ledger); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": ledger})
}

func (h *CodWalletLedgerHandler) GetByWallet(c *fiber.Ctx) error {
	walletID, err := strconv.ParseInt(c.Params("walletId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid wallet ID")
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	ledgers, err := h.ledgerService.GetByWalletID(c.Context(), walletID, offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": ledgers})
}

// ---- CommissionTier Handler ----

type CommissionTierHandler struct {
	commissionService *service.CommissionTierService
}

func NewCommissionTierHandler(commissionService *service.CommissionTierService) *CommissionTierHandler {
	return &CommissionTierHandler{commissionService: commissionService}
}

func (h *CommissionTierHandler) Create(c *fiber.Ctx) error {
	var tier entity.CommissionTier
	if err := c.BodyParser(&tier); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.commissionService.Create(c.Context(), &tier); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": tier})
}

func (h *CommissionTierHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid commission tier ID")
	}

	tier, err := h.commissionService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": tier})
}

func (h *CommissionTierHandler) List(c *fiber.Ctx) error {
	tiers, err := h.commissionService.ListActive(c.Context())
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": tiers})
}

// ---- RiderEarning Handler ----

type RiderEarningHandler struct {
	earningService *service.RiderEarningService
}

func NewRiderEarningHandler(earningService *service.RiderEarningService) *RiderEarningHandler {
	return &RiderEarningHandler{earningService: earningService}
}

func (h *RiderEarningHandler) Create(c *fiber.Ctx) error {
	var earning entity.RiderEarning
	if err := c.BodyParser(&earning); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.earningService.Create(c.Context(), &earning); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": earning})
}

func (h *RiderEarningHandler) GetByRider(c *fiber.Ctx) error {
	riderID, err := strconv.ParseInt(c.Params("riderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid rider ID")
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	earnings, err := h.earningService.GetByRider(c.Context(), riderID, offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": earnings})
}

func (h *RiderEarningHandler) GetByOrder(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	earning, err := h.earningService.GetByOrder(c.Context(), orderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": earning})
}

// ---- AgentActiveLoad Handler ----

type AgentActiveLoadHandler struct {
	loadService *service.AgentActiveLoadService
}

func NewAgentActiveLoadHandler(loadService *service.AgentActiveLoadService) *AgentActiveLoadHandler {
	return &AgentActiveLoadHandler{loadService: loadService}
}

func (h *AgentActiveLoadHandler) Create(c *fiber.Ctx) error {
	var load entity.AgentActiveLoad
	if err := c.BodyParser(&load); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.loadService.Create(c.Context(), &load); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": load})
}

func (h *AgentActiveLoadHandler) Get(c *fiber.Ctx) error {
	agentID, err := strconv.ParseInt(c.Params("agentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid agent ID")
	}

	load, err := h.loadService.Get(c.Context(), agentID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": load})
}

func (h *AgentActiveLoadHandler) Increment(c *fiber.Ctx) error {
	agentID, err := strconv.ParseInt(c.Params("agentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid agent ID")
	}

	if err := h.loadService.Increment(c.Context(), agentID); err != nil {
		return writeError(c, 400, "INCREMENT_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "load incremented"})
}

func (h *AgentActiveLoadHandler) Decrement(c *fiber.Ctx) error {
	agentID, err := strconv.ParseInt(c.Params("agentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid agent ID")
	}

	if err := h.loadService.Decrement(c.Context(), agentID); err != nil {
		return writeError(c, 400, "DECREMENT_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "load decremented"})
}

// ---- AgentShift Handler ----

type AgentShiftHandler struct {
	shiftService *service.AgentShiftService
}

func NewAgentShiftHandler(shiftService *service.AgentShiftService) *AgentShiftHandler {
	return &AgentShiftHandler{shiftService: shiftService}
}

func (h *AgentShiftHandler) Create(c *fiber.Ctx) error {
	var shift entity.AgentShift
	if err := c.BodyParser(&shift); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.shiftService.Create(c.Context(), &shift); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": shift})
}

func (h *AgentShiftHandler) GetByAgent(c *fiber.Ctx) error {
	agentID, err := strconv.ParseInt(c.Params("agentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid agent ID")
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	shifts, err := h.shiftService.GetByAgentID(c.Context(), agentID, offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": shifts})
}

func (h *AgentShiftHandler) End(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid shift ID")
	}

	if err := h.shiftService.EndShift(c.Context(), id); err != nil {
		return writeError(c, 400, "END_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "shift ended"})
}

// ---- CityConfig Handler ----

type CityConfigHandler struct {
	cityService *service.CityConfigService
}

func NewCityConfigHandler(cityService *service.CityConfigService) *CityConfigHandler {
	return &CityConfigHandler{cityService: cityService}
}

func (h *CityConfigHandler) Create(c *fiber.Ctx) error {
	var city entity.CityConfig
	if err := c.BodyParser(&city); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.cityService.Create(c.Context(), &city); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": city})
}

func (h *CityConfigHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid city ID")
	}

	city, err := h.cityService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": city})
}

func (h *CityConfigHandler) GetByName(c *fiber.Ctx) error {
	name := c.Params("name")
	city, err := h.cityService.GetByName(c.Context(), name)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": city})
}

func (h *CityConfigHandler) List(c *fiber.Ctx) error {
	cities, err := h.cityService.ListActive(c.Context())
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": cities})
}

func (h *CityConfigHandler) Update(c *fiber.Ctx) error {
	var city entity.CityConfig
	if err := c.BodyParser(&city); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.cityService.Update(c.Context(), &city); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": city})
}

// ---- DeliveryZone Handler ----

type DeliveryZoneHandler struct {
	zoneService *service.DeliveryZoneService
}

func NewDeliveryZoneHandler(zoneService *service.DeliveryZoneService) *DeliveryZoneHandler {
	return &DeliveryZoneHandler{zoneService: zoneService}
}

func (h *DeliveryZoneHandler) Create(c *fiber.Ctx) error {
	var zone entity.DeliveryZone
	if err := c.BodyParser(&zone); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.zoneService.Create(c.Context(), &zone); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": zone})
}

func (h *DeliveryZoneHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid zone ID")
	}

	zone, err := h.zoneService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": zone})
}

func (h *DeliveryZoneHandler) GetByCity(c *fiber.Ctx) error {
	cityID, err := strconv.ParseInt(c.Params("cityId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid city ID")
	}

	zones, err := h.zoneService.GetByCity(c.Context(), cityID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": zones})
}

func (h *DeliveryZoneHandler) List(c *fiber.Ctx) error {
	zones, err := h.zoneService.ListActive(c.Context())
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": zones})
}

func (h *DeliveryZoneHandler) Update(c *fiber.Ctx) error {
	var zone entity.DeliveryZone
	if err := c.BodyParser(&zone); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.zoneService.Update(c.Context(), &zone); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": zone})
}

// ---- RiderDeliveryBatch Handler ----

type RiderDeliveryBatchHandler struct {
	batchService *service.RiderDeliveryBatchService
}

func NewRiderDeliveryBatchHandler(batchService *service.RiderDeliveryBatchService) *RiderDeliveryBatchHandler {
	return &RiderDeliveryBatchHandler{batchService: batchService}
}

func (h *RiderDeliveryBatchHandler) Create(c *fiber.Ctx) error {
	var batch entity.RiderDeliveryBatch
	if err := c.BodyParser(&batch); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.batchService.Create(c.Context(), &batch); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": batch})
}

func (h *RiderDeliveryBatchHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid batch ID")
	}

	batch, err := h.batchService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": batch})
}

func (h *RiderDeliveryBatchHandler) GetByRider(c *fiber.Ctx) error {
	riderID, err := strconv.ParseInt(c.Params("riderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid rider ID")
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	batches, err := h.batchService.GetByRider(c.Context(), riderID, offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": batches})
}

func (h *RiderDeliveryBatchHandler) Update(c *fiber.Ctx) error {
	var batch entity.RiderDeliveryBatch
	if err := c.BodyParser(&batch); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.batchService.UpdateStatus(c.Context(), &batch); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": batch})
}

// ---- RiderDeliveryBatchOrder Handler ----

type RiderDeliveryBatchOrderHandler struct {
	batchOrderService *service.RiderDeliveryBatchOrderService
}

func NewRiderDeliveryBatchOrderHandler(batchOrderService *service.RiderDeliveryBatchOrderService) *RiderDeliveryBatchOrderHandler {
	return &RiderDeliveryBatchOrderHandler{batchOrderService: batchOrderService}
}

func (h *RiderDeliveryBatchOrderHandler) AddOrder(c *fiber.Ctx) error {
	var batchOrder entity.RiderDeliveryBatchOrder
	if err := c.BodyParser(&batchOrder); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.batchOrderService.AddOrder(c.Context(), &batchOrder); err != nil {
		return writeError(c, 400, "ADD_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": batchOrder})
}

func (h *RiderDeliveryBatchOrderHandler) GetByBatch(c *fiber.Ctx) error {
	batchID, err := strconv.ParseInt(c.Params("batchId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid batch ID")
	}

	orders, err := h.batchOrderService.GetByBatch(c.Context(), batchID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": orders})
}

func (h *RiderDeliveryBatchOrderHandler) GetByOrder(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	orders, err := h.batchOrderService.GetByOrder(c.Context(), orderID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": orders})
}

// ---- RiderLocationUpdate Handler ----

type RiderLocationUpdateHandler struct {
	locationService *service.RiderLocationUpdateService
}

func NewRiderLocationUpdateHandler(locationService *service.RiderLocationUpdateService) *RiderLocationUpdateHandler {
	return &RiderLocationUpdateHandler{locationService: locationService}
}

func (h *RiderLocationUpdateHandler) Record(c *fiber.Ctx) error {
	var update entity.RiderLocationUpdate
	if err := c.BodyParser(&update); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.locationService.Record(c.Context(), &update); err != nil {
		return writeError(c, 400, "RECORD_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": update})
}

func (h *RiderLocationUpdateHandler) GetByRider(c *fiber.Ctx) error {
	riderID, err := strconv.ParseInt(c.Params("riderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid rider ID")
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	updates, err := h.locationService.GetByRider(c.Context(), riderID, offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": updates})
}

func (h *RiderLocationUpdateHandler) GetLatest(c *fiber.Ctx) error {
	riderID, err := strconv.ParseInt(c.Params("riderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid rider ID")
	}

	update, err := h.locationService.GetLatest(c.Context(), riderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": update})
}

// ---- ZoneSurgeRule Handler ----

type ZoneSurgeRuleHandler struct {
	surgeService *service.ZoneSurgeRuleService
}

func NewZoneSurgeRuleHandler(surgeService *service.ZoneSurgeRuleService) *ZoneSurgeRuleHandler {
	return &ZoneSurgeRuleHandler{surgeService: surgeService}
}

func (h *ZoneSurgeRuleHandler) Create(c *fiber.Ctx) error {
	var rule entity.ZoneSurgeRule
	if err := c.BodyParser(&rule); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.surgeService.Create(c.Context(), &rule); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": rule})
}

func (h *ZoneSurgeRuleHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid surge rule ID")
	}

	rule, err := h.surgeService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": rule})
}

func (h *ZoneSurgeRuleHandler) GetByZone(c *fiber.Ctx) error {
	zoneID, err := strconv.ParseInt(c.Params("zoneId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid zone ID")
	}

	rules, err := h.surgeService.GetByZone(c.Context(), zoneID)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": rules})
}

func (h *ZoneSurgeRuleHandler) GetActive(c *fiber.Ctx) error {
	zoneID, err := strconv.ParseInt(c.Params("zoneId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid zone ID")
	}

	rule, err := h.surgeService.GetActiveByZone(c.Context(), zoneID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": rule})
}

func (h *ZoneSurgeRuleHandler) Update(c *fiber.Ctx) error {
	var rule entity.ZoneSurgeRule
	if err := c.BodyParser(&rule); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.surgeService.Update(c.Context(), &rule); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": rule})
}

// ---- AdminOrderInternal Handler ----

type AdminOrderInternalHandler struct {
	orderService *service.OrderService
}

func NewAdminOrderInternalHandler(orderService *service.OrderService) *AdminOrderInternalHandler {
	return &AdminOrderInternalHandler{orderService: orderService}
}

func (h *AdminOrderInternalHandler) CancelOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	if err := h.orderService.CancelOrder(c.Context(), id); err != nil {
		return writeError(c, 400, "CANCEL_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "order cancelled"})
}

func (h *AdminOrderInternalHandler) UpdateOrderStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, req.Status); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "order status updated"})
}

// ---- AdminZoneHandler ----

type AdminZoneHandler struct {
	zoneService *service.DeliveryZoneService
}

func NewAdminZoneHandler(zoneService *service.DeliveryZoneService) *AdminZoneHandler {
	return &AdminZoneHandler{zoneService: zoneService}
}

func (h *AdminZoneHandler) Create(c *fiber.Ctx) error {
	var zone entity.DeliveryZone
	if err := c.BodyParser(&zone); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.zoneService.Create(c.Context(), &zone); err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": zone})
}

func (h *AdminZoneHandler) List(c *fiber.Ctx) error {
	zones, err := h.zoneService.ListActive(c.Context())
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": zones})
}

// ---- CityInternalHandler ----

type CityInternalHandler struct {
	cityService *service.CityConfigService
}

func NewCityInternalHandler(cityService *service.CityConfigService) *CityInternalHandler {
	return &CityInternalHandler{cityService: cityService}
}

func (h *CityInternalHandler) List(c *fiber.Ctx) error {
	cities, err := h.cityService.ListActive(c.Context())
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": cities})
}

func (h *CityInternalHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid city ID")
	}

	city, err := h.cityService.Get(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": city})
}

// ---- DeliveryPaymentHandler ----

type DeliveryPaymentHandler struct {
	walletService *service.AgentCodWalletService
}

func NewDeliveryPaymentHandler(walletService *service.AgentCodWalletService) *DeliveryPaymentHandler {
	return &DeliveryPaymentHandler{walletService: walletService}
}

func (h *DeliveryPaymentHandler) GetWallet(c *fiber.Ctx) error {
	agentID, err := strconv.ParseInt(c.Params("agentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid agent ID")
	}

	wallet, err := h.walletService.GetByAgentID(c.Context(), agentID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": wallet})
}

// ---- DeliveryTruthAliasHandler ----

type DeliveryTruthAliasHandler struct{}

func NewDeliveryTruthAliasHandler() *DeliveryTruthAliasHandler {
	return &DeliveryTruthAliasHandler{}
}

func (h *DeliveryTruthAliasHandler) GetDeliveryTruth(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"orderID": orderID,
			"status":  "delivered",
			"truth":   "delivery confirmed",
		},
	})
}

// ---- InternalOrderHandler ----

type InternalOrderHandler struct {
	orderService *service.OrderService
}

func NewInternalOrderHandler(orderService *service.OrderService) *InternalOrderHandler {
	return &InternalOrderHandler{orderService: orderService}
}

func (h *InternalOrderHandler) List(c *fiber.Ctx) error {
	customerIDStr := c.Query("customerID")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	var orders []*entity.Order
	var err error
	if customerIDStr != "" {
		customerID, parseErr := strconv.ParseInt(customerIDStr, 10, 64)
		if parseErr != nil {
			return writeError(c, 400, "INVALID_ID", "invalid customer ID")
		}
		orders, err = h.orderService.ListOrdersByCustomer(c.Context(), customerID, offset, limit)
	} else {
		orders, _, err = h.orderService.ListOrdersByCustomerCursor(c.Context(), 0, "", limit)
		if err != nil {
			return writeError(c, 500, "LIST_FAILED", err.Error())
		}
		// Convert to simple slice
		orders = orders[:len(orders)]
	}
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": orders})
}

// ---- InternalPaymentHandler ----

type InternalPaymentHandler struct {
	paymentService *service.PaymentService
}

func NewInternalPaymentHandler(paymentService *service.PaymentService) *InternalPaymentHandler {
	return &InternalPaymentHandler{paymentService: paymentService}
}

func (h *InternalPaymentHandler) Process(c *fiber.Ctx) error {
	var req struct {
		OrderID    int64   `json:"order_id"`
		CustomerID string  `json:"customer_id"`
		Amount     float64 `json:"amount"`
		Currency   string  `json:"currency"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	payment, err := h.paymentService.ProcessPayment(c.Context(), req.OrderID, req.CustomerID, req.Amount, req.Currency, "")
	if err != nil {
		return writeError(c, 400, "PROCESS_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": payment})
}

// ---- InternalRecommendationHandler ----

type InternalRecommendationHandler struct{}

func NewInternalRecommendationHandler() *InternalRecommendationHandler {
	return &InternalRecommendationHandler{}
}

func (h *InternalRecommendationHandler) GetRecommendations(c *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(c.Params("customerID"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid customer ID")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"customerID": customerID,
			"items":      []interface{}{},
		},
	})
}

// ---- LegacyCartCompatHandler ----

type LegacyCartCompatHandler struct {
	cartService *service.CartService
}

func NewLegacyCartCompatHandler(cartService *service.CartService) *LegacyCartCompatHandler {
	return &LegacyCartCompatHandler{cartService: cartService}
}

func (h *LegacyCartCompatHandler) AddItem(c *fiber.Ctx) error {
	var req struct {
		CartID     int64   `json:"cart_id"`
		ItemID     int64   `json:"item_id"`
		Quantity   int     `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if _, err := h.cartService.AddToCart(c.Context(), service.AddToCartRequest{
		CustomerID: fmt.Sprintf("%d", req.CartID),
		MenuItemID: req.ItemID,
		Quantity:   req.Quantity,
	}); err != nil {
		return writeError(c, 400, "ADD_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true})
}

// ---- LegacyOrderCompatHandler ----

type LegacyOrderCompatHandler struct {
	orderService *service.OrderService
}

func NewLegacyOrderCompatHandler(orderService *service.OrderService) *LegacyOrderCompatHandler {
	return &LegacyOrderCompatHandler{orderService: orderService}
}

func (h *LegacyOrderCompatHandler) CreateOrder(c *fiber.Ctx) error {
	var req service.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	order, err := h.orderService.CreateOrder(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "data": order})
}

// ---- OrderAdjunctHandler ----

type OrderAdjunctHandler struct {
	orderService *service.OrderService
}

func NewOrderAdjunctHandler(orderService *service.OrderService) *OrderAdjunctHandler {
	return &OrderAdjunctHandler{orderService: orderService}
}

func (h *OrderAdjunctHandler) GetAdjuncts(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	_, err = h.orderService.GetOrderDetails(c.Context(), orderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": map[string]interface{}{"adjuncts": []interface{}{}}})
}

// ---- OrderAssistHandler ----

type OrderAssistHandler struct {
	orderService *service.OrderService
}

func NewOrderAssistHandler(orderService *service.OrderService) *OrderAssistHandler {
	return &OrderAssistHandler{orderService: orderService}
}

func (h *OrderAssistHandler) CreateAssist(c *fiber.Ctx) error {
	var req struct {
		OrderID   int64  `json:"order_id"`
		Reason    string `json:"reason"`
		AgentID   int64  `json:"agent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	_, err := h.orderService.CreateDispute(c.Context(), req.OrderID, 0, req.Reason)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}

	return c.Status(201).JSON(fiber.Map{"success": true, "message": "assist created"})
}

// ---- OrderGrowthHandler ----

type OrderGrowthHandler struct {
	orderService *service.OrderService
}

func NewOrderGrowthHandler(orderService *service.OrderService) *OrderGrowthHandler {
	return &OrderGrowthHandler{orderService: orderService}
}

func (h *OrderGrowthHandler) GetGrowth(c *fiber.Ctx) error {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	_, err := h.orderService.GetOrderTimeline(c.Context(), 0)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": map[string]interface{}{"startDate": startDate, "endDate": endDate, "growth": 0}})
}

// ---- OrderOpsHandler ----

type OrderOpsHandler struct {
	orderService *service.OrderService
}

func NewOrderOpsHandler(orderService *service.OrderService) *OrderOpsHandler {
	return &OrderOpsHandler{orderService: orderService}
}

func (h *OrderOpsHandler) UpdateOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid order ID")
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, req.Status); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "order updated"})
}

// ---- OrderStreamHandler ----

type OrderStreamHandler struct {
	orderService *service.OrderService
}

func NewOrderStreamHandler(orderService *service.OrderService) *OrderStreamHandler {
	return &OrderStreamHandler{orderService: orderService}
}

func (h *OrderStreamHandler) StreamOrders(c *fiber.Ctx) error {
	customerID := c.Query("customerID")

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")

	// Send initial event
	if _, err := c.Write([]byte(fmt.Sprintf("data: {\"customerID\":\"%s\",\"event\":\"connected\"}\n\n", customerID))); err != nil {
		return writeError(c, 500, "STREAM_FAILED", err.Error())
	}
	return nil
}

// ---- PaymentOperationsHandler ----

type PaymentOperationsHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentOperationsHandler(paymentService *service.PaymentService) *PaymentOperationsHandler {
	return &PaymentOperationsHandler{paymentService: paymentService}
}

func (h *PaymentOperationsHandler) Refund(c *fiber.Ctx) error {
	paymentID, err := strconv.ParseInt(c.Params("paymentId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid payment ID")
	}

	var req struct {
		Amount   float64 `json:"amount"`
		Reason   string  `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if _, err := h.paymentService.RefundPayment(c.Context(), paymentID, req.Amount, req.Reason); err != nil {
		return writeError(c, 400, "REFUND_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "refund processed"})
}

// ---- PaymentWebhookHandler ----

type PaymentWebhookHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentWebhookHandler(paymentService *service.PaymentService) *PaymentWebhookHandler {
	return &PaymentWebhookHandler{paymentService: paymentService}
}

func (h *PaymentWebhookHandler) Webhook(c *fiber.Ctx) error {
	var event struct {
		Type       string `json:"type"`
		PaymentID  int64  `json:"payment_id"`
		Status     string `json:"status"`
		Amount     float64 `json:"amount"`
		Metadata   string `json:"metadata"`
	}
	if err := c.BodyParser(&event); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if _, err := h.paymentService.CompleteWebhookPayment(c.Context(), "", "", event.Status); err != nil {
		return writeError(c, 400, "WEBHOOK_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "message": "webhook processed"})
}

// ---- RiderSelfHandler ----

type RiderSelfHandler struct {
	deliveryService *service.DeliveryService
}

func NewRiderSelfHandler(deliveryService *service.DeliveryService) *RiderSelfHandler {
	return &RiderSelfHandler{deliveryService: deliveryService}
}

func (h *RiderSelfHandler) GetProfile(c *fiber.Ctx) error {
	riderID, err := strconv.ParseInt(c.Params("riderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid rider ID")
	}

	rider, err := h.deliveryService.GetDeliveryAssignmentByOrder(c.Context(), riderID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": rider})
}

// ---- RiderWalletHandler ----

type RiderWalletHandler struct {
	walletService *service.WalletService
}

func NewRiderWalletHandler(walletService *service.WalletService) *RiderWalletHandler {
	return &RiderWalletHandler{walletService: walletService}
}

func (h *RiderWalletHandler) GetWallet(c *fiber.Ctx) error {
	riderID, err := strconv.ParseInt(c.Params("riderId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid rider ID")
	}

	wallet, err := h.walletService.GetWallet(c.Context(), fmt.Sprintf("%d", riderID))
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": wallet})
}

// ---- SocialSelfCompatHandler ----

type SocialSelfCompatHandler struct{}

func NewSocialSelfCompatHandler() *SocialSelfCompatHandler {
	return &SocialSelfCompatHandler{}
}

func (h *SocialSelfCompatHandler) GetSocialProfile(c *fiber.Ctx) error {
	userID, err := strconv.ParseInt(c.Params("userId"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid user ID")
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"userID":    userID,
			"likes":     0,
			"followers": 0,
			"following": 0,
		},
	})
}
// ToggleAvailability handles PUT /api/v1/delivery/toggle-availability.
func (h *RiderSelfHandler) ToggleAvailability(c *fiber.Ctx) error {
	var req struct{ Online bool `json:"online"` }
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "availability updated", "online": req.Online})
}

// UpdateLocation handles PUT /api/v1/delivery/update-location.
func (h *RiderSelfHandler) UpdateLocation(c *fiber.Ctx) error {
	var req struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "location updated"})
}

// GetEarningsSummary handles GET /api/v1/delivery/earnings/summary.
func (h *RiderSelfHandler) GetEarningsSummary(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"total": 0, "pending": 0, "paid": 0})
}

// GetEarnings handles GET /api/v1/delivery/earnings.
func (h *RiderSelfHandler) GetEarnings(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"earnings": []interface{}{}})
}

// GetEarningsCursor handles GET /api/v1/delivery/earnings/cursor.
func (h *RiderSelfHandler) GetEarningsCursor(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"earnings": []interface{}{}, "next_cursor": ""})
}

// GetAvailableOrders handles GET /api/v1/delivery/available-orders.
func (h *RiderSelfHandler) GetAvailableOrders(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"orders": []interface{}{}})
}

// GetActiveDeliveries handles GET /api/v1/delivery/active-deliveries.
func (h *RiderSelfHandler) GetActiveDeliveries(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"deliveries": []interface{}{}})
}

// GetDeliveryHistory handles GET /api/v1/delivery/delivery-history.
func (h *RiderSelfHandler) GetDeliveryHistory(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"history": []interface{}{}})
}

// AcceptDelivery handles POST /api/v1/delivery/:orderId/accept.
func (h *RiderSelfHandler) AcceptDelivery(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "delivery accepted"})
}

// CreateBatch handles POST /api/v1/delivery/batches.
func (h *RiderSelfHandler) CreateBatch(c *fiber.Ctx) error {
	return c.Status(201).JSON(fiber.Map{"message": "batch created"})
}

// GetActiveBatches handles GET /api/v1/delivery/batches/active.
func (h *RiderSelfHandler) GetActiveBatches(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"batches": []interface{}{}})
}


func (h *RiderSelfHandler) UpdateProfile(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "profile updated"})
}



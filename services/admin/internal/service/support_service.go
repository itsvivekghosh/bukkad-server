package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"go.uber.org/zap"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

const defaultLateThresholdMinutes = 30

var (
	defaultLateRefundPercent = decimal.NewFromFloat(0.10)
	defaultMaxLateRefund     = decimal.NewFromInt(100)
)

var validDisputeTypes = map[string]struct{}{
	model.DisputeTypeOrderNotReceived: {},
	model.DisputeTypeWrongOrder:       {},
	model.DisputeTypeLateDelivery:     {},
	model.DisputeTypeFoodQuality:      {},
	model.DisputeTypePaymentIssue:     {},
	model.DisputeTypeOther:            {},
}

var validDisputeResolutions = map[string]struct{}{
	model.DisputeResolutionFullRefund:    {},
	model.DisputeResolutionPartialRefund: {},
	model.DisputeResolutionNoRefund:      {},
	model.DisputeResolutionCreditIssued:  {},
	model.DisputeResolutionEscalated:     {},
}

var validTicketStatuses = map[string]struct{}{
	model.TicketStatusOpen:       {},
	model.TicketStatusInProgress: {},
	model.TicketStatusResolved:   {},
	model.TicketStatusClosed:     {},
}

var validTicketPriorities = map[string]struct{}{
	model.TicketPriorityLow:    {},
	model.TicketPriorityMedium: {},
	model.TicketPriorityHigh:   {},
}

// SupportService implements dispute resolution and support ticket workflows.
type SupportService struct {
	disputeRepo          *repository.DisputeRepository
	ticketRepo           *repository.SupportTicketRepository
	auditRepo            *repository.AuditRepository
	orderLookup          OrderLookup
	wallet               WalletCreditor
	logger               *zap.Logger
	lateThresholdMinutes int64
	lateRefundPercent    decimal.Decimal
	maxLateRefund        decimal.Decimal
}

func NewSupportService(
	disputeRepo *repository.DisputeRepository,
	ticketRepo *repository.SupportTicketRepository,
	auditRepo *repository.AuditRepository,
	orderLookup OrderLookup,
	wallet WalletCreditor,
	logger *zap.Logger,
) *SupportService {
	return &SupportService{
		disputeRepo:          disputeRepo,
		ticketRepo:           ticketRepo,
		auditRepo:            auditRepo,
		orderLookup:          orderLookup,
		wallet:               wallet,
		logger:               logger,
		lateThresholdMinutes: defaultLateThresholdMinutes,
		lateRefundPercent:    defaultLateRefundPercent,
		maxLateRefund:        defaultMaxLateRefund,
	}
}

// FileDispute files a new dispute for an order the customer owns.
func (s *SupportService) FileDispute(ctx context.Context, customerID uuid.UUID, orderID string, req model.DisputeRequest) (*model.Dispute, error) {
	disputeType := strings.ToUpper(strings.TrimSpace(req.Type))
	if _, ok := validDisputeTypes[disputeType]; !ok {
		return nil, fmt.Errorf("invalid dispute type: %s", req.Type)
	}

	exists, err := s.disputeRepo.ExistsDisputeByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("a dispute already exists for this order")
	}

	if s.orderLookup == nil {
		return nil, fmt.Errorf("order lookup not configured")
	}
	owner, err := s.orderLookup.GetOrderCustomerID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if owner == nil {
		return nil, fmt.Errorf("order not found: %s", orderID)
	}
	if *owner != customerID {
		return nil, errors.New("order does not belong to this customer")
	}

	now := time.Now().UTC()
	dispute := &model.Dispute{
		ID:               uuid.New(),
		OrderID:          orderID,
		CustomerID:       customerID,
		Type:             disputeType,
		Status:           model.DisputeStatusOpen,
		CustomerEvidence: req.CustomerEvidence,
		RefundAmount:     decimal.Zero,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.disputeRepo.CreateDispute(ctx, dispute); err != nil {
		return nil, err
	}

	s.attemptAutoResolution(ctx, dispute)
	if err := s.disputeRepo.UpdateDispute(ctx, dispute); err != nil {
		return nil, err
	}
	return dispute, nil
}

// GetDispute returns a dispute by id.
func (s *SupportService) GetDispute(ctx context.Context, id uuid.UUID) (*model.Dispute, error) {
	return s.disputeRepo.GetDisputeByID(ctx, id)
}

// ListDisputesForAdmin returns a paginated, newest-first list of disputes.
func (s *SupportService) ListDisputesForAdmin(ctx context.Context, filter model.DisputeFilter) ([]*model.Dispute, int64, error) {
	return s.disputeRepo.ListDisputesForAdmin(ctx, filter)
}

// ListDisputesForCustomer returns a customer's disputes, newest first.
func (s *SupportService) ListDisputesForCustomer(ctx context.Context, customerID uuid.UUID) ([]*model.Dispute, error) {
	return s.disputeRepo.ListDisputesForCustomer(ctx, customerID)
}

// ManualResolve resolves a dispute with an administrator-supplied resolution.
func (s *SupportService) ManualResolve(ctx context.Context, adminID, disputeID uuid.UUID, req model.DisputeResolveRequest) (*model.Dispute, error) {
	dispute, err := s.disputeRepo.GetDisputeByID(ctx, disputeID)
	if err != nil {
		return nil, err
	}
	if dispute == nil {
		return nil, fmt.Errorf("dispute not found")
	}
	if dispute.Status == model.DisputeStatusClosed {
		return nil, errors.New("dispute is already closed")
	}

	resolution := strings.ToUpper(strings.TrimSpace(req.Resolution))
	if _, ok := validDisputeResolutions[resolution]; !ok {
		return nil, fmt.Errorf("invalid resolution: %s", req.Resolution)
	}

	refund, err := s.resolveRefundAmount(ctx, dispute, resolution, req.RefundAmount)
	if err != nil {
		return nil, err
	}
	if refund.IsPositive() {
		if err := s.applyRefund(ctx, dispute, refund); err != nil {
			return nil, err
		}
	}

	now := time.Now().UTC()
	dispute.Resolution = resolution
	dispute.Status = model.DisputeStatusManualResolved
	dispute.ResolutionNotes = req.Notes
	dispute.RefundAmount = refund
	resolvedBy := adminID
	dispute.ResolvedByID = &resolvedBy
	dispute.ResolvedAt = &now
	dispute.UpdatedAt = now

	if err := s.disputeRepo.UpdateDispute(ctx, dispute); err != nil {
		return nil, err
	}

	s.writeAudit(ctx, adminID, model.AuditActionUpdate, "dispute", dispute.ID.String(), nil, map[string]interface{}{
		"resolution":    resolution,
		"refund_amount": refund.String(),
	})
	return dispute, nil
}

// TriggerAutoResolution attempts to auto-resolve every open/under-review dispute
// and returns the number resolved.
func (s *SupportService) TriggerAutoResolution(ctx context.Context) (int, error) {
	open, err := s.disputeRepo.ListOpenDisputes(ctx)
	if err != nil {
		return 0, err
	}
	resolved := 0
	for _, dispute := range open {
		changed := s.attemptAutoResolution(ctx, dispute)
		if err := s.disputeRepo.UpdateDispute(ctx, dispute); err != nil {
			return resolved, err
		}
		if changed {
			resolved++
		}
	}
	return resolved, nil
}

// CreateTicket creates a support ticket for a customer.
func (s *SupportService) CreateTicket(ctx context.Context, customerID uuid.UUID, req model.SupportTicketRequest) (*model.SupportTicket, error) {
	priority, err := s.resolvePriority(req.Priority)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ticket := &model.SupportTicket{
		ID:           uuid.New(),
		TicketNumber: generateTicketNumber(),
		CustomerID:   customerID,
		OrderID:      req.OrderID,
		Category:     req.Category,
		Subject:      req.Subject,
		Description:  req.Description,
		Status:       model.TicketStatusOpen,
		Priority:     priority,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.ticketRepo.CreateSupportTicket(ctx, ticket); err != nil {
		return nil, err
	}
	return ticket, nil
}

// ListCustomerTickets returns a customer's tickets, newest first.
func (s *SupportService) ListCustomerTickets(ctx context.Context, customerID uuid.UUID) ([]*model.SupportTicket, error) {
	return s.ticketRepo.ListSupportTicketsByCustomer(ctx, customerID)
}

// ListAllTickets returns a paginated, newest-first list of all tickets.
func (s *SupportService) ListAllTickets(ctx context.Context, filter model.SupportTicketFilter) ([]*model.SupportTicket, int64, error) {
	return s.ticketRepo.ListSupportTickets(ctx, filter)
}

// AdminUpdateTicketStatus updates a ticket's status and optional notes.
func (s *SupportService) AdminUpdateTicketStatus(ctx context.Context, adminID, ticketID uuid.UUID, status, notes string) (*model.SupportTicket, error) {
	normalized := strings.ToUpper(strings.TrimSpace(status))
	if _, ok := validTicketStatuses[normalized]; !ok {
		return nil, fmt.Errorf("invalid ticket status: %s", status)
	}

	ticket, err := s.ticketRepo.GetSupportTicketByID(ctx, ticketID)
	if err != nil {
		return nil, err
	}
	if ticket == nil {
		return nil, fmt.Errorf("support ticket not found")
	}

	if err := s.ticketRepo.UpdateSupportTicketStatus(ctx, ticketID, normalized, notes); err != nil {
		return nil, err
	}
	ticket.Status = normalized
	if strings.TrimSpace(notes) != "" {
		ticket.ResolutionNotes = notes
	}
	ticket.UpdatedAt = time.Now().UTC()

	s.writeAudit(ctx, adminID, model.AuditActionUpdate, "support_ticket", ticket.ID.String(), nil, map[string]interface{}{
		"status": normalized,
	})
	return ticket, nil
}

// TicketSLAStatus reports whether a ticket has breached its SLA and how much
// time remains (negative once breached).
func (s *SupportService) TicketSLAStatus(ctx context.Context, ticketID uuid.UUID, now time.Time) (breached bool, remaining time.Duration, deadline time.Time, err error) {
	ticket, err := s.ticketRepo.GetSupportTicketByID(ctx, ticketID)
	if err != nil {
		return false, 0, time.Time{}, err
	}
	if ticket == nil {
		return false, 0, time.Time{}, fmt.Errorf("support ticket not found")
	}
	deadline = SLADeadline(ticket.CreatedAt, ticket.Priority)
	breached = IsSLABreached(ticket.CreatedAt, ticket.Priority, now)
	remaining = SLARemaining(ticket.CreatedAt, ticket.Priority, now)
	return breached, remaining, deadline, nil
}

// attemptAutoResolution applies automatic resolution rules to a dispute. It
// returns true only when the dispute transitioned to an auto-resolved status.
func (s *SupportService) attemptAutoResolution(ctx context.Context, dispute *model.Dispute) bool {
	if s.orderLookup == nil {
		return false
	}
	order, err := s.orderLookup.GetOrderDetail(ctx, dispute.OrderID)
	if err != nil || order == nil {
		return false
	}

	// Defense in depth: a refund may only reach the verified order owner.
	if order.CustomerID != nil && *order.CustomerID != dispute.CustomerID {
		s.logWarn("auto-resolution blocked: dispute customer does not own order")
		dispute.Status = model.DisputeStatusUnderReview
		return false
	}

	hasEvidence := strings.TrimSpace(dispute.CustomerEvidence) != ""
	now := time.Now().UTC()

	switch dispute.Type {
	case model.DisputeTypeOrderNotReceived:
		if hasEvidence && order.Status == "DELIVERED" && order.TotalAmount.IsPositive() {
			refund := order.TotalAmount
			if err := s.applyRefund(ctx, dispute, refund); err != nil {
				s.logWarn("auto-resolution refund failed: " + err.Error())
				dispute.Status = model.DisputeStatusUnderReview
				return false
			}
			dispute.Resolution = model.DisputeResolutionFullRefund
			dispute.ResolutionNotes = "Auto-resolved: order not received with customer evidence on delivered order"
			dispute.Status = model.DisputeStatusAutoResolved
			dispute.RefundAmount = refund
			dispute.ResolvedAt = &now
			dispute.UpdatedAt = now
			return true
		}
	case model.DisputeTypeLateDelivery:
		if hasEvidence && order.DeliveredAt != nil && order.EstimatedDeliveryAt != nil {
			lateMinutes := order.DeliveredAt.Sub(*order.EstimatedDeliveryAt).Minutes()
			if lateMinutes > float64(s.lateThresholdMinutes) && order.TotalAmount.IsPositive() {
				refund := s.computeLateRefund(order.TotalAmount)
				if err := s.applyRefund(ctx, dispute, refund); err != nil {
					s.logWarn("auto-resolution refund failed: " + err.Error())
					dispute.Status = model.DisputeStatusUnderReview
					return false
				}
				dispute.Resolution = model.DisputeResolutionPartialRefund
				dispute.ResolutionNotes = "Auto-resolved: late delivery beyond threshold"
				dispute.Status = model.DisputeStatusAutoResolved
				dispute.RefundAmount = refund
				dispute.ResolvedAt = &now
				dispute.UpdatedAt = now
				return true
			}
		}
	}

	dispute.Status = model.DisputeStatusUnderReview
	dispute.UpdatedAt = now
	return false
}

func (s *SupportService) resolveRefundAmount(ctx context.Context, dispute *model.Dispute, resolution string, requested *decimal.Decimal) (decimal.Decimal, error) {
	if s.orderLookup == nil {
		return decimal.Zero, errors.New("order service not configured")
	}
	switch resolution {
	case model.DisputeResolutionFullRefund:
		if requested != nil && requested.IsPositive() {
			return s.clampToOrderTotal(ctx, dispute, *requested)
		}
		order, err := s.orderLookup.GetOrderDetail(ctx, dispute.OrderID)
		if err != nil {
			return decimal.Zero, err
		}
		if order == nil {
			return decimal.Zero, errors.New("full refund requires a positive amount; order total lookup unavailable")
		}
		return order.TotalAmount, nil
	case model.DisputeResolutionPartialRefund:
		if requested != nil && requested.IsPositive() {
			capped := *requested
			if capped.GreaterThan(s.maxLateRefund) {
				capped = s.maxLateRefund
			}
			return s.clampToOrderTotal(ctx, dispute, capped)
		}
		order, err := s.orderLookup.GetOrderDetail(ctx, dispute.OrderID)
		if err != nil {
			return decimal.Zero, err
		}
		if order != nil && order.DeliveredAt != nil && order.EstimatedDeliveryAt != nil {
			lateMinutes := order.DeliveredAt.Sub(*order.EstimatedDeliveryAt).Minutes()
			if lateMinutes > float64(s.lateThresholdMinutes) {
				return s.computeLateRefund(order.TotalAmount), nil
			}
		}
		return decimal.Zero, nil
	default:
		return decimal.Zero, nil
	}
}

// clampToOrderTotal caps a refund at the order's original total.
func (s *SupportService) clampToOrderTotal(ctx context.Context, dispute *model.Dispute, amount decimal.Decimal) (decimal.Decimal, error) {
	if s.orderLookup == nil {
		return decimal.Zero, errors.New("order service not configured")
	}
	order, err := s.orderLookup.GetOrderDetail(ctx, dispute.OrderID)
	if err != nil {
		return decimal.Zero, err
	}
	if order == nil || !order.TotalAmount.IsPositive() {
		return decimal.Zero, errors.New("refund amount cannot be validated against the order total")
	}
	if amount.GreaterThan(order.TotalAmount) {
		return order.TotalAmount, nil
	}
	return amount, nil
}

func (s *SupportService) computeLateRefund(orderTotal decimal.Decimal) decimal.Decimal {
	refund := orderTotal.Mul(s.lateRefundPercent)
	if refund.GreaterThan(s.maxLateRefund) {
		return s.maxLateRefund
	}
	return refund
}

func (s *SupportService) applyRefund(ctx context.Context, dispute *model.Dispute, amount decimal.Decimal) error {
	if !amount.IsPositive() {
		return nil
	}
	if s.wallet == nil {
		return errors.New("wallet service not configured")
	}
	return s.wallet.Credit(ctx, dispute.CustomerID, amount, dispute.OrderID, "dispute-refund")
}

func (s *SupportService) resolvePriority(priority string) (string, error) {
	normalized := strings.ToUpper(strings.TrimSpace(priority))
	if normalized == "" {
		return model.TicketPriorityMedium, nil
	}
	if _, ok := validTicketPriorities[normalized]; !ok {
		return "", fmt.Errorf("invalid ticket priority: %s", priority)
	}
	return normalized, nil
}

func (s *SupportService) writeAudit(ctx context.Context, adminID uuid.UUID, action, entityType, entityID string, oldValues, newValues map[string]interface{}) {
	if s.auditRepo == nil {
		return
	}
	log := &model.AuditLog{
		ID:          uuid.New(),
		AdminUserID: adminID,
		Action:      action,
		EntityType:  entityType,
		EntityID:    entityID,
		OldValues:   MarshalAuditPayload(oldValues),
		NewValues:   MarshalAuditPayload(newValues),
		CreatedAt:   time.Now().UTC(),
	}
	_ = s.auditRepo.CreateAuditLog(ctx, log)
}

func (s *SupportService) logWarn(msg string) {
	if s.logger != nil {
		s.logger.Warn(msg)
	}
}

func generateTicketNumber() string {
	return fmt.Sprintf("TKT-%d", time.Now().UnixMilli())
}

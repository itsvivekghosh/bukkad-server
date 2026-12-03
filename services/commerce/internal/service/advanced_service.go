package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
	"github.com/bhukkad/platform/authz"
)

// ---- Scheduled Order Processing (SCHEDULED -> PLACED) ----

type ScheduledOrderProcessor struct {
	orderRepo       repository.OrderRepository
	eventPublisher  *OrderEventPublisher
	etaService      *OrderEtaService
	transactFunc    func(ctx context.Context, fn func(context.Context) error) error
}

func NewScheduledOrderProcessor(
	orderRepo repository.OrderRepository,
	eventPublisher *OrderEventPublisher,
	etaService *OrderEtaService,
) *ScheduledOrderProcessor {
	return &ScheduledOrderProcessor{
		orderRepo:      orderRepo,
		eventPublisher: eventPublisher,
		etaService:     etaService,
	}
}

const ScheduledBatchSize = 100

func (p *ScheduledOrderProcessor) DispatchDueOrders(ctx context.Context) error {
	totalProcessed := 0
	iterations := 0
	maxIterations := 10

	for iterations < maxIterations {
		batchProcessed := p.dispatchNextBatch(ctx)
		if batchProcessed == 0 {
			break
		}
		totalProcessed += batchProcessed
		time.Sleep(50 * time.Millisecond)
		if batchProcessed < ScheduledBatchSize {
			break
		}
		iterations++
	}

	if totalProcessed > 0 {
		fmt.Printf("Scheduled order dispatch completed | processed=%d\n", totalProcessed)
	}
	return nil
}

func (p *ScheduledOrderProcessor) dispatchNextBatch(ctx context.Context) int {
	now := time.Now()
	due, err := p.orderRepo.FindByStatusAndScheduledAtLessThanEqual(ctx, string(entity.StatusAwaitingPayment), now, 0, ScheduledBatchSize)
	if err != nil {
		fmt.Printf("Failed to fetch due scheduled orders: %v\n", err)
		return 0
	}

	for _, candidate := range due {
		orderID := candidate.ID
		if err := p.dispatchOne(ctx, orderID); err != nil {
			fmt.Printf("Failed to dispatch scheduled order %d: %v\n", orderID, err)
		}
	}
	return len(due)
}

func (p *ScheduledOrderProcessor) dispatchOne(ctx context.Context, orderID int64) error {
	return p.transactFunc(ctx, func(ctx context.Context) error {
		order, err := p.orderRepo.FindByID(ctx, orderID)
		if err != nil || order == nil {
			return nil // idempotent no-op
		}
		if order.Status != string(entity.StatusAwaitingPayment) {
			return nil // already moved on — idempotent no-op
		}
		previous := order.Status
		order.Status = string(entity.StatusPlaced)
		order.ScheduledAt = nil
		if err := p.orderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}
		p.eventPublisher.OrderStatusChanged(ctx, orderID, order.Status)
		fmt.Printf("Scheduled order dispatched | orderId=%d | orderNumber=%s | from=%s\n",
			order.ID, order.OrderNumber, previous)
		return nil
	})
}

// SetTransactionFunc sets the transaction wrapper (wired by main.go).
func (p *ScheduledOrderProcessor) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	p.transactFunc = f
}

// ---- Scheduled Order Validator ----

type ScheduledOrderValidator struct {
	minimumLeadMinutes int
	maxDaysAhead       int
}

func NewScheduledOrderValidator(minimumLeadMinutes, maxDaysAhead int) *ScheduledOrderValidator {
	return &ScheduledOrderValidator{
		minimumLeadMinutes: minimumLeadMinutes,
		maxDaysAhead:       maxDaysAhead,
	}
}

func (v *ScheduledOrderValidator) ValidateScheduledAt(scheduledAt *time.Time) error {
	if scheduledAt == nil {
		return nil
	}
	now := time.Now()
	minTime := now.Add(time.Duration(v.minimumLeadMinutes) * time.Minute)
	maxTime := now.AddDate(0, 0, v.maxDaysAhead)
	if scheduledAt.Before(minTime) {
		return fmt.Errorf("scheduled time must be at least %d minutes from now", v.minimumLeadMinutes)
	}
	if scheduledAt.After(maxTime) {
		return fmt.Errorf("scheduled time cannot be more than %d days ahead", v.maxDaysAhead)
	}
	return nil
}

func (v *ScheduledOrderValidator) IsScheduledOrder(scheduledAt *time.Time) bool {
	return scheduledAt != nil && scheduledAt.After(time.Now())
}

// ---- Subscription Service ----

type SubscriptionService struct {
	planRepo        repository.SubscriptionPlanRepository
	deliveryRepo    repository.SubscriptionDeliveryRepository
	orderRepo       repository.OrderRepository
	orderItemRepo   repository.OrderItemRepository
	subProps        *SubscriptionProperties
	restaurantMenu  func(restaurantID int64) (*MenuSnapshot, error)
	transactFunc    func(ctx context.Context, fn func(context.Context) error) error
}

type SubscriptionProperties struct {
	Enabled bool
}

type SubscriptionPlanRequest struct {
	RestaurantID      int64  `json:"restaurant_id"`
	Title             string `json:"title"`
	Weekday           string `json:"weekday"` // MON..SUN
	DeliveryTime      string `json:"delivery_time"`
	DeliveryAddressID int64  `json:"delivery_address_id"`
	PaymentMethod     string `json:"payment_method"`
	StartDate         string `json:"start_date"`
	Items             []SubscriptionPlanItemRequest `json:"items"`
}

type SubscriptionPlanItemRequest struct {
	MenuItemID int64 `json:"menu_item_id"`
	Quantity   int   `json:"quantity"`
}

type SubscriptionPlanResponse struct {
	ID                int64   `json:"id"`
	UserID            int64   `json:"user_id"`
	RestaurantID      int64   `json:"restaurant_id"`
	Title             string  `json:"title"`
	ItemsJSON         string  `json:"items_json"`
	Weekday           string  `json:"weekday"`
	DeliveryTime      string  `json:"delivery_time"`
	DeliveryAddressID int64   `json:"delivery_address_id"`
	PaymentMethod     string  `json:"payment_method"`
	Status            string  `json:"status"`
	StartDate         string  `json:"start_date"`
	NextDeliveryDate  *string `json:"next_delivery_date,omitempty"`
}

func NewSubscriptionService(
	planRepo repository.SubscriptionPlanRepository,
	deliveryRepo repository.SubscriptionDeliveryRepository,
	orderRepo repository.OrderRepository,
	orderItemRepo repository.OrderItemRepository,
	subProps *SubscriptionProperties,
) *SubscriptionService {
	return &SubscriptionService{
		planRepo:      planRepo,
		deliveryRepo:  deliveryRepo,
		orderRepo:     orderRepo,
		orderItemRepo: orderItemRepo,
		subProps:      subProps,
	}
}

func (s *SubscriptionService) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	s.transactFunc = f
}

func (s *SubscriptionService) SetMenuResolver(f func(restaurantID int64) (*MenuSnapshot, error)) {
	s.restaurantMenu = f
}

func (s *SubscriptionService) CreatePlan(ctx context.Context, userID int64, req SubscriptionPlanRequest) (*SubscriptionPlanResponse, error) {
	weekday := req.Weekday
	if !isValidWeekday(weekday) {
		return nil, errors.New("invalid weekday")
	}
	if req.DeliveryTime == "" {
		return nil, errors.New("delivery time is required")
	}
	itemsJSON, err := json.Marshal(req.Items)
	if err != nil {
		return nil, errors.New("failed to serialize subscription items")
	}
	plan := &entity.SubscriptionPlan{
		UserID:            userID,
		RestaurantID:      req.RestaurantID,
		Title:             req.Title,
		ItemsJSON:         string(itemsJSON),
		Weekday:           weekday,
		DeliveryTime:      req.DeliveryTime,
		DeliveryAddressID: req.DeliveryAddressID,
		PaymentMethod:     normalizePaymentMethod(req.PaymentMethod),
		Status:            entity.SubscriptionPlanStatusActive,
		StartDate:         req.StartDate,
		CreatedAt:         time.Now(),
	}
	nextDate := computeNextDeliveryDate(weekday, req.StartDate)
	plan.NextDeliveryDate = &nextDate

	if err := s.planRepo.Create(ctx, plan); err != nil {
		return nil, fmt.Errorf("failed to create subscription plan: %w", err)
	}
	fmt.Printf("Subscription plan created | planId=%d | userId=%d | restaurantId=%d | weekday=%s | nextDelivery=%s\n",
		plan.ID, userID, plan.RestaurantID, weekday, nextDate)
	return planResponse(plan), nil
}

func (s *SubscriptionService) PausePlan(ctx context.Context, planID, userID int64) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	if plan.Status == entity.SubscriptionPlanStatusCancelled {
		return nil, errors.New("subscription plan is already cancelled")
	}
	if plan.Status == entity.SubscriptionPlanStatusActive {
		plan.Status = entity.SubscriptionPlanStatusPaused
		if err := s.planRepo.Update(ctx, plan); err != nil {
			return nil, err
		}
		fmt.Printf("Subscription plan paused | planId=%d\n", planID)
	}
	return planResponse(plan), nil
}

func (s *SubscriptionService) ResumePlan(ctx context.Context, planID, userID int64) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	if plan.Status == entity.SubscriptionPlanStatusCancelled {
		return nil, errors.New("subscription plan is already cancelled")
	}
	if plan.Status == entity.SubscriptionPlanStatusPaused {
		plan.Status = entity.SubscriptionPlanStatusActive
		if plan.NextDeliveryDate == nil {
			next := computeNextDeliveryDate(plan.Weekday, plan.StartDate)
			plan.NextDeliveryDate = &next
		}
		if err := s.planRepo.Update(ctx, plan); err != nil {
			return nil, err
		}
		fmt.Printf("Subscription plan resumed | planId=%d\n", planID)
	}
	return planResponse(plan), nil
}

func (s *SubscriptionService) CancelPlan(ctx context.Context, planID, userID int64) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	if plan.Status != entity.SubscriptionPlanStatusCancelled {
		plan.Status = entity.SubscriptionPlanStatusCancelled
		plan.NextDeliveryDate = nil
		if err := s.planRepo.Update(ctx, plan); err != nil {
			return nil, err
		}
		fmt.Printf("Subscription plan cancelled | planId=%d\n", planID)
	}
	return planResponse(plan), nil
}

func (s *SubscriptionService) SkipNextDelivery(ctx context.Context, planID, userID int64) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	if plan.Status != entity.SubscriptionPlanStatusActive {
		return nil, errors.New("only active subscription plans can be skipped")
	}
	dueDate := plan.NextDeliveryDate
	if dueDate == nil {
		return nil, errors.New("subscription plan has no upcoming delivery")
	}

	delivery, err := s.deliveryRepo.FindByPlanIDAndScheduledDate(ctx, planID, *dueDate)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if delivery == nil {
		delivery = &entity.SubscriptionDelivery{
			PlanID:        planID,
			ScheduledDate: *dueDate,
			Status:        entity.SubscriptionDeliveryStatusSkipped,
		}
		if err := s.deliveryRepo.Create(ctx, delivery); err != nil {
			return nil, err
		}
	} else {
		delivery.Status = entity.SubscriptionDeliveryStatusSkipped
		if err := s.deliveryRepo.Update(ctx, delivery); err != nil {
			return nil, err
		}
	}

	next := dueDatePlusDays(*dueDate, 7)
	plan.NextDeliveryDate = &next
	if err := s.planRepo.Update(ctx, plan); err != nil {
		return nil, err
	}
	fmt.Printf("Subscription delivery skipped | planId=%d | date=%s\n", planID, *dueDate)
	return planResponse(plan), nil
}

func (s *SubscriptionService) ListPlans(ctx context.Context, userID int64) ([]*SubscriptionPlanResponse, error) {
	plans, err := s.planRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	responses := make([]*SubscriptionPlanResponse, len(plans))
	for i, p := range plans {
		responses[i] = planResponse(p)
	}
	return responses, nil
}

// GetPlan returns a subscription plan by ID.
func (s *SubscriptionService) GetPlan(ctx context.Context, planID, userID int64) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	return planResponse(plan), nil
}

// GetPlanHistory returns the history of a subscription plan.
func (s *SubscriptionService) GetPlanHistory(ctx context.Context, planID, userID int64) ([]*entity.SubscriptionDelivery, error) {
	_, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	return s.deliveryRepo.FindByPlanID(ctx, planID)
}

// ChangePlanMenu changes the items for a subscription plan.
func (s *SubscriptionService) ChangePlanMenu(ctx context.Context, planID, userID int64, itemsJSON string) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	plan.ItemsJSON = itemsJSON
	if err := s.planRepo.Update(ctx, plan); err != nil {
		return nil, err
	}
	return planResponse(plan), nil
}

// ChangePlanAddress changes the delivery address for a subscription plan.
func (s *SubscriptionService) ChangePlanAddress(ctx context.Context, planID, userID, addressID int64) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	plan.DeliveryAddressID = addressID
	if err := s.planRepo.Update(ctx, plan); err != nil {
		return nil, err
	}
	return planResponse(plan), nil
}

// ChangePlanSchedule changes the schedule for a subscription plan.
func (s *SubscriptionService) ChangePlanSchedule(ctx context.Context, planID, userID int64, weekday, startDate, deliveryTime string) (*SubscriptionPlanResponse, error) {
	plan, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	if weekday != "" {
		plan.Weekday = weekday
	}
	if startDate != "" {
		_, err := time.Parse("2006-01-02", startDate)
		if err != nil {
			return nil, errors.New("invalid start date format, use YYYY-MM-DD")
		}
		plan.StartDate = startDate
	}
	if err := s.planRepo.Update(ctx, plan); err != nil {
		return nil, err
	}
	return planResponse(plan), nil
}

// GetUpcomingDeliveries returns upcoming deliveries for a subscription plan.
func (s *SubscriptionService) GetUpcomingDeliveries(ctx context.Context, planID, userID int64) ([]*entity.SubscriptionDelivery, error) {
	_, err := s.getOwnedPlan(ctx, planID, userID)
	if err != nil {
		return nil, err
	}
	return s.deliveryRepo.FindUpcomingByPlanID(ctx, planID)
}

// MaterializeDue materializes due subscription plans.
func (s *SubscriptionService) MaterializeDue(ctx context.Context) (int, error) {
	if !s.subProps.Enabled {
		return 0, nil
	}
	today := time.Now().Format("2006-01-02")
	duePlans, err := s.planRepo.FindActivePlansDueOnOrBefore(ctx, today)
	if err != nil {
		return 0, err
	}
	if len(duePlans) == 0 {
		return 0, nil
	}
	fmt.Printf("Materializing %d due subscription plans\n", len(duePlans))

	processed := 0
	for _, plan := range duePlans {
		var snapshot *MenuSnapshot
		if s.restaurantMenu != nil {
			snapshot, err = s.restaurantMenu(plan.RestaurantID)
			if err != nil {
				fmt.Printf("Failed to fetch menu for subscription plan %d: %v\n", plan.ID, err)
				continue
			}
		}
		placed, err := s.materializePlan(ctx, plan.ID, snapshot)
		if err != nil {
			fmt.Printf("Failed to materialize subscription plan %d: %v\n", plan.ID, err)
			continue
		}
		if placed {
			processed++
		}
	}
	return processed, nil
}

func (s *SubscriptionService) materializePlan(ctx context.Context, planID int64, snapshot *MenuSnapshot) (bool, error) {
	var placed bool
	err := s.transactFunc(ctx, func(ctx context.Context) error {
		plan, err := s.planRepo.FindByID(ctx, planID)
		if err != nil {
			return errors.New("subscription plan not found")
		}
		if plan.Status != entity.SubscriptionPlanStatusActive {
			return nil
		}
		dueDate := plan.NextDeliveryDate
		if dueDate == nil {
			return nil
		}

		delivery, err := s.deliveryRepo.FindByPlanIDAndScheduledDate(ctx, planID, *dueDate)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if delivery == nil {
			delivery = &entity.SubscriptionDelivery{
				PlanID:        planID,
				ScheduledDate: *dueDate,
				Status:        entity.SubscriptionDeliveryStatusPending,
			}
			if err := s.deliveryRepo.Create(ctx, delivery); err != nil {
				return err
			}
		}

		if delivery.Status == entity.SubscriptionDeliveryStatusSkipped ||
			delivery.Status == entity.SubscriptionDeliveryStatusPlaced {
			s.advancePlan(ctx, plan)
			return nil
		}

		order, err := s.buildOrder(ctx, plan, *dueDate, snapshot)
		if err != nil {
			delivery.Status = entity.SubscriptionDeliveryStatusFailed
			s.deliveryRepo.Update(ctx, delivery)
			s.advancePlan(ctx, plan)
			return fmt.Errorf("subscription materialization failed: %w", err)
		}
		delivery.Status = entity.SubscriptionDeliveryStatusPlaced
		delivery.OrderID = &order.ID
		s.deliveryRepo.Update(ctx, delivery)
		s.advancePlan(ctx, plan)
		fmt.Printf("Subscription delivery materialized | planId=%d | date=%s | orderId=%d\n",
			planID, *dueDate, order.ID)
		placed = true
		return nil
	})
	return placed, err
}

func (s *SubscriptionService) buildOrder(ctx context.Context, plan *entity.SubscriptionPlan, dueDate string, snapshot *MenuSnapshot) (*entity.Order, error) {
	snapshots, err := parseItems(plan.ItemsJSON)
	if err != nil {
		return nil, err
	}

	var matchedItems []MenuItemDto
	if snapshot != nil {
		menuItemIDs := make([]int64, len(snapshots))
		for i, snap := range snapshots {
			menuItemIDs[i] = snap.MenuItemID
		}
		for _, item := range snapshot.Items {
			for _, id := range menuItemIDs {
				if item.ID == id {
					matchedItems = append(matchedItems, item)
					break
				}
			}
		}
	}

	orderItems := make([]entity.OrderItem, 0, len(snapshots))
	subtotal := 0.0
	for _, snap := range snapshots {
		var menuItem *MenuItemDto
		for i := range matchedItems {
			if matchedItems[i].ID == snap.MenuItemID {
				menuItem = &matchedItems[i]
				break
			}
		}
		if menuItem == nil {
			return nil, fmt.Errorf("menu item not found: %d", snap.MenuItemID)
		}
		itemPrice := menuItem.Price
		subtotal += priceCalculatorSubtotal(itemPrice, snap.Quantity)
		orderItems = append(orderItems, entity.OrderItem{
			OrderID:    0, // set after order save
			MenuItemID: menuItem.ID,
			ItemName:   menuItem.Name,
			UnitPrice:  itemPrice,
			Quantity:   snap.Quantity,
		})
	}

	deliveryFee := 25.0 // Constants.DEFAULT_DELIVERY_FEE
	taxAmount := priceCalculatorTax(subtotal)
	total := roundToTwoDecimals(subtotal + deliveryFee + taxAmount)

	scheduledAt, _ := time.Parse("2006-01-02 15:04:05", dueDate+" "+plan.DeliveryTime)
	etaAt := scheduledAt.Add(30 * time.Minute) // Constants.DEFAULT_DELIVERY_TIME = 30

	order := &entity.Order{
		CustomerID:     plan.UserID,
		RestaurantID:   plan.RestaurantID,
		Status:         string(entity.StatusScheduled),
		TotalAmount:    total,
		Currency:       "INR",
		ScheduledAt:    &scheduledAt,
		SpecialInstructions: func() string {
			if plan.Title != "" {
				return "Subscription: " + plan.Title
			}
			return "Weekly subscription delivery"
		}(),
		Subtotal:        roundToTwoDecimals(subtotal),
		DeliveryFee:     roundToTwoDecimals(deliveryFee),
		TaxAmount:       roundToTwoDecimals(taxAmount),
		DiscountAmount:  0.0,
		EstimatedDeliveryTime: 30,
		EstimatedDeliveryAt:   &etaAt,
		DeliveryAddressID: &plan.DeliveryAddressID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, err
	}
	for i := range orderItems {
		orderItems[i].OrderID = order.ID
		if err := s.orderItemRepo.Create(ctx, &orderItems[i]); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func (s *SubscriptionService) advancePlan(ctx context.Context, plan *entity.SubscriptionPlan) {
	next := dueDatePlusDays(*plan.NextDeliveryDate, 7)
	plan.NextDeliveryDate = &next
	s.planRepo.Update(ctx, plan)
}

func (s *SubscriptionService) getOwnedPlan(ctx context.Context, planID, userID int64) (*entity.SubscriptionPlan, error) {
	plan, err := s.planRepo.FindByIDAndUserID(ctx, planID, userID)
	if err != nil {
		return nil, errors.New("subscription plan not found")
	}
	return plan, nil
}

func computeNextDeliveryDate(weekday, startDate string) string {
	date, _ := time.Parse("2006-01-02", startDate)
	target := toDayOfWeek(weekday) // "Monday", "Tuesday", etc.
	for date.Weekday().String() != target {
		date = date.AddDate(0, 0, 1)
	}
	today := time.Now().Format("2006-01-02")
	todayTime, _ := time.Parse("2006-01-02", today)
	for date.Before(todayTime) {
		date = date.AddDate(0, 0, 7)
	}
	return date.Format("2006-01-02")
}

func toDayOfWeek(weekday string) string {
	switch strings.ToUpper(weekday) {
	case "MON": return "Monday"
	case "TUE": return "Tuesday"
	case "WED": return "Wednesday"
	case "THU": return "Thursday"
	case "FRI": return "Friday"
	case "SAT": return "Saturday"
	case "SUN": return "Sunday"
	default: return "Monday"
	}
}

func isValidWeekday(weekday string) bool {
	switch strings.ToUpper(weekday) {
	case "MON", "TUE", "WED", "THU", "FRI", "SAT", "SUN":
		return true
	}
	return false
}

func parseItems(itemsJSON string) ([]SubscriptionPlanItemRequest, error) {
	if strings.TrimSpace(itemsJSON) == "" {
		return nil, errors.New("subscription plan has no items")
	}
	var items []SubscriptionPlanItemRequest
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil {
		return nil, errors.New("failed to parse subscription items")
	}
	return items, nil
}

func normalizePaymentMethod(paymentMethod string) string {
	if strings.TrimSpace(paymentMethod) == "" {
		panic("payment method is required")
	}
	normalized := strings.ToUpper(strings.TrimSpace(paymentMethod))
	if normalized == "COD" {
		return "CASH_ON_DELIVERY"
	}
	return normalized
}

func planResponse(p *entity.SubscriptionPlan) *SubscriptionPlanResponse {
	return &SubscriptionPlanResponse{
		ID:                p.ID,
		UserID:            p.UserID,
		RestaurantID:      p.RestaurantID,
		Title:             p.Title,
		ItemsJSON:         p.ItemsJSON,
		Weekday:           p.Weekday,
		DeliveryTime:      p.DeliveryTime,
		DeliveryAddressID: p.DeliveryAddressID,
		PaymentMethod:     p.PaymentMethod,
		Status:            p.Status,
		StartDate:         p.StartDate,
		NextDeliveryDate:  p.NextDeliveryDate,
	}
}

func dueDatePlusDays(date string, days int) string {
	t, _ := time.Parse("2006-01-02", date)
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// ---- Gift Card Service ----

type GiftCardService struct {
	cardRepo repository.GiftCardRepository
}

func NewGiftCardService(cardRepo repository.GiftCardRepository) *GiftCardService {
	return &GiftCardService{cardRepo: cardRepo}
}

type GiftCardRequest struct {
	Code           string  `json:"code"`
	Amount         float64 `json:"amount"`
	PurchasedBy    *int64  `json:"purchased_by,omitempty"`
	RecipientEmail string  `json:"recipient_email,omitempty"`
	RecipientName  string  `json:"recipient_name,omitempty"`
	Message        string  `json:"message,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`
}

type GiftCardResponse struct {
	ID           int64     `json:"id"`
	Code         string    `json:"code"`
	Amount       float64   `json:"amount"`
	Balance      float64   `json:"balance"`
	Status       string    `json:"status"`
	PurchasedBy  *int64    `json:"purchased_by,omitempty"`
	RecipientEmail string   `json:"recipient_email,omitempty"`
	RecipientName  string    `json:"recipient_name,omitempty"`
	Message      string    `json:"message,omitempty"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
}

func (s *GiftCardService) CreateGiftCard(ctx context.Context, req GiftCardRequest) (*GiftCardResponse, error) {
	if req.Code == "" {
		return nil, errors.New("gift card code is required")
	}
	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	card := &entity.GiftCard{
		Code:          req.Code,
		Amount:        req.Amount,
		Balance:       req.Amount,
		Status:        entity.GiftCardStatusActive,
		PurchasedBy:   req.PurchasedBy,
		RecipientEmail: req.RecipientEmail,
		RecipientName:  req.RecipientName,
		Message:       req.Message,
		ExpiresAt:     req.ExpiresAt,
		CreatedAt:     time.Now(),
	}
	if err := s.cardRepo.Create(ctx, card); err != nil {
		return nil, fmt.Errorf("failed to create gift card: %w", err)
	}
	return giftCardResponse(card), nil
}

func (s *GiftCardService) RedeemGiftCard(ctx context.Context, code string, amount float64) (*GiftCardResponse, error) {
	card, err := s.cardRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, errors.New("gift card not found")
	}
	if card.Status != entity.GiftCardStatusActive {
		return nil, errors.New("gift card is not active")
	}
	if card.Balance < amount {
		return nil, errors.New("insufficient gift card balance")
	}
	if card.ExpiresAt != nil && card.ExpiresAt.Before(time.Now()) {
		card.Status = entity.GiftCardStatusExpired
		s.cardRepo.Update(ctx, card)
		return nil, errors.New("gift card has expired")
	}
	card.Balance -= amount
	if card.Balance <= 0 {
		card.Status = entity.GiftCardStatusExhausted
	} else {
		card.Status = entity.GiftCardStatusRedeemed
	}
	if err := s.cardRepo.Update(ctx, card); err != nil {
		return nil, err
	}
	return giftCardResponse(card), nil
}

// GetGiftCard returns a gift card by ID.
func (s *GiftCardService) GetGiftCard(ctx context.Context, id int64) (*GiftCardResponse, error) {
	card, err := s.cardRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("gift card not found")
	}
	return giftCardResponse(card), nil
}

// ListGiftCardsByPurchaser returns gift cards purchased by a user.
func (s *GiftCardService) ListGiftCardsByPurchaser(ctx context.Context, purchasedBy int64, offset, limit int) ([]*GiftCardResponse, error) {
	cards, err := s.cardRepo.FindByPurchasedBy(ctx, purchasedBy, offset, limit)
	if err != nil {
		return nil, err
	}
	out := make([]*GiftCardResponse, len(cards))
	for i, c := range cards {
		out[i] = giftCardResponse(c)
	}
	return out, nil
}

func giftCardResponse(c *entity.GiftCard) *GiftCardResponse {
	return &GiftCardResponse{
		ID:           c.ID,
		Code:         c.Code,
		Amount:       c.Amount,
		Balance:      c.Balance,
		Status:       c.Status,
		PurchasedBy:  c.PurchasedBy,
		RecipientEmail: c.RecipientEmail,
		RecipientName:  c.RecipientName,
		Message:      c.Message,
		ExpiresAt:    c.ExpiresAt,
	}
}

// ---- Group Order Service ----

type GroupOrderService struct {
	groupOrderRepo repository.GroupOrderRepository
	mu             sync.Mutex
	members        map[int64][]int64
}

func NewGroupOrderService(groupOrderRepo repository.GroupOrderRepository) *GroupOrderService {
	return &GroupOrderService{groupOrderRepo: groupOrderRepo, members: make(map[int64][]int64)}
}

type CreateGroupOrderRequest struct {
	HostUserID    int64  `json:"host_user_id"`
	Title         string `json:"title,omitempty"`
	RestaurantID  int64  `json:"restaurant_id"`
}

type GroupOrderResponse struct {
	ID          int64     `json:"id"`
	HostUserID  int64     `json:"host_user_id"`
	Title       string    `json:"title,omitempty"`
	Status      string    `json:"status"`
	RestaurantID int64    `json:"restaurant_id"`
	PlacedAt    *time.Time `json:"placed_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *GroupOrderService) CreateGroupOrder(ctx context.Context, req CreateGroupOrderRequest) (*GroupOrderResponse, error) {
	if req.HostUserID <= 0 {
		return nil, errors.New("host user ID is required")
	}
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}
	order := &entity.GroupOrder{
		HostUserID:   req.HostUserID,
		Title:        req.Title,
		Status:       entity.GroupOrderStatusOpen,
		RestaurantID: req.RestaurantID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.groupOrderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create group order: %w", err)
	}
	return groupOrderResponse(order), nil
}

func (s *GroupOrderService) PlaceGroupOrder(ctx context.Context, orderID int64) (*GroupOrderResponse, error) {
	order, err := s.groupOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, errors.New("group order not found")
	}
	if order.Status != entity.GroupOrderStatusOpen {
		return nil, errors.New("group order is not open")
	}
	now := time.Now()
	order.PlacedAt = &now
	order.Status = entity.GroupOrderStatusPlaced
	order.UpdatedAt = now
	if err := s.groupOrderRepo.Update(ctx, order); err != nil {
		return nil, err
	}
	return groupOrderResponse(order), nil
}

// GetGroupOrder returns a group order by ID.
func (s *GroupOrderService) GetGroupOrder(ctx context.Context, id int64) (*GroupOrderResponse, error) {
	order, err := s.groupOrderRepo.FindByID(ctx, id)
	if err != nil {
		return nil, errors.New("group order not found")
	}
	return groupOrderResponse(order), nil
}

// JoinGroupOrder adds a participant to a group order.
func (s *GroupOrderService) JoinGroupOrder(ctx context.Context, orderID int64, userID int64) error {
	order, err := s.groupOrderRepo.FindByID(ctx, orderID)
	if err != nil {
		return errors.New("group order not found")
	}
	if order.Status != entity.GroupOrderStatusOpen {
		return errors.New("group order is not open")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, m := range s.members[orderID] {
		if m == userID {
			return nil // already a member
		}
	}
	s.members[orderID] = append(s.members[orderID], userID)
	return nil
}

// GetGroupOrderMembers returns the member user IDs for a group order.
func (s *GroupOrderService) GetGroupOrderMembers(ctx context.Context, orderID int64) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]int64, len(s.members[orderID]))
	copy(out, s.members[orderID])
	return out
}

func groupOrderResponse(o *entity.GroupOrder) *GroupOrderResponse {
	return &GroupOrderResponse{
		ID:          o.ID,
		HostUserID:  o.HostUserID,
		Title:       o.Title,
		Status:      o.Status,
		RestaurantID: o.RestaurantID,
		PlacedAt:    o.PlacedAt,
		CreatedAt:   o.CreatedAt,
	}
}

// ---- Dunning Service ----

type DunningService struct {
	dunningRepo repository.DunningRunRepository
}

func NewDunningService(dunningRepo repository.DunningRunRepository) *DunningService {
	return &DunningService{dunningRepo: dunningRepo}
}

type ScheduleRetryRequest struct {
	PaymentID    int64     `json:"payment_id"`
	Attempt      int       `json:"attempt"`
	ScheduledAt  time.Time `json:"scheduled_at"`
}

func (s *DunningService) ScheduleRetry(ctx context.Context, req ScheduleRetryRequest) (*entity.DunningRun, error) {
	run := &entity.DunningRun{
		PaymentID:   req.PaymentID,
		Attempt:     req.Attempt,
		Status:      entity.DunningRunStatusScheduled,
		ScheduledAt: req.ScheduledAt,
		CreatedAt:   time.Now(),
	}
	if err := s.dunningRepo.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to schedule dunning retry: %w", err)
	}
	return run, nil
}

func (s *DunningService) Pending(ctx context.Context) ([]*entity.DunningRun, error) {
	return s.dunningRepo.FindByStatus(ctx, entity.DunningRunStatusScheduled)
}

// GetByID returns a dunning run by ID.
func (s *DunningService) GetByID(ctx context.Context, id int64) (*entity.DunningRun, error) {
	return s.dunningRepo.FindByID(ctx, id)
}

// GetByPaymentID returns all dunning runs for a payment.
func (s *DunningService) GetByPaymentID(ctx context.Context, paymentID int64) ([]*entity.DunningRun, error) {
	return s.dunningRepo.FindByPaymentID(ctx, paymentID)
}

// Cancel cancels a scheduled dunning run.
func (s *DunningService) Cancel(ctx context.Context, id int64) error {
	run, err := s.dunningRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if run.Status != entity.DunningRunStatusScheduled {
		return errors.New("can only cancel scheduled runs")
	}
	run.Status = "CANCELLED"
	return s.dunningRepo.Update(ctx, run)
}

// Retry triggers an immediate retry for a failed dunning run.
func (s *DunningService) Retry(ctx context.Context, id int64) (*entity.DunningRun, error) {
	run, err := s.dunningRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if run.Status == entity.DunningRunStatusScheduled {
		return nil, errors.New("run is already scheduled")
	}
	run.Status = entity.DunningRunStatusScheduled
	run.Attempt++
	run.ScheduledAt = time.Now()
	if err := s.dunningRepo.Update(ctx, run); err != nil {
		return nil, err
	}
	return run, nil
}

// GetScheduledBefore returns all scheduled runs before a given time.
func (s *DunningService) GetScheduledBefore(ctx context.Context, before time.Time) ([]*entity.DunningRun, error) {
	return s.dunningRepo.FindByStatusAndScheduledBefore(ctx, entity.DunningRunStatusScheduled, time.Now())
}

// ProcessDue processes all dunning runs that are due.
func (s *DunningService) ProcessDue(ctx context.Context) (int, error) {
	runs, err := s.dunningRepo.FindByStatusAndScheduledBefore(ctx, entity.DunningRunStatusScheduled, time.Now())
	if err != nil {
		return 0, err
	}
	processed := 0
	for _, run := range runs {
		// In a real implementation, this would trigger the actual payment retry
		run.Status = "PROCESSING"
		if err := s.dunningRepo.Update(ctx, run); err != nil {
			continue
		}
		processed++
	}
	return len(runs), nil
}

// ---- Settlement Service ----

type SettlementService struct {
	runRepo           repository.SettlementRunRepository
	settlementRepo    repository.RestaurantSettlementRepository
	commissionService *entity.CommissionTierService
}

func NewSettlementService(
	runRepo repository.SettlementRunRepository,
	settlementRepo repository.RestaurantSettlementRepository,
) *SettlementService {
	return &SettlementService{
		runRepo:           runRepo,
		settlementRepo:    settlementRepo,
		commissionService: entity.NewCommissionTierService(),
	}
}

type RunSettlementRequest struct {
	RunDate    string   `json:"run_date"`
	RestaurantID int64   `json:"restaurant_id"`
	OrderCount int      `json:"order_count"`
	GrossAmount float64 `json:"gross_amount"`
}

type SettlementResult struct {
	Run        *entity.SettlementRun     `json:"run"`
	Settlement *entity.RestaurantSettlement `json:"settlement"`
}

func (s *SettlementService) Run(ctx context.Context, req RunSettlementRequest) (*SettlementResult, error) {
	if req.OrderCount < 0 || req.GrossAmount < 0 {
		return nil, errors.New("invalid settlement inputs")
	}
	run := &entity.SettlementRun{
		RunDate:   req.RunDate,
		Status:    "RUNNING",
		TotalAmount: 0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.runRepo.Create(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to create settlement run: %w", err)
	}

	commissionPct := s.commissionService.CommissionFor(req.OrderCount)
	commission := roundToTwoDecimals(req.GrossAmount * commissionPct / 100.0)
	settlement := &entity.RestaurantSettlement{
		SettlementRunID: run.ID,
		RestaurantID:    req.RestaurantID,
		OrderCount:      req.OrderCount,
		GrossAmount:     req.GrossAmount,
		Commission:      commission,
		NetAmount:       roundToTwoDecimals(req.GrossAmount - commission),
		Status:          "PENDING",
	}
	if err := s.settlementRepo.Create(ctx, settlement); err != nil {
		return nil, fmt.Errorf("failed to create restaurant settlement: %w", err)
	}

	run.TotalAmount = settlement.NetAmount
	run.Status = "COMPLETED"
	run.UpdatedAt = time.Now()
	if err := s.runRepo.Update(ctx, run); err != nil {
		return nil, fmt.Errorf("failed to update settlement run: %w", err)
	}

	return &SettlementResult{Run: run, Settlement: settlement}, nil
}

// GetRun returns a settlement run by ID.
func (s *SettlementService) GetRun(ctx context.Context, id int64) (*entity.SettlementRun, error) {
	return s.runRepo.FindByID(ctx, id)
}

// ListRuns returns settlement runs within a date range.
func (s *SettlementService) ListRuns(ctx context.Context, from, to string) ([]*entity.SettlementRun, error) {
	return s.runRepo.FindByDateRange(ctx, from, to)
}

// ListRunsByStatus returns settlement runs by status.
func (s *SettlementService) ListRunsByStatus(ctx context.Context, status string) ([]*entity.SettlementRun, error) {
	return s.runRepo.FindByStatus(ctx, status)
}

// CancelRun cancels a settlement run.
func (s *SettlementService) CancelRun(ctx context.Context, id int64) error {
	run, err := s.runRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if run.Status != "RUNNING" && run.Status != "PENDING" {
		return errors.New("can only cancel running or pending runs")
	}
	run.Status = "CANCELLED"
	return s.runRepo.Update(ctx, run)
}

// GetSettlement returns a restaurant settlement by ID.
func (s *SettlementService) GetSettlement(ctx context.Context, id int64) (*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByID(ctx, id)
}

// ListSettlementsByRun returns all settlements for a settlement run.
func (s *SettlementService) ListSettlementsByRun(ctx context.Context, runID int64) ([]*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByRunID(ctx, runID)
}

// ListSettlementsByRestaurant returns settlements for a restaurant.
func (s *SettlementService) ListSettlementsByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

// ListSettlementsByDateRange returns settlements within a date range.
func (s *SettlementService) ListSettlementsByDateRange(ctx context.Context, from, to string) ([]*entity.RestaurantSettlement, error) {
	return s.settlementRepo.FindByDateRange(ctx, from, to)
}

// UpdateSettlementStatus updates the status of a restaurant settlement.
func (s *SettlementService) UpdateSettlementStatus(ctx context.Context, id int64, status string) error {
	settlement, err := s.settlementRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	settlement.Status = status
	return s.settlementRepo.Update(ctx, settlement)
}

// GetSettlementSummary returns a summary of settlements for a run.
func (s *SettlementService) GetSettlementSummary(ctx context.Context, runID int64) (map[string]interface{}, error) {
	settlements, err := s.settlementRepo.FindByRunID(ctx, runID)
	if err != nil {
		return nil, err
	}
	totalGross := 0.0
	totalCommission := 0.0
	totalNet := 0.0
	for _, s := range settlements {
		totalGross += s.GrossAmount
		totalCommission += s.Commission
		totalNet += s.NetAmount
	}
	return map[string]interface{}{
		"total_gross":     totalGross,
		"total_commission": totalCommission,
		"total_net":        totalNet,
		"restaurant_count": len(settlements),
	}, nil
}

// ---- Order Saga Compensation Service ----

type OrderSagaCompensationService struct {
	orderRepo         repository.OrderRepository
	orderItemRepo     repository.OrderItemRepository
	timelineRepo      repository.OrderTimelineEventRepository
	eventPublisher    *OrderEventPublisher
	transactFunc      func(ctx context.Context, fn func(context.Context) error) error
}

func NewOrderSagaCompensationService(
	orderRepo repository.OrderRepository,
	orderItemRepo repository.OrderItemRepository,
	timelineRepo repository.OrderTimelineEventRepository,
	eventPublisher *OrderEventPublisher,
) *OrderSagaCompensationService {
	return &OrderSagaCompensationService{
		orderRepo:       orderRepo,
		orderItemRepo:   orderItemRepo,
		timelineRepo:    timelineRepo,
		eventPublisher:  eventPublisher,
	}
}

func (s *OrderSagaCompensationService) CompensatePaymentFailed(ctx context.Context, orderID int64, reason string) error {
	return s.transactFunc(ctx, func(ctx context.Context) error {
		order, err := s.orderRepo.FindByID(ctx, orderID)
		if err != nil {
			return errors.New("order not found: " + fmt.Sprint(orderID))
		}
		if order.Status != string(entity.StatusAwaitingPayment) {
			fmt.Printf("ORDER_SAGA_COMPENSATE_SKIP | orderId=%d | status=%s\n", orderID, order.Status)
			return nil // idempotent no-op
		}
		order.Status = string(entity.StatusPaymentFailed)
		order.CancellationReason = truncateReason(reason)
		if err := s.orderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}
		lines := s.reservedLines(ctx, orderID)
		s.eventPublisher.StockReleaseRequested(ctx, orderID, lines)
		s.eventPublisher.OrderStatusChanged(ctx, orderID, order.Status)
		fmt.Printf("ORDER_SAGA_COMPENSATED | orderId=%d | reason=%s\n", orderID, reason)
		return nil
	})
}

func (s *OrderSagaCompensationService) ConfirmOnPaymentSettled(ctx context.Context, orderID, paymentID int64) error {
	return s.transactFunc(ctx, func(ctx context.Context) error {
		order, err := s.orderRepo.FindByID(ctx, orderID)
		if err != nil {
			return errors.New("order not found: " + fmt.Sprint(orderID))
		}
		if order.Status == string(entity.StatusConfirmed) {
			fmt.Printf("ORDER_SAGA_CONFIRM_SKIP | orderId=%d | already confirmed\n", orderID)
			return nil
		}
		if order.Status != string(entity.StatusAwaitingPayment) {
			return fmt.Errorf("order %d cannot be confirmed from status %s", orderID, order.Status)
		}
		order.Status = string(entity.StatusConfirmed)
		if err := s.orderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}
		timeline := &entity.OrderTimelineEvent{
			OrderID:   orderID,
			EventType: string(entity.StatusConfirmed),
			CreatedAt: time.Now(),
		}
		if err := s.timelineRepo.Create(ctx, timeline); err != nil {
			return err
		}
		s.eventPublisher.OrderStatusChanged(ctx, orderID, order.Status)
		fmt.Printf("ORDER_SAGA_CONFIRMED | orderId=%d | paymentId=%d\n", orderID, paymentID)
		return nil
	})
}

func (s *OrderSagaCompensationService) reservedLines(ctx context.Context, orderID int64) []StockReservationLine {
	items, err := s.orderItemRepo.FindByOrderID(ctx, orderID)
	if err != nil {
		return nil
	}
	lines := make([]StockReservationLine, len(items))
	for i, item := range items {
		lines[i] = StockReservationLine{
			MenuItemID: item.MenuItemID,
			MenuItemName: item.ItemName,
			Quantity:     item.Quantity,
		}
	}
	return lines
}

func truncateReason(value string) string {
	if strings.TrimSpace(value) == "" {
		return "payment_failed"
	}
	if len(value) <= 200 {
		return value
	}
	return value[:200]
}

// ---- SetTransactionFunc for compensation service ----
func (s *OrderSagaCompensationService) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	s.transactFunc = f
}

// ---- Order Timeline Service ----

type OrderTimelineService struct {
	timelineRepo repository.OrderTimelineEventRepository
	orderRepo    repository.OrderRepository
}

func NewOrderTimelineService(
	timelineRepo repository.OrderTimelineEventRepository,
	orderRepo repository.OrderRepository,
) *OrderTimelineService {
	return &OrderTimelineService{
		timelineRepo: timelineRepo,
		orderRepo:    orderRepo,
	}
}

type RecordTimelineEventRequest struct {
	OrderID   int64  `json:"order_id"`
	EventType string `json:"event_type"`
}

type OrderTimelineEventResponse struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"order_id"`
	EventType string    `json:"event_type"`
	Status    string    `json:"status,omitempty"`
	Message   string    `json:"message,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *OrderTimelineService) RecordEvent(ctx context.Context, req RecordTimelineEventRequest) (*OrderTimelineEventResponse, error) {
	exists, err := s.orderRepo.ExistsByID(ctx, req.OrderID)
	if err != nil || !exists {
		return nil, errors.New("order not found")
	}
	event := &entity.OrderTimelineEvent{
		OrderID:   req.OrderID,
		EventType: req.EventType,
		CreatedAt: time.Now(),
	}
	if err := s.timelineRepo.Create(ctx, event); err != nil {
		return nil, err
	}
	return toTimelineResponse(event), nil
}

func (s *OrderTimelineService) GetTimelineForOrder(ctx context.Context, orderID int64) ([]*OrderTimelineEventResponse, error) {
	exists, err := s.orderRepo.ExistsByID(ctx, orderID)
	if err != nil || !exists {
		return nil, errors.New("order not found")
	}
	events, err := s.timelineRepo.FindByOrderIDOrderByCreatedAtAsc(ctx, orderID)
	if err != nil {
		return nil, err
	}
	responses := make([]*OrderTimelineEventResponse, len(events))
	for i, e := range events {
		responses[i] = toTimelineResponse(e)
	}
	return responses, nil
}

func toTimelineResponse(e *entity.OrderTimelineEvent) *OrderTimelineEventResponse {
	return &OrderTimelineEventResponse{
		ID:        e.ID,
		OrderID:   e.OrderID,
		EventType: e.EventType,
		Status:    e.Status,
		Message:   e.Message,
		CreatedAt: e.CreatedAt,
	}
}

// ---- Webhook Service ----

type WebhookService struct {
	paymentService         *PaymentService
	outboxEventService     *OutboxEventService
	webhookIdempotencySvc  *WebhookIdempotencyService
	transactFunc           func(ctx context.Context, fn func(context.Context) error) error
}

func NewWebhookService(
	paymentService *PaymentService,
	outboxEventService *OutboxEventService,
	webhookIdempotencySvc *WebhookIdempotencyService,
) *WebhookService {
	return &WebhookService{
		paymentService:         paymentService,
		outboxEventService:     outboxEventService,
		webhookIdempotencySvc:  webhookIdempotencySvc,
	}
}

type WebhookOutcome string

const (
	WebhookOutcomeProcessed    WebhookOutcome = "PROCESSED"
	WebhookOutcomeDuplicate    WebhookOutcome = "DUPLICATE"
)

type CompleteWebhookRequest struct {
	GatewayOrderID   string `json:"gateway_order_id"`
	GatewayPaymentID string `json:"gateway_payment_id"`
	EventID          string `json:"event_id"`
	TargetStatus     string `json:"target_status"` // SETTLED or REFUNDED
}

func (s *WebhookService) CompleteFromWebhook(ctx context.Context, req CompleteWebhookRequest) (WebhookOutcome, error) {
	var outcome WebhookOutcome
	err := s.transactFunc(ctx, func(ctx context.Context) error {
		s.webhookIdempotencySvc.Claim(ctx, req.EventID)
		payment, err := s.paymentService.CompleteWebhookPayment(ctx, req.GatewayOrderID, req.GatewayPaymentID, req.TargetStatus)
		if err != nil {
			return err
		}
		s.outboxEventService.Enqueue(ctx, "PAYMENT_WEBHOOK_RECEIVED", payment.OrderID, map[string]interface{}{
			"eventId":         req.EventID,
			"gatewayOrderId":  req.GatewayOrderID,
			"gatewayPaymentId": req.GatewayPaymentID,
			"paymentId":       payment.ID,
			"status":          payment.Status,
		})
		fmt.Printf("WEBHOOK_COMPLETED | eventId=%s | paymentId=%d | orderId=%d | status=%s\n",
			req.EventID, payment.ID, payment.OrderID, payment.Status)
		outcome = WebhookOutcomeProcessed
		return nil
	})
	if err != nil {
		return WebhookOutcomeDuplicate, err
	}
	return outcome, nil
}

func (s *WebhookService) IsKnownEvent(ctx context.Context, eventID string) (bool, error) {
	return s.webhookIdempotencySvc.IsAlreadyProcessed(ctx, eventID)
}

func (w WebhookOutcome) String() string { return string(w) }

// ---- Helper math functions ----

func priceCalculatorSubtotal(price float64, quantity int) float64 {
	return roundToTwoDecimals(price * float64(quantity))
}

func priceCalculatorTax(subtotal float64) float64 {
	return roundToTwoDecimals(subtotal * 0.05) // 5% tax
}

func roundToTwoDecimals(v float64) float64 {
	return math.Round(v*100) / 100
}

// ---- Types referenced above ----

type StockReservationLine struct {
	MenuItemID   int64  `json:"menu_item_id"`
	MenuItemName string `json:"menu_item_name"`
	Quantity     int    `json:"quantity"`
}

type MenuItemDto struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	Price  float64 `json:"price"`
}

type MenuSnapshot struct {
	RestaurantID int64         `json:"restaurant_id"`
	Items        []MenuItemDto `json:"items"`
}

type OrderEtaService struct{}

func NewOrderEtaService() *OrderEtaService { return &OrderEtaService{} }

// OutboxEventService publishes events via the transactional outbox.
type OutboxEventService struct{}

func NewOutboxEventService() *OutboxEventService { return &OutboxEventService{} }

func (o *OutboxEventService) Enqueue(ctx context.Context, eventType string, aggregateID int64, payload map[string]interface{}) error {
	// Wired by main.go to the real outbox client.
	_ = ctx
	_ = eventType
	_ = aggregateID
	_ = payload
	return nil
}

// WebhookIdempotencyService claims provider event ids idempotently.
type WebhookIdempotencyService struct{}

func NewWebhookIdempotencyService() *WebhookIdempotencyService { return &WebhookIdempotencyService{} }

func (w *WebhookIdempotencyService) Claim(ctx context.Context, eventID string) error {
	_ = ctx
	_ = eventID
	return nil
}

func (w *WebhookIdempotencyService) IsAlreadyProcessed(ctx context.Context, eventID string) (bool, error) {
	_ = ctx
	_ = eventID
	return false, nil
}

// SetTransactionFunc for webhook service.
func (w *WebhookService) SetTransactionFunc(f func(ctx context.Context, fn func(context.Context) error) error) {
	w.transactFunc = f
}

// BigDecimal-style money helpers.
var (
	HUNDRED = big.NewFloat(100)
)

// ============================================================================
// CART SERVICE
// ============================================================================

// CartService handles shopping cart business logic.
type CartService struct {
	cartRepo    CartRepository
	itemRepo    CartItemRepository
}

// CartRepository provides cart data access.
type CartRepository interface {
	Create(ctx context.Context, cart *entity.Cart) error
	FindByCustomerID(ctx context.Context, customerID string) (*entity.Cart, error)
	Update(ctx context.Context, cart *entity.Cart) error
}

// CartItemRepository provides cart item data access.
type CartItemRepository interface {
	Create(ctx context.Context, item *entity.CartItem) error
	FindByCartID(ctx context.Context, cartID int64) ([]*entity.CartItem, error)
	DeleteByCartID(ctx context.Context, cartID int64) error
	DeleteItem(ctx context.Context, cartID, menuItemID int64) error
	UpdateQuantity(ctx context.Context, cartID, menuItemID int64, quantity int) error
}

// NewCartService creates a new CartService.
func NewCartService(cartRepo CartRepository, itemRepo CartItemRepository) *CartService {
	return &CartService{cartRepo: cartRepo, itemRepo: itemRepo}
}

// AddToCartRequest represents an add-to-cart request.
type AddToCartRequest struct {
	CustomerID string `json:"customer_id"`
	MenuItemID int64  `json:"menu_item_id"`
	ItemName   string `json:"item_name"`
	Quantity   int    `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
}

// CartResponse represents a cart response.
type CartResponse struct {
	ID       int64            `json:"id"`
	CustomerID string        `json:"customer_id"`
	Items    []CartItemResponse `json:"items"`
	Total    float64         `json:"total"`
}

// CartItemResponse represents a cart item response.
type CartItemResponse struct {
	ID         int64   `json:"id"`
	MenuItemID int64   `json:"menu_item_id"`
	ItemName   string  `json:"item_name"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
}

// AddToCart adds an item to the cart (or creates a cart if none exists).
func (s *CartService) AddToCart(ctx context.Context, req AddToCartRequest) (*CartResponse, error) {
	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if req.MenuItemID <= 0 {
		return nil, errors.New("menu item ID is required")
	}
	if req.Quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}
	if req.UnitPrice <= 0 {
		return nil, errors.New("unit price must be positive")
	}

	cart, err := s.cartRepo.FindByCustomerID(ctx, req.CustomerID)
	if err != nil {
		// Create new cart
		cart = &entity.Cart{
			CustomerID: req.CustomerID,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := s.cartRepo.Create(ctx, cart); err != nil {
			return nil, fmt.Errorf("failed to create cart: %w", err)
		}
	}

	// Check if item already exists in cart
	items, err := s.itemRepo.FindByCartID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.MenuItemID == req.MenuItemID {
			// Update quantity
			newQty := item.Quantity + req.Quantity
			if err := s.itemRepo.UpdateQuantity(ctx, cart.ID, req.MenuItemID, newQty); err != nil {
				return nil, err
			}
			return s.GetCart(ctx, req.CustomerID)
		}
	}

	// Add new item
	cartItem := &entity.CartItem{
		CartID:     cart.ID,
		MenuItemID: req.MenuItemID,
		ItemName:   req.ItemName,
		Quantity:   req.Quantity,
		UnitPrice:  req.UnitPrice,
		TotalPrice: req.UnitPrice * float64(req.Quantity),
		CreatedAt:  time.Now(),
	}
	if err := s.itemRepo.Create(ctx, cartItem); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, req.CustomerID)
}

// GetCart returns the cart for a customer.
func (s *CartService) GetCart(ctx context.Context, customerID string) (*CartResponse, error) {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	items, err := s.itemRepo.FindByCartID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	cartItems := make([]CartItemResponse, 0, len(items))
	total := 0.0
	for _, item := range items {
		cartItems = append(cartItems, CartItemResponse{
			ID:         item.ID,
			MenuItemID: item.MenuItemID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
		})
		total += item.TotalPrice
	}

	return &CartResponse{
		ID:         cart.ID,
		CustomerID: cart.CustomerID,
		Items:      cartItems,
		Total:      total,
	}, nil
}

// RemoveFromCart removes an item from the cart.
func (s *CartService) RemoveFromCart(ctx context.Context, customerID string, menuItemID int64) error {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return err
	}
	return s.itemRepo.DeleteItem(ctx, cart.ID, menuItemID)
}

// ClearCart clears all items from the cart.
func (s *CartService) ClearCart(ctx context.Context, customerID string) error {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return err
	}
	return s.itemRepo.DeleteByCartID(ctx, cart.ID)
}

// UpdateCartItem updates the quantity of a cart item.
func (s *CartService) UpdateCartItem(ctx context.Context, customerID string, menuItemID int64, quantity int) (*CartResponse, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}

	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	if err := s.itemRepo.UpdateQuantity(ctx, cart.ID, menuItemID, quantity); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, customerID)
}

// GetCartSummary returns a summary of the cart (item count and total).
func (s *CartService) GetCartSummary(ctx context.Context, customerID string) (int, float64, error) {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return 0, 0, err
	}

	items, err := s.itemRepo.FindByCartID(ctx, cart.ID)
	if err != nil {
		return 0, 0, err
	}

	itemCount := 0
	total := 0.0
	for _, item := range items {
		itemCount += item.Quantity
		total += item.TotalPrice
	}

	return itemCount, total, nil
}

// MergeCarts merges a guest cart into a user cart.
func (s *CartService) MergeCarts(ctx context.Context, guestCustomerID, userCustomerID string) (*CartResponse, error) {
	guestCart, err := s.cartRepo.FindByCustomerID(ctx, guestCustomerID)
	if err != nil {
		// No guest cart to merge
		return s.GetCart(ctx, userCustomerID)
	}

	userCart, err := s.cartRepo.FindByCustomerID(ctx, userCustomerID)
	if err != nil {
		// Create new cart for user
		userCart = &entity.Cart{
			CustomerID: userCustomerID,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := s.cartRepo.Create(ctx, userCart); err != nil {
			return nil, fmt.Errorf("failed to create user cart: %w", err)
		}
	}

	// Move items from guest cart to user cart
	guestItems, err := s.itemRepo.FindByCartID(ctx, guestCart.ID)
	if err != nil {
		return nil, err
	}

	for _, item := range guestItems {
		// Check if item already exists in user cart
		userItems, err := s.itemRepo.FindByCartID(ctx, userCart.ID)
		if err != nil {
			return nil, err
		}

		found := false
		for _, userItem := range userItems {
			if userItem.MenuItemID == item.MenuItemID {
				// Update quantity
				newQty := userItem.Quantity + item.Quantity
				if err := s.itemRepo.UpdateQuantity(ctx, userCart.ID, item.MenuItemID, newQty); err != nil {
					return nil, err
				}
				found = true
				break
			}
		}

		if !found {
			// Add new item
			newItem := &entity.CartItem{
				CartID:     userCart.ID,
				MenuItemID: item.MenuItemID,
				ItemName:   item.ItemName,
				Quantity:   item.Quantity,
				UnitPrice:  item.UnitPrice,
				TotalPrice: item.TotalPrice,
				CreatedAt:  time.Now(),
			}
			if err := s.itemRepo.Create(ctx, newItem); err != nil {
				return nil, err
			}
		}
	}

	// Clear guest cart
	if err := s.itemRepo.DeleteByCartID(ctx, guestCart.ID); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, userCustomerID)
}

// ============================================================================
// PAYMENT REFUND SERVICE
// ============================================================================

// PaymentRefundService handles payment refunds.
type PaymentRefundService struct {
	paymentRepo PaymentRepository
}

// PaymentRepository provides payment data access.
type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	FindByID(ctx context.Context, id int64) (*entity.Payment, error)
	FindByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error)
	UpdateStatus(ctx context.Context, id int64, status string, gatewayRef string) error
}

// NewPaymentRefundService creates a new PaymentRefundService.
func NewPaymentRefundService(paymentRepo PaymentRepository) *PaymentRefundService {
	return &PaymentRefundService{paymentRepo: paymentRepo}
}

// RefundRequest represents a refund request.
type RefundRequest struct {
	PaymentID int64   `json:"payment_id"`
	Amount    float64 `json:"amount"`
	Reason    string  `json:"reason"`
}

// RefundResponse represents a refund response.
type RefundResponse struct {
	PaymentID  int64   `json:"payment_id"`
	Amount     float64 `json:"amount"`
	Status     string  `json:"status"`
	RefundedAt time.Time `json:"refunded_at"`
}

// Refund processes a payment refund.
func (s *PaymentRefundService) Refund(ctx context.Context, req RefundRequest) (*RefundResponse, error) {
	payment, err := s.paymentRepo.FindByID(ctx, req.PaymentID)
	if err != nil {
		return nil, errors.New("payment not found")
	}
	if payment.Status != string(entity.PaymentStatusSuccess) {
		return nil, errors.New("only successful payments can be refunded")
	}
	if req.Amount <= 0 {
		return nil, errors.New("refund amount must be positive")
	}
	if req.Amount > payment.Amount {
		return nil, errors.New("refund amount exceeds payment amount")
	}

	// Process refund
	payment.Status = string(entity.PaymentStatusRefunded)
	if err := s.paymentRepo.UpdateStatus(ctx, payment.ID, payment.Status, payment.GatewayRef); err != nil {
		return nil, fmt.Errorf("failed to process refund: %w", err)
	}

	return &RefundResponse{
		PaymentID:   payment.ID,
		Amount:      req.Amount,
		Status:      payment.Status,
		RefundedAt:  time.Now(),
	}, nil
}

// ============================================================================
// ORDER AUTHORIZATION SERVICE
// ============================================================================

// OrderAuthzService handles order authorization checks.
type OrderAuthzService struct {
	orderRepo OrderRepository
	authorizer *authz.Authorizer
}

// OrderRepository is a minimal interface for order authorization.
type OrderRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.Order, error)
}

// NewOrderAuthzService creates a new OrderAuthzService.
func NewOrderAuthzService(orderRepo OrderRepository, authorizer *authz.Authorizer) *OrderAuthzService {
	return &OrderAuthzService{orderRepo: orderRepo, authorizer: authorizer}
}

// CanAccessOrder checks if a principal can access an order.
func (s *OrderAuthzService) CanAccessOrder(ctx context.Context, principal *authz.Principal, orderID int64) error {
	if _, err := s.orderRepo.FindByID(ctx, orderID); err != nil {
		return errors.New("order not found")
	}

	// Check role-based authorization
	result, err := s.authorizer.AuthorizeSimple(ctx, principal, authz.ResourceOrder, authz.ActionRead)
	if err != nil || !result.Allowed {
		return errors.New("unauthorized to access order")
	}
	return nil
}

// CanManageOrder checks if a principal can manage an order (cancel, update status).
func (s *OrderAuthzService) CanManageOrder(ctx context.Context, principal *authz.Principal, orderID int64) error {
	if _, err := s.orderRepo.FindByID(ctx, orderID); err != nil {
		return errors.New("order not found")
	}

	// Check role-based authorization
	result, err := s.authorizer.AuthorizeSimple(ctx, principal, authz.ResourceOrder, authz.ActionManage)
	if err != nil || !result.Allowed {
		return errors.New("unauthorized to manage order")
	}
	return nil
}


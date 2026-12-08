package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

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
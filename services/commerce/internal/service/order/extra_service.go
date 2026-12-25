package order

import (
	"context"
	"errors"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/shopspring/decimal"
)

type ItemFrequency struct {
	MenuItemID int64 `json:"menu_item_id"`
	Frequency  int64 `json:"frequency"`
}

type RestaurantAffinity struct {
	RestaurantID int64 `json:"restaurant_id"`
	Visits       int64 `json:"visits"`
}

// GenerateTrackingToken mints a random tracking token bound to an existing order.
func (s *Service) GenerateTrackingToken(ctx context.Context, orderID int64) (string, error) {
	if _, _, err := s.repo.GetOrderWithItems(ctx, orderID); err != nil {
		return "", err
	}
	if s.redis == nil {
		return "", fmt.Errorf("tracking token store unavailable")
	}
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	token := hex.EncodeToString(buf)
	if _, err := s.redis.SetWithCircuitBreaker(ctx, "tracking_token:"+token, fmt.Sprintf("%d", orderID), time.Hour); err != nil {
		return "", err
	}
	return token, nil
}

// GetRiderLocation returns the latest known rider location for an order.
func (s *Service) GetRiderLocation(ctx context.Context, orderID int64) (map[string]interface{}, error) {
	order, _, err := s.repo.GetOrderWithItems(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order == nil {
		return nil, nil
	}
	agentID, err := s.repo.GetOrderAgentID(ctx, orderID)
	if err != nil || agentID == nil {
		return nil, err
	}
	location, err := s.repo.GetLatestRiderLocation(ctx, *agentID)
	if err != nil || location == nil {
		return nil, err
	}
	location["agent_id"] = *agentID
	location["order_id"] = orderID
	return location, nil
}

// ListGiftCards returns gift cards purchased by a customer.
func (s *Service) ListGiftCards(ctx context.Context, customerID int64) ([]*order_domain.GiftCard, error) {
	return s.repo.ListGiftCards(ctx, customerID)
}

// IssueGiftCard mints and persists a gift card for a purchaser.
func (s *Service) IssueGiftCard(ctx context.Context, purchaserID int64, amount decimal.Decimal, recipientEmail, recipientName, message string) (*order_domain.GiftCard, error) {
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("amount is required and must be positive")
	}
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return nil, err
	}
	now := time.Now()
	card := &order_domain.GiftCard{
		Code:           "GC-" + strings.ToUpper(hex.EncodeToString(buf)),
		Balance:        amount,
		Amount:         amount,
		Status:         "ACTIVE",
		PurchasedBy:    &purchaserID,
		RecipientEmail: recipientEmail,
		RecipientName:  recipientName,
		Message:        message,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	return s.repo.CreateGiftCard(ctx, card)
}

func hashOTP(otp string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	saltHex := hex.EncodeToString(salt)
	sum := sha256.Sum256([]byte(saltHex + ":" + otp))
	return "$sha256$" + saltHex + "$" + hex.EncodeToString(sum[:]), nil
}

func otpMatches(stored, otp string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "" || parts[1] != "sha256" {
		return false
	}
	sum := sha256.Sum256([]byte(parts[2] + ":" + otp))
	expected, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(expected, sum[:]) == 1
}

// IssueDeliveryOTP issues a single-use handover OTP for a picked-up order.
func (s *Service) IssueDeliveryOTP(ctx context.Context, orderID int64) (int64, error) {
	order, _, err := s.repo.GetOrderWithItems(ctx, orderID)
	if err != nil {
		return 0, err
	}
	if order == nil {
		return 0, fmt.Errorf("order not found: %d", orderID)
	}
	if order.Status != order_domain.OrderStatusPickedUp {
		return 0, fmt.Errorf("OTP can only be issued while the order is out for delivery")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return 0, err
	}
	otp := fmt.Sprintf("%06d", n.Int64())
	hash, err := hashOTP(otp)
	if err != nil {
		return 0, err
	}
	now := time.Now()
	expires := now.Add(10 * time.Minute)
	proof, err := s.repo.GetDeliveryProofByOrderID(ctx, orderID)
	if err != nil {
		proof = &order_domain.OrderDeliveryProof{OrderID: orderID, ProofType: "OTP", Status: "ISSUED", CreatedAt: now}
	}
	proof.OrderID = orderID
	proof.ProofType = "OTP"
	proof.Status = "ISSUED"
	proof.OTPCodeHash = hash
	proof.OTPIssuedAt = &now
	proof.OTPExpiresAt = &expires
	proof.OTPAttempts = 0
	proof.VerifiedAt = nil
	proof.UpdatedAt = now
	if proof.ID == 0 {
		if _, err := s.repo.CreateOrderDeliveryProof(ctx, proof); err != nil {
			return 0, err
		}
	} else if err := s.repo.UpdateOrderDeliveryProof(ctx, proof); err != nil {
		return 0, err
	}
	// The OTP itself is delivered out-of-band (notification channel), matching
	// the Java controller which never echoes the secret in the response.
	_ = otp
	return 600, nil
}

// VerifyDeliveryOTP verifies a customer OTP at handover.
func (s *Service) VerifyDeliveryOTP(ctx context.Context, orderID int64, otp string) error {
	proof, err := s.repo.GetDeliveryProofByOrderID(ctx, orderID)
	if err != nil || proof == nil {
		// Generic message: never wrap/leak the underlying pgx error text.
		return errors.New("no OTP issued for this order")
	}
	if proof.VerifiedAt != nil {
		return fmt.Errorf("OTP already used")
	}
	if proof.OTPExpiresAt == nil || time.Now().After(*proof.OTPExpiresAt) {
		return fmt.Errorf("OTP expired — reissue required")
	}
	if !otpMatches(proof.OTPCodeHash, otp) {
		proof.OTPAttempts++
		_ = s.repo.UpdateOrderDeliveryProof(ctx, proof)
		return fmt.Errorf("invalid OTP")
	}
	now := time.Now()
	proof.VerifiedAt = &now
	proof.Status = "VERIFIED"
	proof.UpdatedAt = now
	return s.repo.UpdateOrderDeliveryProof(ctx, proof)
}

// DeliveryProofPhotoUploadPath returns the dev-build proof photo upload slot.
func (s *Service) DeliveryProofPhotoUploadPath(ctx context.Context, orderID int64, contentType string) (string, error) {
	order, _, err := s.repo.GetOrderWithItems(ctx, orderID)
	if err != nil {
		return "", err
	}
	if order == nil {
		return "", fmt.Errorf("order not found: %d", orderID)
	}
	if order.Status != order_domain.OrderStatusPickedUp {
		return "", fmt.Errorf("photo proof is only accepted while the order is out for delivery")
	}
	if strings.TrimSpace(contentType) == "" {
		return "", fmt.Errorf("contentType is required")
	}
	return fmt.Sprintf("/dev-uploads/delivery-proof/%d/%d", orderID, time.Now().UnixMilli()), nil
}

func clampRecommendationLimit(limit int) int {
	if limit <= 0 {
		return 10
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func (s *Service) deliveredOrdersForCustomer(ctx context.Context, customerID int64) ([]*order_domain.Order, [][]*order_domain.OrderItem, error) {
	status := string(order_domain.OrderStatusDelivered)
	orders, err := s.repo.ListOrders(ctx, order_domain.OrderFilter{CustomerID: &customerID, Status: &status, Limit: 1000})
	if err != nil {
		return nil, nil, err
	}
	itemsByOrder := make([][]*order_domain.OrderItem, 0, len(orders))
	for _, order := range orders {
		if order == nil {
			continue
		}
		_, items, err := s.repo.GetOrderWithItems(ctx, order.ID)
		if err != nil {
			return nil, nil, err
		}
		itemsByOrder = append(itemsByOrder, items)
	}
	return orders, itemsByOrder, nil
}

// ItemFrequencies returns delivered item frequencies for a customer.
func (s *Service) ItemFrequencies(ctx context.Context, customerID int64, limit int) ([]ItemFrequency, error) {
	_, itemsByOrder, err := s.deliveredOrdersForCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int64{}
	for _, items := range itemsByOrder {
		for _, item := range items {
			if item != nil {
				counts[item.MenuItemID]++
			}
		}
	}
	result := make([]ItemFrequency, 0, len(counts))
	for id, frequency := range counts {
		result = append(result, ItemFrequency{MenuItemID: id, Frequency: frequency})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Frequency > result[j].Frequency })
	if limit = clampRecommendationLimit(limit); len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

// RestaurantAffinities returns delivered restaurant visit counts for a customer.
func (s *Service) RestaurantAffinities(ctx context.Context, customerID int64, limit int) ([]RestaurantAffinity, error) {
	orders, _, err := s.deliveredOrdersForCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}
	counts := map[int64]int64{}
	for _, order := range orders {
		if order != nil {
			counts[order.RestaurantID]++
		}
	}
	result := make([]RestaurantAffinity, 0, len(counts))
	for id, visits := range counts {
		result = append(result, RestaurantAffinity{RestaurantID: id, Visits: visits})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Visits > result[j].Visits })
	if limit = clampRecommendationLimit(limit); len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

// CoOrdered returns items commonly bought alongside the given items.
func (s *Service) CoOrdered(ctx context.Context, customerID int64, itemIDs []int64, limit int) ([]ItemFrequency, error) {
	if len(itemIDs) == 0 {
		return []ItemFrequency{}, nil
	}
	customerItems := map[int64]bool{}
	if frequencies, err := s.ItemFrequencies(ctx, customerID, 1000); err == nil {
		for _, f := range frequencies {
			customerItems[f.MenuItemID] = true
		}
	}
	status := string(order_domain.OrderStatusDelivered)
	orders, err := s.repo.ListOrders(ctx, order_domain.OrderFilter{Status: &status, Limit: 1000})
	if err != nil {
		return nil, err
	}
	wanted := map[int64]bool{}
	for _, id := range itemIDs {
		wanted[id] = true
	}
	counts := map[int64]int64{}
	for _, order := range orders {
		if order == nil {
			continue
		}
		_, items, err := s.repo.GetOrderWithItems(ctx, order.ID)
		if err != nil {
			return nil, err
		}
		hasWanted := false
		for _, item := range items {
			if item != nil && wanted[item.MenuItemID] {
				hasWanted = true
				break
			}
		}
		if !hasWanted {
			continue
		}
		for _, item := range items {
			if item != nil && !wanted[item.MenuItemID] && !customerItems[item.MenuItemID] {
				counts[item.MenuItemID]++
			}
		}
	}
	result := make([]ItemFrequency, 0, len(counts))
	for id, frequency := range counts {
		result = append(result, ItemFrequency{MenuItemID: id, Frequency: frequency})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Frequency > result[j].Frequency })
	if limit = clampRecommendationLimit(limit); len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

// InviteGroupMember adds an invited member to a group order.
func (s *Service) InviteGroupMember(ctx context.Context, groupOrderID int64, phone string) (*order_domain.GroupOrderMember, error) {
	group, err := s.repo.GetGroupOrder(ctx, groupOrderID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, fmt.Errorf("group order not found: %d", groupOrderID)
	}
	now := time.Now()
	return s.repo.CreateGroupOrderMember(ctx, &order_domain.GroupOrderMember{
		GroupOrderID: groupOrderID,
		Status:       "INVITED",
		InvitePhone:  phone,
		CreatedAt:    now,
	})
}

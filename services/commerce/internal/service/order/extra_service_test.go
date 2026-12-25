package order

import (
	"context"
	"testing"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedOrderForExtra(t *testing.T, svc *Service, status order_domain.OrderStatus) int64 {
	resp, err := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: 1, RestaurantID: 2,
		Items: []order_domain.OrderItemRequest{{MenuItemID: 10, ItemName: "Pizza", UnitPrice: decimal.NewFromInt(100), Quantity: 1}},
	})
	require.NoError(t, err)
	if status != "" {
		// Transition through valid states to reach target status
		validPath := []order_domain.OrderStatus{
			order_domain.OrderStatusConfirmed,
			order_domain.OrderStatusPreparing,
			order_domain.OrderStatusReady,
			order_domain.OrderStatusPickedUp,
			order_domain.OrderStatusDelivered,
		}
		for _, s := range validPath {
			if s == status {
				break
			}
			require.NoError(t, svc.UpdateOrderStatus(context.Background(), resp.ID, s))
		}
		require.NoError(t, svc.UpdateOrderStatus(context.Background(), resp.ID, status))
	}
	return resp.ID
}

// advanceOrderToStatus transitions an order through all valid intermediate states
// to reach the target status, respecting the order state machine.
func advanceOrderToStatus(t *testing.T, svc *Service, orderID int64, target order_domain.OrderStatus) {
	t.Helper()
	path := []order_domain.OrderStatus{
		order_domain.OrderStatusConfirmed,
		order_domain.OrderStatusPreparing,
		order_domain.OrderStatusReady,
		order_domain.OrderStatusPickedUp,
		order_domain.OrderStatusDelivered,
	}
	for _, s := range path {
		if s == target {
			break
		}
		require.NoError(t, svc.UpdateOrderStatus(context.Background(), orderID, s))
	}
	require.NoError(t, svc.UpdateOrderStatus(context.Background(), orderID, target))
}

func TestExtraService_GenerateTrackingToken(t *testing.T) {
	svc, repo, r, _ := newTestService()
	orderID := seedOrderForExtra(t, svc, order_domain.OrderStatusConfirmed)

	// success
	token, err := svc.GenerateTrackingToken(context.Background(), orderID)
	require.NoError(t, err)
	assert.NotEmpty(t, token)

	// not found
	_, err = svc.GenerateTrackingToken(context.Background(), 99999)
	assert.Error(t, err)

	// no redis
	svc.redis = nil
	_, err = svc.GenerateTrackingToken(context.Background(), orderID)
	assert.ErrorContains(t, err, "unavailable")
	_ = repo
	_ = r
}

func TestExtraService_GetRiderLocation(t *testing.T) {
	svc, repo, _, _ := newTestService()
	orderID := seedOrderForExtra(t, svc, order_domain.OrderStatusPickedUp)

	// no agent
	loc, err := svc.GetRiderLocation(context.Background(), orderID)
	assert.NoError(t, err)
	assert.Nil(t, loc)

	// with agent
	agentID := int64(42)
	repo.agentByOrder[orderID] = &agentID
	repo.riderLoc[agentID] = map[string]interface{}{"latitude": 12.97, "longitude": 77.59}
	loc, err = svc.GetRiderLocation(context.Background(), orderID)
	require.NoError(t, err)
	assert.Equal(t, float64(12.97), loc["latitude"])
	assert.Equal(t, float64(77.59), loc["longitude"])
	assert.Equal(t, agentID, loc["agent_id"])
}

func TestExtraService_IssueDeliveryOTP(t *testing.T) {
	svc, repo, _, _ := newTestService()
	orderID := seedOrderForExtra(t, svc, order_domain.OrderStatusPickedUp)

	// issue OTP
	ttl, err := svc.IssueDeliveryOTP(context.Background(), orderID)
	require.NoError(t, err)
	assert.Equal(t, int64(600), ttl)

	// verify proof created
	proof, err := repo.GetDeliveryProofByOrderID(context.Background(), orderID)
	require.NoError(t, err)
	assert.Equal(t, "OTP", proof.ProofType)
	assert.Equal(t, "ISSUED", proof.Status)
	assert.NotEmpty(t, proof.OTPCodeHash)
	assert.NotNil(t, proof.OTPIssuedAt)
	assert.NotNil(t, proof.OTPExpiresAt)

	// wrong status
	svc2, repo2, _, _ := newTestService()
	orderID2 := seedOrderForExtra(t, svc2, order_domain.OrderStatusConfirmed)
	_, err = svc2.IssueDeliveryOTP(context.Background(), orderID2)
	assert.ErrorContains(t, err, "out for delivery")

	// not found
	_, err = svc.IssueDeliveryOTP(context.Background(), 99999)
	assert.Error(t, err)
	_ = repo2
}

func TestExtraService_VerifyDeliveryOTP(t *testing.T) {
	svc, repo, _, _ := newTestService()
	orderID := seedOrderForExtra(t, svc, order_domain.OrderStatusPickedUp)
	ttl, err := svc.IssueDeliveryOTP(context.Background(), orderID)
	require.NoError(t, err)
	assert.Equal(t, int64(600), ttl)

	// invalid OTP
	err = svc.VerifyDeliveryOTP(context.Background(), orderID, "000000")
	assert.ErrorContains(t, err, "invalid OTP")

	// expired OTP - manipulate proof
	proof, _ := repo.GetDeliveryProofByOrderID(context.Background(), orderID)
	proof.OTPExpiresAt = nil
	repo.UpdateOrderDeliveryProof(context.Background(), proof)
	err = svc.VerifyDeliveryOTP(context.Background(), orderID, "000000")
	assert.ErrorContains(t, err, "expired")

	// already used
	proof2, _ := repo.GetDeliveryProofByOrderID(context.Background(), orderID)
	now := time.Now()
	proof2.OTPExpiresAt = &now
	proof2.VerifiedAt = &now
	proof2.Status = "VERIFIED"
	repo.UpdateOrderDeliveryProof(context.Background(), proof2)
	err = svc.VerifyDeliveryOTP(context.Background(), orderID, "000000")
	assert.ErrorContains(t, err, "already used")

	// no OTP issued
	err = svc.VerifyDeliveryOTP(context.Background(), 99999, "000000")
	assert.ErrorContains(t, err, "no OTP issued")
}

func TestExtraService_DeliveryProofPhotoUploadPath(t *testing.T) {
	svc, _, _, _ := newTestService()
	orderID := seedOrderForExtra(t, svc, order_domain.OrderStatusPickedUp)

	// success
	path, err := svc.DeliveryProofPhotoUploadPath(context.Background(), orderID, "image/jpeg")
	require.NoError(t, err)
	assert.Contains(t, path, "/dev-uploads/delivery-proof/")

	// missing content type
	_, err = svc.DeliveryProofPhotoUploadPath(context.Background(), orderID, "")
	assert.ErrorContains(t, err, "contentType is required")

	// wrong status
	svc2, _, _, _ := newTestService()
	orderID2 := seedOrderForExtra(t, svc2, order_domain.OrderStatusConfirmed)
	_, err = svc2.DeliveryProofPhotoUploadPath(context.Background(), orderID2, "image/jpeg")
	assert.ErrorContains(t, err, "out for delivery")

	// not found
	_, err = svc.DeliveryProofPhotoUploadPath(context.Background(), 99999, "image/jpeg")
	assert.Error(t, err)
}

func TestExtraService_ItemFrequencies(t *testing.T) {
	svc, repo, _, _ := newTestService()
	customerID := int64(100)

	// create delivered orders
	for i := 0; i < 3; i++ {
		resp, err := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
			CustomerID: customerID, RestaurantID: 2,
			Items: []order_domain.OrderItemRequest{{MenuItemID: int64(10 + i), ItemName: "Item", UnitPrice: decimal.NewFromInt(100), Quantity: 1}},
		})
		require.NoError(t, err)
		advanceOrderToStatus(t, svc, resp.ID, order_domain.OrderStatusDelivered)
	}

	freqs, err := svc.ItemFrequencies(context.Background(), customerID, 10)
	require.NoError(t, err)
	assert.Len(t, freqs, 3)
	for _, f := range freqs {
		assert.Equal(t, int64(1), f.Frequency)
	}
	_ = repo
}

func TestExtraService_RestaurantAffinities(t *testing.T) {
	svc, _, _, _ := newTestService()
	customerID := int64(200)

	// create delivered orders
	resp1, _ := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: customerID, RestaurantID: 10,
		Items: []order_domain.OrderItemRequest{{MenuItemID: 10, ItemName: "Item", UnitPrice: decimal.NewFromInt(100), Quantity: 1}},
	})
	advanceOrderToStatus(t, svc, resp1.ID, order_domain.OrderStatusDelivered)

	resp2, _ := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: customerID, RestaurantID: 10,
		Items: []order_domain.OrderItemRequest{{MenuItemID: 11, ItemName: "Item", UnitPrice: decimal.NewFromInt(100), Quantity: 1}},
	})
	advanceOrderToStatus(t, svc, resp2.ID, order_domain.OrderStatusDelivered)

	affinities, err := svc.RestaurantAffinities(context.Background(), customerID, 10)
	require.NoError(t, err)
	assert.Len(t, affinities, 1)
	assert.Equal(t, int64(10), affinities[0].RestaurantID)
	assert.Equal(t, int64(2), affinities[0].Visits)
}

func TestExtraService_CoOrdered(t *testing.T) {
	svc, _, _, _ := newTestService()
	customerID := int64(300)

	// create delivered orders with item 10 (different customer)
	resp1, _ := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: 999, RestaurantID: 10,
		Items: []order_domain.OrderItemRequest{
			{MenuItemID: 10, ItemName: "A", UnitPrice: decimal.NewFromInt(100), Quantity: 1},
			{MenuItemID: 11, ItemName: "B", UnitPrice: decimal.NewFromInt(100), Quantity: 1},
		},
	})
	advanceOrderToStatus(t, svc, resp1.ID, order_domain.OrderStatusDelivered)

	// customer 300 orders item 10
	resp2, _ := svc.CreateOrder(context.Background(), &order_domain.OrderCreateRequest{
		CustomerID: customerID, RestaurantID: 10,
		Items: []order_domain.OrderItemRequest{
			{MenuItemID: 10, ItemName: "A", UnitPrice: decimal.NewFromInt(100), Quantity: 1},
		},
	})
	advanceOrderToStatus(t, svc, resp2.ID, order_domain.OrderStatusDelivered)

	co, err := svc.CoOrdered(context.Background(), customerID, []int64{10}, 10)
	require.NoError(t, err)
	assert.Len(t, co, 1)
	assert.Equal(t, int64(11), co[0].MenuItemID)

	// empty itemIDs
	co, err = svc.CoOrdered(context.Background(), customerID, []int64{}, 10)
	require.NoError(t, err)
	assert.Empty(t, co)
}

func TestExtraService_ClampRecommendationLimit(t *testing.T) {
	assert.Equal(t, 10, clampRecommendationLimit(0))
	assert.Equal(t, 10, clampRecommendationLimit(-5))
	assert.Equal(t, 5, clampRecommendationLimit(5))
	assert.Equal(t, 100, clampRecommendationLimit(150))
	assert.Equal(t, 100, clampRecommendationLimit(100))
}

func TestExtraService_InviteGroupMember(t *testing.T) {
	svc, repo, _, _ := newTestService()
	ctx := context.Background()

	group, err := repo.CreateGroupOrder(ctx, &order_domain.GroupOrder{HostUserID: 1, RestaurantID: 2, Status: "OPEN", Title: "Test"})
	require.NoError(t, err)

	member, err := svc.InviteGroupMember(ctx, group.ID, "+15551234567")
	require.NoError(t, err)
	assert.Equal(t, group.ID, member.GroupOrderID)
	assert.Equal(t, "INVITED", member.Status)
	assert.Equal(t, "+15551234567", member.InvitePhone)

	// group not found
	_, err = svc.InviteGroupMember(ctx, 99999, "+15551234567")
	assert.ErrorContains(t, err, "not found")

	// InviteGroupMember in extra_service.go doesn't check group status
	// (GroupOrderService.AddMember does that)
	group2, _ := repo.CreateGroupOrder(ctx, &order_domain.GroupOrder{HostUserID: 1, RestaurantID: 2, Status: "PLACED", Title: "Test2"})
	member2, err := svc.InviteGroupMember(ctx, group2.ID, "+15551234567")
	require.NoError(t, err) // InviteGroupMember doesn't validate status
	assert.Equal(t, group2.ID, member2.GroupOrderID)
}

func TestExtraService_HashOTPAndMatch(t *testing.T) {
	otp := "123456"
	hash, err := hashOTP(otp)
	require.NoError(t, err)
	assert.Contains(t, hash, "$sha256$")

	assert.True(t, otpMatches(hash, otp))
	assert.False(t, otpMatches(hash, "654321"))
	assert.False(t, otpMatches("$sha256$bad", otp))
}

package order

import (
	"context"
	"testing"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newCartCouponGift(t *testing.T) (*fakeRepo, *CartService, *CouponService, *GiftCardService) {
	t.Helper()
	repo := newFakeRepo()
	k := &kafka.MockProducer{}
	return repo, NewCartService(repo, k, newFakeRedis()), NewCouponService(repo, k, newFakeRedis()), NewGiftCardService(repo, k, newFakeRedis())
}

func TestCartService_Flow(t *testing.T) {
	_, carts, _, _ := newCartCouponGift(t)
	ctx := context.Background()
	cart, err := carts.CreateCart(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, "ACTIVE", cart.Status)
	got, err := carts.GetCart(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, cart.ID, got.ID)

	item, err := carts.AddToCart(ctx, 7, &order_domain.CartItem{MenuItemID: 1, Quantity: 2, UnitPrice: decimal.NewFromInt(50)}, "add_test_1")
	require.NoError(t, err)
	assert.Equal(t, cart.ID, item.CartID)

	// AddToCart for new customer auto-creates cart
	item2, err := carts.AddToCart(ctx, 8, &order_domain.CartItem{MenuItemID: 2, Quantity: 1, UnitPrice: decimal.NewFromInt(10)}, "add_test_2")
	require.NoError(t, err)
	assert.NotZero(t, item2.CartID)

	require.NoError(t, carts.UpdateCartItem(ctx, 7, item.ID, 5, "update_1"))
	assert.Error(t, carts.UpdateCartItem(ctx, 7, 9999, 5, "update_2"))
	assert.ErrorIs(t, carts.UpdateCartItem(ctx, 9999, item.ID, 5, "update_3"), order_domain.ErrCartNotFound)

	sub, err := carts.GetCartSubtotal(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, decimal.NewFromInt(250), sub) // 5*50 after update (shared ptr)
	_, err = carts.GetCartSubtotal(ctx, 9999)
	assert.ErrorIs(t, err, order_domain.ErrCartNotFound)

	cw, items, err := carts.GetCartWithItems(ctx, 7)
	require.NoError(t, err)
	assert.Equal(t, cart.ID, cw.ID)
	assert.Len(t, items, 1)
	_, _, err = carts.GetCartWithItems(ctx, 9999)
	assert.ErrorIs(t, err, order_domain.ErrCartNotFound)

	assert.Error(t, carts.RemoveFromCart(ctx, 7, 9999, "remove_1"))
	require.NoError(t, carts.RemoveFromCart(ctx, 7, item.ID, "remove_2"))
	assert.ErrorIs(t, carts.RemoveFromCart(ctx, 9999, item.ID, "remove_3"), order_domain.ErrCartNotFound)

	require.NoError(t, carts.ClearCart(ctx, 7, "clear_1"))
	assert.ErrorIs(t, carts.ClearCart(ctx, 9999, "clear_2"), order_domain.ErrCartNotFound)

	// coupon on cart
	err = carts.ApplyCoupon(ctx, 7, "NOPE", "coupon_1")
	assert.Error(t, err) // coupon nil -> not found
	assert.ErrorIs(t, carts.ApplyCoupon(ctx, 9999, "X", "coupon_2"), order_domain.ErrCartNotFound)
	require.NoError(t, carts.RemoveCoupon(ctx, 7, "remove_coupon_1"))
	assert.ErrorIs(t, carts.RemoveCoupon(ctx, 9999, "remove_coupon_2"), order_domain.ErrCartNotFound)
}

func TestCartService_ApplyCouponBranchesAndMerge(t *testing.T) {
	repo, carts, coupons, _ := newCartCouponGift(t)
	ctx := context.Background()
	_, err := carts.CreateCart(ctx, 7)
	require.NoError(t, err)
	_, _ = carts.AddToCart(ctx, 7, &order_domain.CartItem{MenuItemID: 1, Quantity: 1, UnitPrice: decimal.NewFromInt(100)}, "add_cart_1")

	min := decimal.NewFromInt(1000)
	_, _ = coupons.CreateCoupon(ctx, &order_domain.Coupon{ID: 1, Code: "MIN", Active: true, DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(10), MinimumOrderAmount: &min, ValidFrom: time.Now().Add(-time.Hour), ValidUntil: time.Now().Add(time.Hour)})
	err = carts.ApplyCoupon(ctx, 7, "MIN", "coupon_cart_1")
	assert.ErrorContains(t, err, "minimum order")

	inactive := &order_domain.Coupon{ID: 2, Code: "OFF", Active: false, DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(10)}
	// create directly in repo (CouponService.CreateCoupon would succeed anyway)
	_, _ = repo.CreateCoupon(ctx, inactive)
	assert.ErrorContains(t, carts.ApplyCoupon(ctx, 7, "OFF", "coupon_cart_2"), "not active")

	_, _ = repo.CreateCoupon(ctx, &order_domain.Coupon{ID: 3, Code: "GOOD", Active: true, DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(10)})
	require.NoError(t, carts.ApplyCoupon(ctx, 7, "GOOD", "coupon_cart_3"))

	// MergeGuestCart: guest cart keyed by customer 0 in InMemory carts map? GetCart(guestCartID) looks up by customerID.
	// Create guest cart with CustomerID 0 via CreateCart repo directly, then store under key 555 via carts map hack:
	guest := &order_domain.Cart{ID: 555, CustomerID: 0, Status: "ACTIVE"}
	repo.carts[555] = guest
	_, _ = carts.AddToCart(ctx, 555, &order_domain.CartItem{MenuItemID: 9, Quantity: 1, UnitPrice: decimal.NewFromInt(5)}, "add_cart_2")
	// AddToCart calls GetCart(555) -> guest, adds item. Now merge 555 into 7.
	require.NoError(t, carts.MergeGuestCart(ctx, 7, 555))
	// guest cart deleted by DeleteCart (our fake)
	_, _, err = carts.GetCartWithItems(ctx, 555)
	assert.Error(t, err)
	assert.Error(t, carts.MergeGuestCart(ctx, 7, 9999)) // guest not found

	// not-a-guest: cart whose CustomerID != 0
	c2, _ := carts.CreateCart(ctx, 42)
	assert.ErrorContains(t, carts.MergeGuestCart(ctx, 7, 42), "not a guest")
	_ = c2
}

func TestCouponService_Flow(t *testing.T) {
	repo, _, coupons, _ := newCartCouponGift(t)
	ctx := context.Background()
	now := time.Now()
	valid := &order_domain.Coupon{ID: 1, Code: "SAVE10", DiscountType: "PERCENTAGE", DiscountValue: decimal.NewFromInt(10), Active: true, ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(time.Hour)}
	out, err := coupons.CreateCoupon(ctx, valid)
	require.NoError(t, err)
	assert.Equal(t, "SAVE10", out.Code)
	// duplicate
	_, err = coupons.CreateCoupon(ctx, &order_domain.Coupon{Code: "SAVE10"})
	assert.ErrorContains(t, err, "already exists")

	got, err := coupons.GetCoupon(ctx, "SAVE10")
	require.NoError(t, err)
	assert.Equal(t, int64(1), got.ID)
	require.NoError(t, coupons.UpdateCoupon(ctx, got))
	list, err := coupons.ListCoupons(ctx, order_domain.CouponFilter{})
	require.NoError(t, err)
	assert.Len(t, list, 1)

	// validate ok
	c, err := coupons.ValidateCoupon(ctx, "SAVE10", decimal.NewFromInt(500), 1)
	require.NoError(t, err)
	assert.Equal(t, "SAVE10", c.Code)
	// not found
	_, err = coupons.ValidateCoupon(ctx, "NOPE", decimal.NewFromInt(500), 1)
	assert.ErrorContains(t, err, "not found")

	// expired
	_, _ = repo.CreateCoupon(ctx, &order_domain.Coupon{ID: 2, Code: "EXP", Active: true, DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(5), ValidFrom: now.Add(-48 * time.Hour), ValidUntil: now.Add(-time.Hour)})
	_, err = coupons.ValidateCoupon(ctx, "EXP", decimal.NewFromInt(500), 1)
	assert.ErrorContains(t, err, "expired")
	// inactive
	_, _ = repo.CreateCoupon(ctx, &order_domain.Coupon{ID: 3, Code: "INACT", Active: false, ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(time.Hour)})
	_, err = coupons.ValidateCoupon(ctx, "INACT", decimal.NewFromInt(500), 1)
	assert.ErrorContains(t, err, "not active")
	// min amount
	minDec := decimal.NewFromInt(1000)
	_, _ = repo.CreateCoupon(ctx, &order_domain.Coupon{ID: 4, Code: "MINC", Active: true, MinimumOrderAmount: &minDec, ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(time.Hour)})
	_, err = coupons.ValidateCoupon(ctx, "MINC", decimal.NewFromInt(10), 1)
	assert.ErrorContains(t, err, "minimum")
	// usage limit
	lim := 1
	_, _ = repo.CreateCoupon(ctx, &order_domain.Coupon{ID: 5, Code: "LIM", Active: true, UsageLimit: &lim, UsedCount: 1, ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(time.Hour)})
	_, err = coupons.ValidateCoupon(ctx, "LIM", decimal.NewFromInt(500), 1)
	assert.ErrorContains(t, err, "usage limit reached")
	// per-user limit
	per := 1
	c6 := &order_domain.Coupon{ID: 6, Code: "PER", Active: true, PerUserLimit: &per, ValidFrom: now.Add(-time.Hour), ValidUntil: now.Add(time.Hour)}
	_, _ = repo.CreateCoupon(ctx, c6)
	repo.usages = append(repo.usages, &order_domain.CouponUsage{CouponID: 6, CustomerID: 99})
	_, err = coupons.ValidateCoupon(ctx, "PER", decimal.NewFromInt(500), 99)
	assert.ErrorContains(t, err, "per-user")
	// other customer ok
	_, err = coupons.ValidateCoupon(ctx, "PER", decimal.NewFromInt(500), 100)
	require.NoError(t, err)

	assert.NoError(t, coupons.ApplyCoupon(ctx, 1, 1, nil))
	n, err := coupons.GetCouponUsageCountByCustomer(ctx, 6, 99)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	n2, err := coupons.GetCouponUsageCount(ctx, 6)
	require.NoError(t, err)
	assert.Equal(t, 1, n2)

	assert.Equal(t, "50", coupons.CalculateDiscount(&order_domain.Coupon{DiscountType: "PERCENTAGE", DiscountValue: decimal.NewFromInt(10)}, decimal.NewFromInt(500)).String())
	assert.Equal(t, "500", coupons.CalculateDiscount(&order_domain.Coupon{DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(9999)}, decimal.NewFromInt(500)).String())
	assert.Equal(t, "40", coupons.CalculateDiscount(&order_domain.Coupon{DiscountType: "FIXED", DiscountValue: decimal.NewFromInt(40)}, decimal.NewFromInt(500)).String())
	assert.Equal(t, "0", coupons.CalculateDiscount(&order_domain.Coupon{DiscountType: "X"}, decimal.NewFromInt(500)).String())

	require.NoError(t, coupons.DeleteCoupon(ctx, 1))
}

func TestGiftCardService_Flow(t *testing.T) {
	_, _, _, gifts := newCartCouponGift(t)
	ctx := context.Background()
	g, err := gifts.CreateGiftCard(ctx, &order_domain.GiftCard{Balance: decimal.NewFromInt(200), Amount: decimal.NewFromInt(200), Status: "ACTIVE"})
	require.NoError(t, err)
	assert.NotEmpty(t, g.Code) // generated
	g2, err := gifts.CreateGiftCard(ctx, &order_domain.GiftCard{Code: "FIXED1", Balance: decimal.NewFromInt(50)})
	require.NoError(t, err)
	assert.Equal(t, "FIXED1", g2.Code)

	bal, err := gifts.GetBalance(ctx, "FIXED1")
	require.NoError(t, err)
	assert.Equal(t, decimal.NewFromInt(50), *bal)
	_, err = gifts.GetBalance(ctx, "NOPE")
	assert.ErrorContains(t, err, "not found")

	got, err := gifts.GetGiftCard(ctx, "FIXED1")
	require.NoError(t, err)
	assert.Equal(t, decimal.NewFromInt(50), got.Balance)

	_, err = gifts.RedeemGiftCard(ctx, "FIXED1", 1)
	require.NoError(t, err)
	_, err = gifts.RedeemGiftCard(ctx, "NOPE", 1)
	assert.Error(t, err)

	_, err = gifts.CreateGiftOrder(ctx, &order_domain.GiftOrder{OrderID: 1})
	require.NoError(t, err) // InMemory stub returns g
}

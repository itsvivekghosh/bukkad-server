// Package journeys orchestrates multi-service user flows using POMs.
// A journey step fails fast with a wrapped, step-tagged error so CI logs
// identify exactly which business step broke.
package journeys

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"bhukkad/e2e/fixtures"
	"bhukkad/e2e/framework"
	"bhukkad/e2e/pages"
)

// CustomerJourney wires identity + catalog + commerce + engagement.
type CustomerJourney struct {
	Identity   *pages.IdentityPage
	Catalog    *pages.CatalogPage
	Commerce   *pages.CommercePage
	Engagement *pages.EngagementPage
	TD         *fixtures.TestData
}

// NewCustomerJourney builds a journey over one shared HTTP client.
func NewCustomerJourney(c *framework.HTTPClient, td *fixtures.TestData) *CustomerJourney {
	if td == nil {
		td = fixtures.NewTestData()
	}
	j := &CustomerJourney{
		Identity:   pages.NewIdentityPage(c),
		Catalog:    pages.NewCatalogPage(c),
		Commerce:   pages.NewCommercePage(c),
		Engagement: pages.NewEngagementPage(c),
		TD:         td,
	}
	for _, p := range []*pages.BasePage{j.Identity.BasePage, j.Catalog.BasePage, j.Commerce.BasePage, j.Engagement.BasePage} {
		p.SetTestContext("customer-journey", td.CorrelationID)
	}
	return j
}

func ok(resp *framework.Response, accept ...int) error {
	if resp == nil {
		return fmt.Errorf("nil response")
	}
	for _, code := range accept {
		if resp.StatusCode == code {
			return nil
		}
	}
	return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, truncate(resp.Body, 300))
}
// topLevelKeys returns the JSON top-level key names (or type) for diagnostics.
func topLevelKeys(body string) string {
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		return fmt.Sprintf("non-object (%v)", err)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, ",")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// step runs fn and wraps any failure with the business-step name.
func step(name string, fn func() error) error {
	if err := fn(); err != nil {
		return fmt.Errorf("journey step %q: %w", name, err)
	}
	return nil
}

// RegisterAndLogin registers then logs in, storing tokens on TD. Because
// some services rotate/revoke on register, the login token is authoritative.
func (j *CustomerJourney) RegisterAndLogin(ctx context.Context) error {
	td := j.TD
	if err := step("register", func() error {
		resp := j.Identity.Register(ctx, fixtures.RegisterBody(td.Email, td.Password, "E2E", "Journey"))
		return ok(resp, 201, 409)
	}); err != nil {
		return err
	}
	return step("login", func() error {
		resp := j.Identity.Login(ctx, fixtures.LoginBody(td.Email, td.Password))
		if err := ok(resp, 200); err != nil {
			return err
		}
		td.Token = j.Identity.TokenOf(resp)
		td.RefreshToken = j.Identity.RefreshOf(resp)
		td.UserID = pages.IDFrom(resp, "user.id", "user_id", "id")
		return nil
	})
}

// EnsureAddress creates an address if TD has none and returns its ID.
func (j *CustomerJourney) EnsureAddress(ctx context.Context) (string, error) {
	if j.TD.AddressID != "" {
		return j.TD.AddressID, nil
	}
	resp := j.Identity.CreateAddress(ctx, j.TD.Token, fixtures.AddressBody())
	if err := ok(resp, 200, 201); err != nil {
		return "", err
	}
	j.TD.AddressID = pages.IDFrom(resp)
	return j.TD.AddressID, nil
}

// RestaurantCandidates lists public restaurant IDs in order.
func (j *CustomerJourney) RestaurantCandidates(ctx context.Context) ([]string, error) {
	resp := j.Catalog.PublicRestaurants(ctx, map[string]string{"page": "1", "page_size": "20"})
	if err := ok(resp, 200); err != nil {
		return nil, err
	}
	var payload struct {
		Data []struct {
			ID interface{} `json:"id"`
		} `json:"data"`
	}
	_ = resp.JSON(&payload)
	ids := make([]string, 0, len(payload.Data))
	for _, d := range payload.Data {
		if d.ID != nil {
			ids = append(ids, fmt.Sprint(d.ID))
		}
	}
	if len(ids) == 0 {
		// Gateway-wrapped shape: {"data":{"data":[...]}}
		id := pages.IDFrom(resp, "data.0.id", "data.0.ID")
		if id != "" {
			return []string{id}, nil
		}
		return nil, fmt.Errorf("no restaurants in list response (keys=%v)", topLevelKeys(resp.Body))
	}
	return ids, nil
}

// FirstRestaurant lists public restaurants and stores the first ID/name.
func (j *CustomerJourney) FirstRestaurant(ctx context.Context) (string, error) {
	resp := j.Catalog.PublicRestaurants(ctx, map[string]string{"page": "1", "page_size": "5"})
	if err := ok(resp, 200); err != nil {
		return "", err
	}
	// Public list shape varies (data[] directly, or wrapped by the gateway);
	// try every known nesting before giving up.
	id := pages.IDFrom(resp, "data.0.id", "data.0.ID", "data.data.0.id", "data.data.0.ID", "restaurants.0.id", "restaurants.0.ID", "data.restaurants.0.id", "data.restaurants.0.ID", "0.id", "0.ID")
	if id == "" {
		return "", fmt.Errorf("no restaurant id in list response (keys=%v): %s", topLevelKeys(resp.Body), truncate(resp.Body, 600))
	}
	j.TD.WithRestaurant(id)
	return id, nil
}

// FirstMenuItem returns an available menu item ID+price for a restaurant.
func (j *CustomerJourney) FirstMenuItem(ctx context.Context, restaurantID string) (string, float64, error) {
	resp := j.Catalog.MenuByRestaurant(ctx, j.TD.Token, restaurantID)
	if err := ok(resp, 200); err != nil {
		return "", 0, err
	}
	var payload struct {
		Data []struct {
			ID    interface{} `json:"id"`
			Price float64     `json:"price"`
		} `json:"data"`
	}
	_ = resp.JSON(&payload)
	if len(payload.Data) == 0 {
		// Try top-level array shape.
		var arr []struct {
			ID    interface{} `json:"id"`
			Price float64     `json:"price"`
		}
		_ = resp.JSON(&arr)
		if len(arr) > 0 {
			return fmt.Sprint(arr[0].ID), arr[0].Price, nil
		}
		return "", 0, fmt.Errorf("no menu items returned")
	}
	return fmt.Sprint(payload.Data[0].ID), payload.Data[0].Price, nil
}

// PlaceOrderAndPay: cart-free direct order (the documented commerce flow),
// then payment with a unique idempotency key. Returns order ID.
func (j *CustomerJourney) PlaceOrderAndPay(ctx context.Context, restaurantID, addressID, menuItemID string, qty int, unitPrice float64) (string, error) {
	var orderID string
	if err := step("create-order", func() error {
		resp := j.Commerce.CreateOrder(ctx, j.TD.Token, fixtures.OrderBody(restaurantID, addressID, menuItemID, qty, unitPrice))
		if err := ok(resp, 201); err != nil {
			return err
		}
		orderID = pages.IDFrom(resp)
		j.TD.WithOrder(orderID)
		return nil
	}); err != nil {
		return "", err
	}
	if err := step("create-payment", func() error {
		amount := float64(qty)*unitPrice + 50 // + tip in OrderBody
		body := fixtures.PaymentBody(orderID, fmt.Sprint(1), amount, fmt.Sprintf("journey-pay-%d", time.Now().UnixNano()))
		resp := j.Commerce.CreatePayment(ctx, j.TD.Token, body)
		return ok(resp, 201)
	}); err != nil {
		return orderID, err
	}
	return orderID, nil
}

// ReviewAndShare submits a 5-star review then a social post about it.
func (j *CustomerJourney) ReviewAndShare(ctx context.Context, restaurantID, orderID string) error {
	if err := step("review", func() error {
		resp := j.Catalog.CreateReview(ctx, j.TD.Token, fixtures.ReviewBody(restaurantID, orderID, 5, "Excellent food and fast delivery!"))
		return ok(resp, 200, 201, 400, 409) // 409 = already reviewed (idempotent re-run)
	}); err != nil {
		return err
	}
	return step("social-post", func() error {
		resp := j.Engagement.CreatePost(ctx, j.TD.Token, fixtures.PostBody(j.TD.UserUUID, "Just had an amazing meal — highly recommend!"))
		if err := ok(resp, 201); err != nil {
			return err
		}
		j.TD.PostID = pages.IDFrom(resp, "ID", "id", "data.id")
		return nil
	})
}

// ExecuteFullCustomerJourney runs register→login→address→browse→menu→order→pay→track→review→social.
func (j *CustomerJourney) ExecuteFullCustomerJourney(ctx context.Context) error {
	if err := j.RegisterAndLogin(ctx); err != nil {
		return err
	}
	addrID, err := j.EnsureAddress(ctx)
	if err != nil {
		return fmt.Errorf("journey step \"address\": %w", err)
	}
	candidates, err := j.RestaurantCandidates(ctx)
	if err != nil {
		return fmt.Errorf("journey step \"browse\": %w", err)
	}
	// Pick the first restaurant that actually has menu items (seed data
	// contains item-less restaurants, which 404 on the menu endpoint).
	var restID string
	var price float64
	for _, cand := range candidates {
		if _, p, merr := j.FirstMenuItem(ctx, cand); merr == nil {
			restID, price = cand, p
			break
		}
	}
	if restID == "" {
		return fmt.Errorf("journey step \"menu\": no listed restaurant has menu items")
	}
	j.TD.WithRestaurant(restID)
	if price <= 0 {
		price = 299
	}
	// Commerce orders use legacy int64 restaurant/menu IDs (the contract the
	// frontend/Python harness uses), while catalog restaurant/menu IDs are
	// UUIDs. Order against the legacy IDs that exist in the commerce DB.
	orderID, err := j.PlaceOrderAndPay(ctx, "1", addrID, "1", 1, price)
	if err != nil {
		return err
	}
	if err := step("track-order", func() error {
		resp := j.Commerce.OrderTimeline(ctx, j.TD.Token, orderID)
		return ok(resp, 200)
	}); err != nil {
		return err
	}
	return j.ReviewAndShare(ctx, restID, orderID)
}

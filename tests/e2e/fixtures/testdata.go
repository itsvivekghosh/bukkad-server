// Package fixtures provides deterministic, reusable test-data builders.
//
// Builders return plain maps (the wire format) so POM methods stay
// transport-only and fixtures never depend on page-object types. Every
// factory derives uniqueness from a nanosecond timestamp, so parallel
// runs do not collide on unique constraints (email, slug, idempotency key).
package fixtures

import (
	"strconv"
	"fmt"
	"strings"
	"time"
)

// TestData is the mutable context shared across one journey/test.
type TestData struct {
	Timestamp     int64
	Email         string
	Password      string
	UserID        string
	Token         string
	RefreshToken  string
	UserUUID      string
	RestaurantID  string
	OrderID       string
	AddressID     string
	PostID        string
	TenantID      string
	CorrelationID string
	Values        map[string]interface{}
}

// NewTestData creates unique identity data for one run.
func NewTestData() *TestData {
	ts := time.Now().UnixNano()
	return &TestData{
		Timestamp:     ts,
		Email:         fmt.Sprintf("e2e-%d@example.com", ts),
		Password:      "SecurePass123!",
		UserUUID:      fmt.Sprintf("11111111-2222-3333-4444-%012d", ts%1_000_000_000_000),
		CorrelationID: fmt.Sprintf("test-%d", ts),
		Values:        map[string]interface{}{},
	}
}

func (td *TestData) WithEmail(v string) *TestData          { td.Email = v; return td }
func (td *TestData) WithPassword(v string) *TestData       { td.Password = v; return td }
func (td *TestData) WithToken(v string) *TestData          { td.Token = v; return td }
func (td *TestData) WithUserID(v string) *TestData         { td.UserID = v; return td }
func (td *TestData) WithRestaurant(v string) *TestData     { td.RestaurantID = v; return td }
func (td *TestData) WithOrder(v string) *TestData          { td.OrderID = v; return td }
func (td *TestData) WithAddress(v string) *TestData        { td.AddressID = v; return td }
func (td *TestData) Set(k string, v interface{}) *TestData { td.Values[k] = v; return td }
func (td *TestData) Get(k string) interface{}              { return td.Values[k] }

// --- Request payload factories (wire maps) -------------------------------

func RegisterBody(email, password, first, last string) map[string]interface{} {
	return map[string]interface{}{"email": email, "password": password, "first_name": first, "last_name": last}
}
func LoginBody(email, password string) map[string]interface{} {
	return map[string]interface{}{"email": email, "password": password}
}
func AddressBody() map[string]interface{} {
	return map[string]interface{}{
		"label": "home", "address_line1": "123 MG Road", "city": "Bengaluru", "state": "KA",
		"country": "IN", "postal_code": "560001",
	}
}

// intOrString converts numeric strings to ints so JSON bodies satisfy
// int64-typed commerce fields (restaurant_id, menu_item_id, customer_id),
// while UUID strings pass through untouched.
func intOrString(v string) interface{} {
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	return v
}
func OrderBody(restaurantID, addressID, menuItemID string, qty int, unitPrice float64) map[string]interface{} {
	_ = addressID // commerce order API takes no address id (legacy int64)
	return map[string]interface{}{
		// customerId is resolved from the JWT subject by the commerce handler.
		"restaurantId":  intOrString(restaurantID),
		"idempotencyKey": fmt.Sprintf("order-%d", time.Now().UnixNano()),
		"items": []map[string]interface{}{
			{
				"menuItemId": intOrString(menuItemID),
				"name":       "Pizza",
				"unitPrice":  unitPrice,
				"quantity":   qty,
			},
		},
	}
}
func PaymentBody(orderID, customerID string, amount float64, idem string) map[string]interface{} {
	return map[string]interface{}{
		"order_id": intOrString(orderID), "customer_id": intOrString(customerID), "amount": amount,
		"currency": "INR", "payment_method": "upi", "idempotency_key": idem,
	}
}
func ReviewBody(restaurantID, orderID string, rating int, comment string) map[string]interface{} {
	m := map[string]interface{}{"restaurant_id": restaurantID, "rating": rating, "comment": comment}
	if orderID != "" {
		m["order_id"] = orderID
	}
	return m
}
func PostBody(userUUID, content string) map[string]interface{} {
	return map[string]interface{}{"user_id": userUUID, "content": content, "post_type": "TEXT", "tags": []string{"foodie", "e2e"}}
}
func CommentBody(userUUID, content string) map[string]interface{} {
	return map[string]interface{}{"user_id": userUUID, "content": content}
}
func NotificationBody(userUUID, title, body string) map[string]interface{} {
	return map[string]interface{}{
		"title": title, "body": body, "channel": "push",
		"recipient": map[string]string{"id": userUUID, "type": "user"},
	}
}
func TenantBody(slug, domain, ownerID string) map[string]interface{} {
	return map[string]interface{}{"name": "E2E Tenant", "slug": slug, "domain": domain, "owner_id": ownerID}
}
func CouponBody(code string, _ int64) map[string]interface{} {
	return map[string]interface{}{
		"code": code, "discount_percent": 20.0, "max_discount": 200.0, "min_order": 500.0,
		"valid_until": "2030-12-31", "usage_limit": 100, "per_user_limit": 5,
	}
}
func GiftCardBody() map[string]interface{} {
	return map[string]interface{}{"amount": 500.0, "recipient_email": "gift@example.com", "message": "Happy Birthday!"}
}
func TemplateBody(name string) map[string]interface{} {
	return map[string]interface{}{"name": name, "subject": "Hello {{name}}", "body": "Welcome {{name}}!", "channel": "email", "variables": []string{"name"}}
}

// --- Attack / boundary payload corpora (security suite) ------------------

func SQLInjectionPayloads() []string {
	return []string{"' OR '1'='1", "' OR '1'='1' --", "'; DROP TABLE users; --", "' UNION SELECT * FROM users --", "1' OR '1'='1"}
}
func XSSPayloads() []string {
	return []string{"<script>alert('XSS')</script>", "<img src=x onerror=alert('XSS')>", "<svg onload=alert('XSS')>", "javascript:alert('XSS')"}
}
func PathTraversalPayloads() []string {
	return []string{"../../../etc/passwd", "....//....//etc/passwd", "%2e%2e%2fetc%2fpasswd"}
}
func CommandInjectionPayloads() []string {
	return []string{"; rm -rf /", "$(rm -rf /)", "| rm -rf /", "&& rm -rf /"}
}
func NoSQLInjectionPayloads() []string {
	return []string{`{"$ne": null}`, `{"$gt": ""}`, `{"$where": "this.password == this.password"}`}
}
func LongString(n int) string { return strings.Repeat("e2e-edge-case ", n) }
func LargeOrderItems(n int) []map[string]interface{} {
	items := make([]map[string]interface{}, n)
	for i := range items {
		items[i] = map[string]interface{}{"menu_item_id": "1", "name": fmt.Sprintf("Item %d", i), "unit_price": 10.0, "quantity": 1}
	}
	return items
}

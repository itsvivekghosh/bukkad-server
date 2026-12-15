package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func queryEscape(s string) string {
	return url.QueryEscape(s)
}

type httpToolClient struct {
	baseURL string
	token   string
	client  *http.Client
}

func (c *httpToolClient) do(ctx context.Context, method, path string, body interface{}) (interface{}, error) {
	if strings.TrimSpace(c.baseURL) == "" {
		return nil, fmt.Errorf("service base URL not configured")
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.baseURL, "/")+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	client := c.client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second, Transport: platformhttp.GetSharedTransport()}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream status %d: %s", resp.StatusCode, string(data))
	}
	var decoded interface{}
	if len(data) == 0 {
		return map[string]interface{}{}, nil
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("decode upstream response: %w", err)
	}
	return decoded, nil
}

// CommerceOrderClient adapts commerce-service endpoints for AI tools.
type CommerceOrderClient struct{ httpToolClient }

func NewCommerceOrderClient(baseURL, token string) *CommerceOrderClient {
	return &CommerceOrderClient{httpToolClient{baseURL: baseURL, token: token}}
}

func (c *CommerceOrderClient) GetOrderDetails(ctx context.Context, orderID string) (interface{}, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/orders/"+orderID, nil)
}

func (c *CommerceOrderClient) RefundPayment(ctx context.Context, paymentID string, amount float64, reason string) (interface{}, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/payments/"+paymentID+"/refund", map[string]interface{}{
		"amount": fmt.Sprintf("%.2f", amount),
		"reason": reason,
	})
}

// GetDeliveryTruth returns the delivery truth view for an order from the
// commerce delivery-truth alias endpoint.
func (c *CommerceOrderClient) GetDeliveryTruth(ctx context.Context, orderID string) (interface{}, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/delivery/truth/"+orderID, nil)
}

// ValidateCoupon validates a coupon code against a subtotal via the
// commerce coupon endpoint.
func (c *CommerceOrderClient) ValidateCoupon(ctx context.Context, code string, subtotal float64) (interface{}, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/coupons/validate", map[string]interface{}{
		"code":     code,
		"subtotal": subtotal,
	})
}

// CatalogClient adapts catalog-service endpoints for AI tools (menu lookup
// and restaurant search).
type CatalogClient struct{ httpToolClient }

func NewCatalogClient(baseURL, token string) *CatalogClient {
	return &CatalogClient{httpToolClient{baseURL: baseURL, token: token}}
}

func (c *CatalogClient) GetMenuItem(ctx context.Context, menuItemID string) (interface{}, error) {
	return c.do(ctx, http.MethodGet, "/api/v1/menu/items/"+menuItemID, nil)
}

func (c *CatalogClient) SearchMenuItems(ctx context.Context, query string, limit int) (interface{}, error) {
	if limit <= 0 {
		limit = 20
	}
	path := fmt.Sprintf("/api/v1/menu/items/search?q=%s&limit=%d", queryEscape(query), limit)
	return c.do(ctx, http.MethodGet, path, nil)
}

func (c *CatalogClient) SearchRestaurants(ctx context.Context, query string) (interface{}, error) {
	path := "/api/v1/restaurants?query=" + queryEscape(query)
	return c.do(ctx, http.MethodGet, path, nil)
}

// SupportTicketHTTPClient creates tickets through the engagement support API.
type SupportTicketHTTPClient struct{ httpToolClient }

func NewSupportTicketHTTPClient(baseURL, token string) *SupportTicketHTTPClient {
	return &SupportTicketHTTPClient{httpToolClient{baseURL: baseURL, token: token}}
}

func (c *SupportTicketHTTPClient) CreateSupportTicket(ctx context.Context, userID int64, subject string) (interface{}, error) {
	return c.do(ctx, http.MethodPost, "/api/v1/support/tickets", map[string]interface{}{
		"user_id": userID,
		"subject": subject,
	})
}

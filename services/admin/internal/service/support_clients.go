package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/client"
	"github.com/bhukkad/platform/middleware"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// OrderLookup is the subset of the order service the admin service depends on.
type OrderLookup interface {
	GetOrderCustomerID(ctx context.Context, orderID string) (*uuid.UUID, error)
	GetOrderDetail(ctx context.Context, orderID string) (*model.OrderDetail, error)
}

// WalletCreditor issues wallet credits (e.g. dispute refunds).
type WalletCreditor interface {
	Credit(ctx context.Context, customerID uuid.UUID, amount decimal.Decimal, reference, reason string) error
}

// HTTPOrderLookup talks to the order service over HTTP.
type HTTPOrderLookup struct {
	BaseURL string
	Client  *http.Client
}

func NewHTTPOrderLookup(baseURL string) *HTTPOrderLookup {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "http://commerce:8080"
	}
	cbConfig := middleware.CreateCircuitBreakerConfigFromEnv("order-service")
	factory := client.NewHTTPClientFactory()
	httpClient := factory.CreateClient(client.ClientOptions{
		ServiceName: "order-service",
		Timeout:     5 * time.Second,
		CircuitBreaker: &cbConfig,
	})

	return &HTTPOrderLookup{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Client:  httpClient,
	}
}

func (c *HTTPOrderLookup) GetOrderCustomerID(ctx context.Context, orderID string) (*uuid.UUID, error) {
	detail, err := c.GetOrderDetail(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if detail == nil {
		return nil, nil
	}
	return detail.CustomerID, nil
}

func (c *HTTPOrderLookup) GetOrderDetail(ctx context.Context, orderID string) (*model.OrderDetail, error) {
	endpoint := c.BaseURL + "/api/v1/orders/" + url.PathEscape(orderID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("order lookup: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("order lookup: unexpected status %d", resp.StatusCode)
	}

	var detail model.OrderDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, fmt.Errorf("order lookup: decode: %w", err)
	}
	return &detail, nil
}

// HTTPWalletCreditor talks to the wallet service over HTTP.
type HTTPWalletCreditor struct {
	BaseURL string
	Client  *http.Client
}

func NewHTTPWalletCreditor(baseURL string) *HTTPWalletCreditor {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "http://commerce:8080"
	}
	cbConfig := middleware.CreateCircuitBreakerConfigFromEnv("wallet-service")
	factory := client.NewHTTPClientFactory()
	httpClient := factory.CreateClient(client.ClientOptions{
		ServiceName: "wallet-service",
		Timeout:     5 * time.Second,
		CircuitBreaker: &cbConfig,
	})

	return &HTTPWalletCreditor{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Client:  httpClient,
	}
}

func (c *HTTPWalletCreditor) Credit(ctx context.Context, customerID uuid.UUID, amount decimal.Decimal, reference, reason string) error {
	payload := map[string]interface{}{
		"customer_id": customerID.String(),
		"amount":      amount.String(),
		"reference":   reference,
		"reason":      reason,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := c.BaseURL + "/api/v1/wallet/credits"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.Client.Do(req)
	if err != nil {
		return fmt.Errorf("wallet credit: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("wallet credit: unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	return nil
}
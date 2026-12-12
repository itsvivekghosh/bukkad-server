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

	"github.com/google/uuid"
)

// StatusError carries a downstream HTTP status so handlers can propagate
// it (e.g. 429) instead of collapsing everything to 500.
type StatusError struct {
	Code int
	Body string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("identity service status %d: %s", e.Code, e.Body)
}

// IdentityMeshClient calls the identity service's internal admin endpoints.
type IdentityMeshClient struct {
	BaseURL string
	Token   string
	Client  *http.Client
}

func NewIdentityMeshClient(baseURL, token string) *IdentityMeshClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "http://identity:8080"
	}
	return &IdentityMeshClient{BaseURL: strings.TrimRight(baseURL, "/"), Token: token, Client: &http.Client{Timeout: 10 * time.Second}}
}

func (c *IdentityMeshClient) do(ctx context.Context, method, path string, body interface{}) (map[string]interface{}, error) {
	if c == nil || strings.TrimSpace(c.BaseURL) == "" {
		return nil, fmt.Errorf("identity service not configured")
	}
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("X-Service-Token", c.Token)
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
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
		return nil, &StatusError{Code: resp.StatusCode, Body: string(data)}
	}
	var decoded map[string]interface{}
	if len(data) == 0 {
		return map[string]interface{}{}, nil
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		var arr []interface{}
		if err2 := json.Unmarshal(data, &arr); err2 == nil {
			return map[string]interface{}{"data": arr}, nil
		}
		return nil, fmt.Errorf("decode identity response: %w", err)
	}
	return decoded, nil
}

func (c *IdentityMeshClient) VerifyUser(ctx context.Context, userID uuid.UUID, expectedRole string) error {
	path := "/api/v1/internal/admin/users/" + url.PathEscape(userID.String()) + "/verify"
	if expectedRole != "" {
		path += "?expectedRole=" + url.QueryEscape(expectedRole)
	}
	_, err := c.do(ctx, http.MethodPut, path, nil)
	return err
}

func (c *IdentityMeshClient) ActivateUser(ctx context.Context, userID uuid.UUID) error {
	_, err := c.do(ctx, http.MethodPut, "/api/v1/internal/admin/users/"+url.PathEscape(userID.String())+"/activate", nil)
	return err
}

func (c *IdentityMeshClient) DeactivateUser(ctx context.Context, userID uuid.UUID) error {
	_, err := c.do(ctx, http.MethodPut, "/api/v1/internal/admin/users/"+url.PathEscape(userID.String())+"/deactivate", nil)
	return err
}

func (c *IdentityMeshClient) EraseUser(ctx context.Context, userID uuid.UUID) error {
	_, err := c.do(ctx, http.MethodPost, "/api/v1/internal/admin/users/"+url.PathEscape(userID.String())+"/erase", map[string]interface{}{})
	return err
}

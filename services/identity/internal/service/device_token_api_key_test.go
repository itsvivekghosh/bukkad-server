package service

import (
	"context"
	"testing"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

// MockDeviceTokenRepository for testing
type MockDeviceTokenRepository struct {
	tokens map[int64]*entity.DeviceToken
	byToken map[string]*entity.DeviceToken
	byUserID map[int64][]*entity.DeviceToken
	nextID int64
}

func NewMockDeviceTokenRepository() *MockDeviceTokenRepository {
	return &MockDeviceTokenRepository{
		tokens:   make(map[int64]*entity.DeviceToken),
		byToken:  make(map[string]*entity.DeviceToken),
		byUserID: make(map[int64][]*entity.DeviceToken),
	}
}

func (r *MockDeviceTokenRepository) Create(ctx context.Context, dt *entity.DeviceToken) error {
	r.nextID++
	dt.ID = r.nextID
	now := time.Now().UTC()
	if dt.CreatedAt.IsZero() { dt.CreatedAt = now }
	dt.UpdatedAt = now
	r.tokens[dt.ID] = dt
	r.byToken[dt.Token] = dt
	r.byUserID[dt.UserID] = append(r.byUserID[dt.UserID], dt)
	return nil
}

func (r *MockDeviceTokenRepository) FindByID(ctx context.Context, id int64) (*entity.DeviceToken, error) {
	if dt, ok := r.tokens[id]; ok {
		return dt, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockDeviceTokenRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.DeviceToken, error) {
	if tokens, ok := r.byUserID[userID]; ok {
		result := make([]*entity.DeviceToken, len(tokens))
		copy(result, tokens)
		return result, nil
	}
	return nil, nil
}

func (r *MockDeviceTokenRepository) FindByToken(ctx context.Context, token string) (*entity.DeviceToken, error) {
	if dt, ok := r.byToken[token]; ok {
		return dt, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockDeviceTokenRepository) Update(ctx context.Context, dt *entity.DeviceToken) error {
	if _, ok := r.tokens[dt.ID]; !ok {
		return repository.ErrNotFound
	}
	dt.UpdatedAt = time.Now().UTC()
	r.tokens[dt.ID] = dt
	r.byToken[dt.Token] = dt
	return nil
}

func (r *MockDeviceTokenRepository) Delete(ctx context.Context, id int64) error {
	if dt, ok := r.tokens[id]; ok {
		delete(r.byToken, dt.Token)
		delete(r.tokens, id)
		return nil
	}
	return repository.ErrNotFound
}

// MockApiKeyRepository for testing
type MockApiKeyRepository struct {
	keys    map[int64]*entity.ApiKey
	byPrefix map[string]*entity.ApiKey
	byUserID map[int64][]*entity.ApiKey
	nextID   int64
}

func NewMockApiKeyRepository() *MockApiKeyRepository {
	return &MockApiKeyRepository{
		keys:     make(map[int64]*entity.ApiKey),
		byPrefix: make(map[string]*entity.ApiKey),
		byUserID: make(map[int64][]*entity.ApiKey),
	}
}

func (r *MockApiKeyRepository) Create(ctx context.Context, ak *entity.ApiKey) error {
	r.nextID++
	ak.ID = r.nextID
	now := time.Now().UTC()
	if ak.CreatedAt.IsZero() { ak.CreatedAt = now }
	ak.UpdatedAt = now
	r.keys[ak.ID] = ak
	r.byPrefix[ak.Prefix] = ak
	r.byUserID[ak.UserID] = append(r.byUserID[ak.UserID], ak)
	return nil
}

func (r *MockApiKeyRepository) FindByID(ctx context.Context, id int64) (*entity.ApiKey, error) {
	if ak, ok := r.keys[id]; ok {
		return ak, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockApiKeyRepository) FindByPrefix(ctx context.Context, prefix string) (*entity.ApiKey, error) {
	if ak, ok := r.byPrefix[prefix]; ok {
		return ak, nil
	}
	return nil, repository.ErrNotFound
}

func (r *MockApiKeyRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.ApiKey, error) {
	if keys, ok := r.byUserID[userID]; ok {
		result := make([]*entity.ApiKey, len(keys))
		copy(result, keys)
		return result, nil
	}
	return nil, nil
}

func (r *MockApiKeyRepository) Update(ctx context.Context, ak *entity.ApiKey) error {
	if _, ok := r.keys[ak.ID]; !ok {
		return repository.ErrNotFound
	}
	ak.UpdatedAt = time.Now().UTC()
	r.keys[ak.ID] = ak
	return nil
}

func (r *MockApiKeyRepository) Revoke(ctx context.Context, id int64) error {
	if ak, ok := r.keys[id]; ok {
		now := time.Now().UTC()
		ak.RevokedAt = &now
		ak.IsActive = false
		return nil
	}
	return repository.ErrNotFound
}

func TestDeviceTokenService(t *testing.T) {
	repo := NewMockDeviceTokenRepository()
	svc := NewDeviceTokenService(repo)

	// Test RegisterDeviceToken
	dt, err := svc.RegisterDeviceToken(context.Background(), RegisterDeviceTokenRequest{
		UserID:   123,
		Token:    "device-token-123",
		Platform: "ios",
	})
	if err != nil {
		t.Fatalf("failed to register device token: %v", err)
	}
	if dt.UserID != 123 {
		t.Fatalf("expected user ID 123, got %d", dt.UserID)
	}
	if dt.Token != "device-token-123" {
		t.Fatalf("expected token device-token-123, got %s", dt.Token)
	}
	if dt.Platform != "ios" {
		t.Fatalf("expected platform ios, got %s", dt.Platform)
	}
	if !dt.IsActive {
		t.Fatal("expected device token to be active")
	}

	// Test duplicate token registration (should update)
	dt2, err := svc.RegisterDeviceToken(context.Background(), RegisterDeviceTokenRequest{
		UserID:   123,
		Token:    "device-token-123",
		Platform: "android",
	})
	if err != nil {
		t.Fatalf("failed to register duplicate device token: %v", err)
	}
	if dt2.Platform != "android" {
		t.Fatalf("expected platform android, got %s", dt2.Platform)
	}

	// Test invalid platform
	_, err = svc.RegisterDeviceToken(context.Background(), RegisterDeviceTokenRequest{
		UserID:   123,
		Token:    "device-token-456",
		Platform: "windows",
	})
	if err == nil {
		t.Fatal("expected error for invalid platform")
	}

	// Test GetDeviceTokens
	tokens, err := svc.GetDeviceTokens(context.Background(), 123)
	if err != nil {
		t.Fatalf("failed to get device tokens: %v", err)
	}
	if len(tokens) != 1 {
		t.Fatalf("expected 1 device token, got %d", len(tokens))
	}

	// Test UpdateDeviceToken
	updated, err := svc.UpdateDeviceToken(context.Background(), dt.ID, UpdateDeviceTokenRequest{
		IsActive: boolPtr(false),
	})
	if err != nil {
		t.Fatalf("failed to update device token: %v", err)
	}
	if updated.IsActive {
		t.Fatal("expected device token to be inactive")
	}

	// Test DeleteDeviceToken
	err = svc.DeleteDeviceToken(context.Background(), dt.ID)
	if err != nil {
		t.Fatalf("failed to delete device token: %v", err)
	}

	// Test DeactivateUserTokens
	svc.RegisterDeviceToken(context.Background(), RegisterDeviceTokenRequest{
		UserID:   123,
		Token:    "device-token-789",
		Platform: "ios",
	})
	err = svc.DeactivateUserTokens(context.Background(), 123)
	if err != nil {
		t.Fatalf("failed to deactivate user tokens: %v", err)
	}

	// Verify all tokens are inactive
	tokens, _ = svc.GetDeviceTokens(context.Background(), 123)
	for _, dt := range tokens {
		if dt.IsActive {
			t.Fatal("expected all tokens to be inactive")
		}
	}

	// Register a new active token for push notification test
	svc.RegisterDeviceToken(context.Background(), RegisterDeviceTokenRequest{
		UserID:   123,
		Token:    "active-token-for-push",
		Platform: "ios",
	})

	// Test SendPushNotification
	err = svc.SendPushNotification(context.Background(), 123, NotificationPayload{
		Title: "Test Notification",
		Body:  "This is a test",
	})
	if err != nil {
		t.Fatalf("failed to send push notification: %v", err)
	}
}

func TestApiKeyService(t *testing.T) {
	repo := NewMockApiKeyRepository()
	svc := NewApiKeyService(repo)

	// Test CreateApiKey
	resp, err := svc.CreateApiKey(context.Background(), CreateApiKeyRequest{
		UserID:   123,
		Name:     "Test Key",
		Scopes:   []string{"read", "write"},
	})
	if err != nil {
		t.Fatalf("failed to create API key: %v", err)
	}
	if resp.APIKey == "" {
		t.Fatal("expected non-empty API key")
	}
	if resp.Name != "Test Key" {
		t.Fatalf("expected name Test Key, got %s", resp.Name)
	}
	if resp.Prefix == "" {
		t.Fatal("expected non-empty prefix")
	}
	if len(resp.Scopes) != 2 {
		t.Fatalf("expected 2 scopes, got %d", len(resp.Scopes))
	}

	// Test duplicate name
	_, err = svc.CreateApiKey(context.Background(), CreateApiKeyRequest{
		UserID: 123,
		Name:   "Test Key",
	})
	if err == nil {
		t.Fatal("expected error for duplicate API key name")
	}

	// Test ValidateApiKey
	ak, err := svc.ValidateApiKey(context.Background(), resp.APIKey)
	if err != nil {
		t.Fatalf("failed to validate API key: %v", err)
	}
	if ak.UserID != 123 {
		t.Fatalf("expected user ID 123, got %d", ak.UserID)
	}
	if !ak.IsActive {
		t.Fatal("expected API key to be active")
	}

	// Test CheckScope
	if !svc.CheckScope(ak, "read") {
		t.Fatal("expected read scope to be valid")
	}
	if !svc.CheckScope(ak, "write") {
		t.Fatal("expected write scope to be valid")
	}
	if svc.CheckScope(ak, "admin") {
		t.Fatal("expected admin scope to be invalid")
	}

	// Test GetUserApiKeys
	keys, err := svc.GetUserApiKeys(context.Background(), 123)
	if err != nil {
		t.Fatalf("failed to get user API keys: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("expected 1 API key, got %d", len(keys))
	}

	// Test RevokeApiKey
	err = svc.RevokeApiKey(context.Background(), 123, resp.ID)
	if err != nil {
		t.Fatalf("failed to revoke API key: %v", err)
	}

	// Verify key is revoked
	_, err = svc.ValidateApiKey(context.Background(), resp.APIKey)
	if err == nil {
		t.Fatal("expected error for revoked API key")
	}

	// Test UpdateApiKey
	resp2, err := svc.CreateApiKey(context.Background(), CreateApiKeyRequest{
		UserID: 123,
		Name:   "Update Test",
	})
	if err != nil {
		t.Fatalf("failed to create API key: %v", err)
	}

	updated, err := svc.UpdateApiKey(context.Background(), 123, resp2.ID, UpdateApiKeyRequest{
		Name: strPtr("Updated Name"),
	})
	if err != nil {
		t.Fatalf("failed to update API key: %v", err)
	}
	if updated.Name != "Updated Name" {
		t.Fatalf("expected name Updated Name, got %s", updated.Name)
	}
}

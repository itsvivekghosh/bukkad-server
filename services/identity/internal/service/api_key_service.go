package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

var (
	ErrApiKeyNotFound     = errors.New("API key not found")
	ErrApiKeyRevoked      = errors.New("API key has been revoked")
	ErrApiKeyExpired      = errors.New("API key has expired")
	ErrApiKeyInactive     = errors.New("API key is inactive")
	ErrInvalidApiKey      = errors.New("invalid API key")
	ErrApiKeyScopeMissing = errors.New("API key missing required scope")
	ErrDuplicateApiKey    = errors.New("API key with this name already exists")
	ErrInvalidApiKeyFormat = errors.New("invalid API key format")
)

// ApiKeyService manages API keys for programmatic access.
type ApiKeyService struct {
	repo repository.ApiKeyRepository
}

func NewApiKeyService(repo repository.ApiKeyRepository) *ApiKeyService {
	return &ApiKeyService{repo: repo}
}

// CreateApiKey creates a new API key for a user.
func (s *ApiKeyService) CreateApiKey(ctx context.Context, req CreateApiKeyRequest) (*CreateApiKeyResponse, error) {
	// Check if user already has an API key with this name
	existing, err := s.repo.FindByUserID(ctx, req.UserID)
	if err == nil {
		for _, ak := range existing {
			if strings.EqualFold(ak.Name, req.Name) {
				return nil, ErrDuplicateApiKey
			}
		}
	}

	// Generate raw key (returned only once)
	rawKey := generateApiKey()
	keyHash := sha256Hex(rawKey)
	prefix := rawKey[:8]

	// Default scopes if not provided
	scopes := req.Scopes
	if len(scopes) == 0 {
		scopes = []string{"read"}
	}

	ak := &entity.ApiKey{
		UserID:    req.UserID,
		KeyHash:   keyHash,
		Prefix:    prefix,
		Name:      req.Name,
		Scopes:    strings.Join(scopes, ","),
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if req.ExpiresAt != nil {
		ak.ExpiresAt = req.ExpiresAt
	}

	if err := s.repo.Create(ctx, ak); err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	return &CreateApiKeyResponse{
		APIKey:    rawKey, // Only returned once!
		ID:        ak.ID,
		Name:      ak.Name,
		Prefix:    ak.Prefix,
		Scopes:    scopes,
		ExpiresAt: ak.ExpiresAt,
		CreatedAt: ak.CreatedAt,
	}, nil
}

// ValidateApiKey validates an API key and returns the key if valid.
func (s *ApiKeyService) ValidateApiKey(ctx context.Context, rawKey string) (*entity.ApiKey, error) {
	if len(rawKey) < 9 {
		return nil, ErrInvalidApiKeyFormat
	}

	prefix := rawKey[:8]
	keyHash := sha256Hex(rawKey)

	ak, err := s.repo.FindByPrefix(ctx, prefix)
	if err != nil {
		return nil, ErrInvalidApiKey
	}

	// Verify hash
	if ak.KeyHash != keyHash {
		return nil, ErrInvalidApiKey
	}

	// Check if active
	if !ak.IsActive {
		return nil, ErrApiKeyInactive
	}

	// Check if revoked
	if ak.RevokedAt != nil {
		return nil, ErrApiKeyRevoked
	}

	// Check expiration
	if ak.ExpiresAt != nil && time.Now().UTC().After(*ak.ExpiresAt) {
		return nil, ErrApiKeyExpired
	}

	return ak, nil
}

// CheckScope checks if an API key has the required scope.
func (s *ApiKeyService) CheckScope(ak *entity.ApiKey, requiredScope string) bool {
	scopes := strings.Split(ak.Scopes, ",")
	for _, scope := range scopes {
		if strings.TrimSpace(scope) == requiredScope || strings.TrimSpace(scope) == "admin" {
			return true
		}
	}
	return false
}

// GetUserApiKeys returns all API keys for a user (without raw keys).
func (s *ApiKeyService) GetUserApiKeys(ctx context.Context, userID int64) ([]*ApiKeyInfo, error) {
	keys, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var result []*ApiKeyInfo
	for _, ak := range keys {
		result = append(result, &ApiKeyInfo{
			ID:        ak.ID,
			Name:      ak.Name,
			Prefix:    ak.Prefix,
			Scopes:    strings.Split(ak.Scopes, ","),
			IsActive:  ak.IsActive,
			ExpiresAt: ak.ExpiresAt,
			CreatedAt: ak.CreatedAt,
			RevokedAt: ak.RevokedAt,
		})
	}

	return result, nil
}

// RevokeApiKey revokes an API key.
func (s *ApiKeyService) RevokeApiKey(ctx context.Context, userID int64, keyID int64) error {
	ak, err := s.repo.FindByID(ctx, keyID)
	if err != nil {
		return ErrApiKeyNotFound
	}

	// Verify ownership
	if ak.UserID != userID {
		return ErrApiKeyNotFound
	}

	if err := s.repo.Revoke(ctx, keyID); err != nil {
		return fmt.Errorf("failed to revoke API key: %w", err)
	}

	return nil
}

// UpdateApiKey updates an API key's metadata.
func (s *ApiKeyService) UpdateApiKey(ctx context.Context, userID int64, keyID int64, req UpdateApiKeyRequest) (*ApiKeyInfo, error) {
	ak, err := s.repo.FindByID(ctx, keyID)
	if err != nil {
		return nil, ErrApiKeyNotFound
	}

	if ak.UserID != userID {
		return nil, ErrApiKeyNotFound
	}

	if req.Name != nil {
		ak.Name = *req.Name
	}
	if req.Scopes != nil {
		ak.Scopes = strings.Join(req.Scopes, ",")
	}
	if req.IsActive != nil {
		ak.IsActive = *req.IsActive
	}
	if req.ExpiresAt != nil {
		ak.ExpiresAt = req.ExpiresAt
	}

	ak.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, ak); err != nil {
		return nil, fmt.Errorf("failed to update API key: %w", err)
	}

	return &ApiKeyInfo{
		ID:        ak.ID,
		Name:      ak.Name,
		Prefix:    ak.Prefix,
		Scopes:    strings.Split(ak.Scopes, ","),
		IsActive:  ak.IsActive,
		ExpiresAt: ak.ExpiresAt,
		CreatedAt: ak.CreatedAt,
		RevokedAt: ak.RevokedAt,
	}, nil
}

// Request/Response types
type CreateApiKeyRequest struct {
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Scopes    []string  `json:"scopes,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type CreateApiKeyResponse struct {
	APIKey    string     `json:"api_key"` // Only returned once!
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type UpdateApiKeyRequest struct {
	Name      *string     `json:"name,omitempty"`
	Scopes    []string    `json:"scopes,omitempty"`
	IsActive  *bool       `json:"is_active,omitempty"`
	ExpiresAt *time.Time  `json:"expires_at,omitempty"`
}

type ApiKeyInfo struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	Prefix    string     `json:"prefix"`
	Scopes    []string   `json:"scopes"`
	IsActive  bool       `json:"is_active"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
}

func generateApiKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func sha256Hex(value string) string {
	hash := sha256.Sum256([]byte(value))
	return hex.EncodeToString(hash[:])
}
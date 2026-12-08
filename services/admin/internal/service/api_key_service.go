package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ApiKeyService struct {
	db         *database.Pool
	apiKeyRepo *repository.ApiKeyRepository
	logger     *zap.Logger
}

func NewApiKeyService(
	db *database.Pool,
	apiKeyRepo *repository.ApiKeyRepository,
	logger *zap.Logger,
) *ApiKeyService {
	return &ApiKeyService{
		db:         db,
		apiKeyRepo: apiKeyRepo,
		logger:     logger,
	}
}

func (s *ApiKeyService) CreateApiKey(ctx context.Context, req *model.APIKeyRequest) (*model.APIKey, string, error) {
	rawKey := s.generateApiKey()
	keyHash := s.hashApiKey(rawKey)
	prefix := rawKey[:8]

	permissionsJSON, _ := json.Marshal(req.Permissions)

	apiKey := &entity.ApiKey{
		ID:          uuid.New(),
		Name:        req.Name,
		KeyHash:     keyHash,
		Prefix:      prefix,
		Permissions: string(permissionsJSON),
		ExpiresAt:   req.ExpiresAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.apiKeyRepo.CreateApiKey(ctx, apiKey); err != nil {
		return nil, "", err
	}

	return &model.APIKey{
		ID:          apiKey.ID,
		Name:        apiKey.Name,
		Prefix:      apiKey.Prefix,
		Permissions: req.Permissions,
		ExpiresAt:   apiKey.ExpiresAt,
		CreatedAt:   apiKey.CreatedAt,
		UpdatedAt:   apiKey.UpdatedAt,
	}, rawKey, nil
}

func (s *ApiKeyService) ListApiKeys(ctx context.Context, filter model.APIKeyFilter) ([]*model.APIKey, int64, error) {
	name := ""
	if filter.Name != nil {
		name = *filter.Name
	}
	keys, total, err := s.apiKeyRepo.ListApiKeys(ctx, name, filter.Page, filter.PageSize)
	if err != nil {
		return nil, 0, err
	}

	var result []*model.APIKey
	for _, k := range keys {
		var permissions []string
		json.Unmarshal([]byte(k.Permissions), &permissions)
		result = append(result, &model.APIKey{
			ID:          k.ID,
			Name:        k.Name,
			Prefix:      k.Prefix,
			Permissions: permissions,
			ExpiresAt:   k.ExpiresAt,
			LastUsedAt:  k.LastUsedAt,
			CreatedAt:   k.CreatedAt,
			UpdatedAt:   k.UpdatedAt,
		})
	}
	return result, total, nil
}

func (s *ApiKeyService) ValidateApiKey(ctx context.Context, key string) (bool, *entity.ApiKey, error) {
	keyHash := s.hashApiKey(key)
	apiKey, err := s.apiKeyRepo.ValidateApiKey(ctx, keyHash)
	if err != nil {
		return false, nil, err
	}
	if apiKey == nil {
		return false, nil, nil
	}

	s.apiKeyRepo.UpdateLastUsed(ctx, apiKey.ID)
	return true, apiKey, nil
}

func (s *ApiKeyService) GetApiKey(ctx context.Context, id uuid.UUID) (*model.APIKey, error) {
	apiKey, err := s.apiKeyRepo.GetApiKeyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if apiKey == nil {
		return nil, fmt.Errorf("API key not found")
	}

	var permissions []string
	json.Unmarshal([]byte(apiKey.Permissions), &permissions)

	return &model.APIKey{
		ID:          apiKey.ID,
		Name:        apiKey.Name,
		Prefix:      apiKey.Prefix,
		Permissions: permissions,
		ExpiresAt:   apiKey.ExpiresAt,
		LastUsedAt:  apiKey.LastUsedAt,
		CreatedAt:   apiKey.CreatedAt,
		UpdatedAt:   apiKey.UpdatedAt,
	}, nil
}

func (s *ApiKeyService) UpdateApiKey(ctx context.Context, id uuid.UUID, req *model.APIKeyRequest) (*model.APIKey, error) {
	apiKey, err := s.apiKeyRepo.GetApiKeyByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if apiKey == nil {
		return nil, fmt.Errorf("API key not found")
	}

	permissionsJSON, _ := json.Marshal(req.Permissions)

	apiKey.Name = req.Name
	apiKey.Permissions = string(permissionsJSON)
	apiKey.ExpiresAt = req.ExpiresAt
	apiKey.UpdatedAt = time.Now()

	if err := s.apiKeyRepo.UpdateApiKey(ctx, apiKey); err != nil {
		return nil, err
	}

	return &model.APIKey{
		ID:          apiKey.ID,
		Name:        apiKey.Name,
		Prefix:      apiKey.Prefix,
		Permissions: req.Permissions,
		ExpiresAt:   apiKey.ExpiresAt,
		LastUsedAt:  apiKey.LastUsedAt,
		CreatedAt:   apiKey.CreatedAt,
		UpdatedAt:   apiKey.UpdatedAt,
	}, nil
}

func (s *ApiKeyService) DeleteApiKey(ctx context.Context, id uuid.UUID) error {
	return s.apiKeyRepo.DeleteApiKey(ctx, id)
}

func (s *ApiKeyService) generateApiKey() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return "bhk_" + hex.EncodeToString(bytes)
}

func (s *ApiKeyService) hashApiKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

package repository

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type TokenRepository struct {
	client *redis.Client
}

func NewTokenRepository(client *redis.Client) *TokenRepository {
	return &TokenRepository{client: client}
}

func (r *TokenRepository) StoreRefreshToken(ctx context.Context, token, userID string, ttl time.Duration) error {
	key := "refresh_token:" + token
	return r.client.Set(ctx, key, userID, ttl).Err()
}

func (r *TokenRepository) GetUserIDByRefreshToken(ctx context.Context, token string) (string, error) {
	key := "refresh_token:" + token
	return r.client.Get(ctx, key).Result()
}

func (r *TokenRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	key := "refresh_token:" + token
	return r.client.Del(ctx, key).Err()
}

func (r *TokenRepository) StoreAccessToken(ctx context.Context, token, userID string, ttl time.Duration) error {
	key := "access_token:" + token
	return r.client.Set(ctx, key, userID, ttl).Err()
}

func (r *TokenRepository) GetUserIDByAccessToken(ctx context.Context, token string) (string, error) {
	key := "access_token:" + token
	return r.client.Get(ctx, key).Result()
}

func (r *TokenRepository) DeleteAccessToken(ctx context.Context, token string) error {
	key := "access_token:" + token
	return r.client.Del(ctx, key).Err()
}

func (r *TokenRepository) StoreSession(ctx context.Context, sessionID string, data SessionData, ttl time.Duration) error {
	key := "session:" + sessionID
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, jsonData, ttl).Err()
}

func (r *TokenRepository) GetSession(ctx context.Context, sessionID string) (*SessionData, error) {
	key := "session:" + sessionID
	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var session SessionData
	if err := json.Unmarshal([]byte(data), &session); err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *TokenRepository) DeleteSession(ctx context.Context, sessionID string) error {
	key := "session:" + sessionID
	return r.client.Del(ctx, key).Err()
}

func (r *TokenRepository) StoreTOTPSecret(ctx context.Context, userID, secret string) error {
	key := "totp_secret:" + userID
	return r.client.Set(ctx, key, secret, 0).Err()
}

func (r *TokenRepository) GetTOTPSecret(ctx context.Context, userID string) (string, error) {
	key := "totp_secret:" + userID
	return r.client.Get(ctx, key).Result()
}

func (r *TokenRepository) DeleteTOTPSecret(ctx context.Context, userID string) error {
	key := "totp_secret:" + userID
	return r.client.Del(ctx, key).Err()
}

func (r *TokenRepository) StoreResetToken(ctx context.Context, token, userID string, ttl time.Duration) error {
	key := "reset_token:" + token
	return r.client.Set(ctx, key, userID, ttl).Err()
}

func (r *TokenRepository) GetUserIDByResetToken(ctx context.Context, token string) (string, error) {
	key := "reset_token:" + token
	return r.client.Get(ctx, key).Result()
}

func (r *TokenRepository) DeleteResetToken(ctx context.Context, token string) error {
	key := "reset_token:" + token
	return r.client.Del(ctx, key).Err()
}

func (r *TokenRepository) GetAllRefreshTokensForUser(ctx context.Context, userID string) ([]string, error) {
	pattern := "refresh_token:*"
	var tokens []string
	iter := r.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		val, err := r.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}
		if val == userID {
			token := strings.TrimPrefix(key, "refresh_token:")
			tokens = append(tokens, token)
		}
	}
	return tokens, iter.Err()
}

func (r *TokenRepository) GetAllSessionsForUser(ctx context.Context, userID string) ([]string, error) {
	pattern := "session:*"
	var sessions []string
	iter := r.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()
		data, err := r.client.Get(ctx, key).Result()
		if err != nil {
			continue
		}
		var session SessionData
		if err := json.Unmarshal([]byte(data), &session); err != nil {
			continue
		}
		if session.UserID == userID {
			sessions = append(sessions, session.ID)
		}
	}
	return sessions, iter.Err()
}

type SessionData struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	DeviceInfo   string    `json:"device_info"`
	IPAddress    string    `json:"ip_address"`
	RefreshToken string    `json:"refresh_token"`
	CreatedAt    time.Time `json:"created_at"`
	LastActivity time.Time `json:"last_activity"`
	IsCurrent    bool      `json:"is_current"`
}
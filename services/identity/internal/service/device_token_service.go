package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

var (
	ErrDeviceTokenNotFound = errors.New("device token not found")
	ErrDeviceTokenInactive = errors.New("device token is inactive")
	ErrDuplicateDeviceToken = errors.New("device token already registered")
	ErrInvalidPlatform = errors.New("invalid platform; must be ios or android")
)

// DeviceTokenService manages device tokens for push notifications.
type DeviceTokenService struct {
	repo            repository.DeviceTokenRepository
	pushSender      PushSender
	apnsPushSender  *APNsPushSender
}

func NewDeviceTokenService(repo repository.DeviceTokenRepository) *DeviceTokenService {
	return &DeviceTokenService{repo: repo}
}

// SetPushSender sets the push sender (FCM).
func (s *DeviceTokenService) SetPushSender(sender PushSender) {
	s.pushSender = sender
}

// SetAPNsPushSender sets the APNs push sender for iOS.
func (s *DeviceTokenService) SetAPNsPushSender(sender *APNsPushSender) {
	s.apnsPushSender = sender
}

// RegisterDeviceToken registers a new device token for a user.
func (s *DeviceTokenService) RegisterDeviceToken(ctx context.Context, req RegisterDeviceTokenRequest) (*entity.DeviceToken, error) {
	// Validate platform
	if req.Platform != "ios" && req.Platform != "android" {
		return nil, ErrInvalidPlatform
	}

	// Check if token already exists
	existing, err := s.repo.FindByToken(ctx, req.Token)
	if err == nil && existing != nil {
		// Update existing token
		existing.UserID = req.UserID
		existing.Platform = req.Platform
		existing.IsActive = true
		existing.UpdatedAt = time.Now().UTC()
		if err := s.repo.Update(ctx, existing); err != nil {
			return nil, fmt.Errorf("failed to update device token: %w", err)
		}
		return existing, nil
	}

	// Create new device token
	dt := &entity.DeviceToken{
		UserID:    req.UserID,
		Token:     req.Token,
		Platform:  req.Platform,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, dt); err != nil {
		return nil, fmt.Errorf("failed to create device token: %w", err)
	}

	return dt, nil
}

// GetDeviceTokens returns all device tokens for a user.
func (s *DeviceTokenService) GetDeviceTokens(ctx context.Context, userID int64) ([]*entity.DeviceToken, error) {
	return s.repo.FindByUserID(ctx, userID)
}

// UpdateDeviceToken updates a device token.
func (s *DeviceTokenService) UpdateDeviceToken(ctx context.Context, tokenID int64, req UpdateDeviceTokenRequest) (*entity.DeviceToken, error) {
	dt, err := s.repo.FindByID(ctx, tokenID)
	if err != nil {
		return nil, ErrDeviceTokenNotFound
	}

	if req.Platform != nil && *req.Platform != "" {
		platform := *req.Platform
		if platform != "ios" && platform != "android" {
			return nil, ErrInvalidPlatform
		}
		dt.Platform = platform
	}

	if req.IsActive != nil {
		dt.IsActive = *req.IsActive
	}

	dt.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, dt); err != nil {
		return nil, fmt.Errorf("failed to update device token: %w", err)
	}

	return dt, nil
}

// DeleteDeviceToken deletes a device token.
func (s *DeviceTokenService) DeleteDeviceToken(ctx context.Context, tokenID int64) error {
	return s.repo.Delete(ctx, tokenID)
}

// DeactivateUserTokens deactivates all tokens for a user (logout from all devices).
func (s *DeviceTokenService) DeactivateUserTokens(ctx context.Context, userID int64) error {
	tokens, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return err
	}

	for _, dt := range tokens {
		if dt.IsActive {
			dt.IsActive = false
			dt.UpdatedAt = time.Now().UTC()
			if err := s.repo.Update(ctx, dt); err != nil {
				return fmt.Errorf("failed to deactivate token %d: %w", dt.ID, err)
			}
		}
	}

	return nil
}

// GetActiveTokensForUser returns active device tokens for push notifications.
func (s *DeviceTokenService) GetActiveTokensForUser(ctx context.Context, userID int64) ([]*entity.DeviceToken, error) {
	tokens, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var active []*entity.DeviceToken
	for _, dt := range tokens {
		if dt.IsActive {
			active = append(active, dt)
		}
	}

	return active, nil
}

// Request/Response types
type RegisterDeviceTokenRequest struct {
	UserID  int64  `json:"user_id"`
	Token   string `json:"token"`
	Platform string `json:"platform"` // "ios" or "android"
}

type UpdateDeviceTokenRequest struct {
	Platform *string `json:"platform,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}

// NotificationPayload represents a push notification payload.
type NotificationPayload struct {
	Title       string                 `json:"title"`
	Body        string                 `json:"body"`
	Data        map[string]string      `json:"data,omitempty"`
	ImageURL    string                 `json:"image_url,omitempty"`
	ClickAction string                 `json:"click_action,omitempty"`
	Priority    string                 `json:"priority,omitempty"` // "high" or "normal"
}

// PushSender sends push notifications to a device token.
type PushSender interface {
	Send(ctx context.Context, token string, payload NotificationPayload) error
}

// LogPushSender is a default PushSender that logs (no external provider).
type LogPushSender struct{}

// Send logs the push (default; replace with APNs/FCM in production).
func (s *LogPushSender) Send(ctx context.Context, token string, payload NotificationPayload) error {
	return nil
}
// SendPushNotification sends a push notification to a user's devices.
func (s *DeviceTokenService) SendPushNotification(ctx context.Context, userID int64, payload NotificationPayload) error {
	tokens, err := s.GetActiveTokensForUser(ctx, userID)
	if err != nil {
		return err
	}

	if len(tokens) == 0 {
		return errors.New("no active device tokens for user")
	}

	// Separate tokens by platform
	var iosTokens []*entity.DeviceToken
	var androidTokens []*entity.DeviceToken
	for _, t := range tokens {
		if t.Platform == "ios" {
			iosTokens = append(iosTokens, t)
		} else if t.Platform == "android" {
			androidTokens = append(androidTokens, t)
		}
	}

	// Send to iOS devices via APNs
	if len(iosTokens) > 0 && s.apnsPushSender != nil {
		for _, t := range iosTokens {
			if err := s.apnsPushSender.Send(ctx, t.Token, payload); err != nil {
				return err
			}
		}
	}

	// Send to Android devices via FCM
	if len(androidTokens) > 0 {
		sender := s.pushSender
		if sender == nil {
			sender = &LogPushSender{}
		}
		for _, t := range androidTokens {
			if err := sender.Send(ctx, t.Token, payload); err != nil {
				return err
			}
		}
	}

	return nil
}
package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
)

type NotificationPreferencesService struct {
	repo *repository.NotificationPreferencesRepository
}

func NewNotificationPreferencesService(repo *repository.NotificationPreferencesRepository) *NotificationPreferencesService {
	return &NotificationPreferencesService{repo: repo}
}

func (s *NotificationPreferencesService) GetPreferences(ctx context.Context, userID string) (*model.NotificationPreferences, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *NotificationPreferencesService) UpdatePreferences(ctx context.Context, userID string, req *UpdateNotificationPreferencesRequest) error {
	prefs := &model.NotificationPreferences{
		UserID: userID,
	}
	if req.PushEnabled != nil {
		prefs.PushEnabled = *req.PushEnabled
	} else {
		prefs.PushEnabled = true
	}
	if req.EmailEnabled != nil {
		prefs.EmailEnabled = *req.EmailEnabled
	} else {
		prefs.EmailEnabled = true
	}
	if req.SMSEnabled != nil {
		prefs.SMSEnabled = *req.SMSEnabled
	} else {
		prefs.SMSEnabled = false
	}
	if req.MarketingEnabled != nil {
		prefs.MarketingEnabled = *req.MarketingEnabled
	} else {
		prefs.MarketingEnabled = false
	}
	if req.OrderUpdates != nil {
		prefs.OrderUpdates = *req.OrderUpdates
	} else {
		prefs.OrderUpdates = true
	}
	if req.Promotions != nil {
		prefs.Promotions = *req.Promotions
	} else {
		prefs.Promotions = true
	}
	return s.repo.Upsert(ctx, prefs)
}

type UpdateNotificationPreferencesRequest struct {
	PushEnabled      *bool `json:"push_enabled"`
	EmailEnabled     *bool `json:"email_enabled"`
	SMSEnabled       *bool `json:"sms_enabled"`
	MarketingEnabled *bool `json:"marketing_enabled"`
	OrderUpdates     *bool `json:"order_updates"`
	Promotions       *bool `json:"promotions"`
}

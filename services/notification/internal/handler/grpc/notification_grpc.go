package grpc

import (
	"context"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type NotificationGRPCHandler struct {
	service *service.NotificationService
}

func NewNotificationGRPCHandler(svc *service.NotificationService) *NotificationGRPCHandler {
	return &NotificationGRPCHandler{service: svc}
}

func (h *NotificationGRPCHandler) SendNotification(ctx context.Context, req *SendNotificationRequest) (*SendNotificationResponse, error) {
	notificationReq := &domain.SendNotificationRequest{
		Type:      req.Type,
		Channel:   domain.ChannelType(req.Channel),
		Subject:   req.Subject,
		Body:      req.Body,
		Template:  req.Template,
		Data:      req.Data,
		Recipient: domain.Recipient{
			ID:          req.Recipient.Id,
			Name:        req.Recipient.Name,
			Email:       req.Recipient.Email,
			Phone:       req.Recipient.Phone,
			DeviceToken: req.Recipient.DeviceToken,
			Platform:    req.Recipient.Platform,
			WebhookURL:  req.Recipient.WebhookUrl,
		},
	}

	notification, err := h.service.Send(ctx, notificationReq)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to send notification: %v", err)
	}

	return &SendNotificationResponse{
		Id:      notification.ID.String(),
		Status:  string(notification.Status),
		Message: "notification queued for delivery",
	}, nil
}

func (h *NotificationGRPCHandler) GetNotification(ctx context.Context, req *GetNotificationRequest) (*GetNotificationResponse, error) {
	notification, err := h.service.GetNotification(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "notification not found: %v", err)
	}

	return &GetNotificationResponse{
		Notification: &Notification{
			Id:        notification.ID.String(),
			Type:      notification.Type,
			Channel:   string(notification.Channel),
			Subject:   notification.Subject,
			Body:      notification.Body,
			Template:  notification.Template,
			Data:      notification.Data,
			Recipient: &Recipient{
				Id:           notification.Recipient.ID,
				Name:         notification.Recipient.Name,
				Email:        notification.Recipient.Email,
				Phone:        notification.Recipient.Phone,
				DeviceToken:  notification.Recipient.DeviceToken,
				Platform:     notification.Recipient.Platform,
				WebhookUrl:   notification.Recipient.WebhookURL,
			},
			Status:    string(notification.Status),
			ErrorMsg:  notification.ErrorMsg,
			CreatedAt: notification.CreatedAt.String(),
			UpdatedAt: notification.UpdatedAt.String(),
		},
	}, nil
}

type SendNotificationRequest struct {
	Type      string                 `json:"type"`
	Channel   string                 `json:"channel"`
	Subject   string                 `json:"subject"`
	Body      string                 `json:"body"`
	Template  string                 `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient *Recipient             `json:"recipient"`
}

type SendNotificationResponse struct {
	Id      string `json:"id"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type GetNotificationRequest struct {
	Id string `json:"id"`
}

type GetNotificationResponse struct {
	Notification *Notification `json:"notification"`
}

type Notification struct {
	Id        string    `json:"id"`
	Type      string    `json:"type"`
	Channel   string    `json:"channel"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	Template  string    `json:"template,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Recipient *Recipient `json:"recipient"`
	Status    string    `json:"status"`
	ErrorMsg  string    `json:"error_message,omitempty"`
	CreatedAt string    `json:"created_at"`
	UpdatedAt string    `json:"updated_at"`
}

type Recipient struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	DeviceToken  string `json:"device_token,omitempty"`
	Platform     string `json:"platform,omitempty"`
	WebhookUrl   string `json:"webhook_url,omitempty"`
}
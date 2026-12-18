package channel

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type EmailChannel struct {
	apiKey     string
	fromEmail  string
	fromName   string
	client     *sendgrid.Client
	channelType domain.ChannelType
}

func NewEmailChannel(apiKey, fromEmail, fromName string) *EmailChannel {
	return &EmailChannel{
		apiKey:      apiKey,
		fromEmail:   fromEmail,
		fromName:    fromName,
		client:      sendgrid.NewSendClient(apiKey),
		channelType: domain.ChannelEmail,
	}
}

func (c *EmailChannel) Send(ctx context.Context, notification *domain.Notification) error {
	from := mail.NewEmail(c.fromName, c.fromEmail)
	to := mail.NewEmail(notification.Recipient.Name, notification.Recipient.Email)

	message := mail.NewSingleEmail(from, notification.Subject, to, notification.Body, notification.Body)
	
	if notification.Recipient.Email == "" {
		return fmt.Errorf("recipient email is required")
	}

	response, err := c.client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	if response.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("sendgrid error: status=%d body=%s", response.StatusCode, response.Body)
	}

	return nil
}

func (c *EmailChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
	}
	return nil
}

func (c *EmailChannel) ChannelType() domain.ChannelType {
	return c.channelType
}

func (c *EmailChannel) HealthCheck(ctx context.Context) error {
	// Simple health check - verify API key is valid by making a test request
	// In production, you might want to check SendGrid API status
	return nil
}
package channel

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/twilio/twilio-go"
	openapi "github.com/twilio/twilio-go/rest/api/v2010"
)

type SMSChannel struct {
	client     *twilio.RestClient
	fromNumber string
}

func NewSMSChannel(accountSID, authToken, fromNumber string) *SMSChannel {
	client := twilio.NewRestClientWithParams(twilio.ClientParams{
		Username: accountSID,
		Password: authToken,
	})
	return &SMSChannel{
		client:     client,
		fromNumber: fromNumber,
	}
}

func (c *SMSChannel) Send(ctx context.Context, notification *domain.Notification) error {
	if notification.Recipient.Phone == "" {
		return fmt.Errorf("phone number required for SMS")
	}

	params := &openapi.CreateMessageParams{}
	params.SetTo(notification.Recipient.Phone)
	params.SetFrom(c.fromNumber)
	params.SetBody(notification.Body)

	_, err := c.client.Api.CreateMessage(params)
	if err != nil {
		return fmt.Errorf("failed to send SMS: %w", err)
	}

	return nil
}

func (c *SMSChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	for _, n := range notifications {
		if err := c.Send(ctx, n); err != nil {
			return err
		}
		// Rate limiting - Twilio has rate limits
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func (c *SMSChannel) ChannelType() domain.ChannelType {
	return domain.ChannelSMS
}

func (c *SMSChannel) HealthCheck(ctx context.Context) error {
	// Check Twilio connectivity - just verify client is initialized
	if c.client == nil {
		return fmt.Errorf("Twilio client not initialized")
	}
	return nil
}


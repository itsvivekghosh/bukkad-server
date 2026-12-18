package channel

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/twilio/twilio-go"
	twilioApi "github.com/twilio/twilio-go/rest/api/v2010"
)

type SMSChannel struct {
	accountSID string
	authToken  string
	fromNumber string
	client     *twilio.RestClient
	channelType domain.ChannelType
}

func NewSMSChannel(accountSID, authToken, fromNumber string) *SMSChannel {
	return &SMSChannel{
		accountSID:  accountSID,
		authToken:   authToken,
		fromNumber:  fromNumber,
		client:      twilio.NewRestClientWithParams(twilio.ClientParams{Username: accountSID, Password: authToken}),
		channelType: domain.ChannelSMS,
	}
}

func (c *SMSChannel) Send(ctx context.Context, notification *domain.Notification) error {
	if notification.Recipient.Phone == "" {
		return fmt.Errorf("recipient phone is required")
	}

	params := &twilioApi.CreateMessageParams{}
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
	}
	return nil
}

func (c *SMSChannel) ChannelType() domain.ChannelType {
	return c.channelType
}

func (c *SMSChannel) HealthCheck(ctx context.Context) error {
	// Simple health check - verify credentials by fetching account info
	_, err := c.client.Api.FetchAccount(c.accountSID)
	if err != nil {
		return fmt.Errorf("twilio health check failed: %w", err)
	}
	return nil
}
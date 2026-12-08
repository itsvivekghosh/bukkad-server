package channel

import (
	"context"
	"fmt"
	"strings"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
)

type EmailChannel struct {
	apiKey     string
	fromEmail  string
	fromName   string
	client     *sendgrid.Client
}

func NewEmailChannel(apiKey, fromEmail, fromName string) *EmailChannel {
	return &EmailChannel{
		apiKey:    apiKey,
		fromEmail: fromEmail,
		fromName:  fromName,
		client:    sendgrid.NewSendClient(apiKey),
	}
}

func (c *EmailChannel) Send(ctx context.Context, notification *domain.Notification) error {
	from := mail.NewEmail(c.fromName, c.fromEmail)
	to := mail.NewEmail(notification.Recipient.Name, notification.Recipient.Email)

	subject := notification.Subject
	content := notification.Body

	// Render template if available
	if notification.Template != "" {
		subject = c.renderTemplate(notification.Template, notification.Data)
		content = c.renderTemplate(notification.Template+"_body", notification.Data)
	}

	message := mail.NewSingleEmail(from, subject, to, content, content)
	response, err := c.client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	if response.StatusCode >= 400 {
		return fmt.Errorf("email send failed with status %d: %s", response.StatusCode, response.Body)
	}

	return nil
}

func (c *EmailChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	// Batch send using SendGrid's personalization feature
	if len(notifications) == 0 {
		return nil
	}

	from := mail.NewEmail(c.fromName, c.fromEmail)
	message := mail.NewV3Mail()
	message.SetFrom(from)

	for _, n := range notifications {
		to := mail.NewEmail(n.Recipient.Name, n.Recipient.Email)
		p := mail.NewPersonalization()
		p.AddTos(to)
		p.Subject = n.Subject
		if n.Template != "" {
			p.Subject = c.renderTemplate(n.Template, n.Data)
		}
		message.AddPersonalizations(p)
	}

	content := notifications[0].Body
	if notifications[0].Template != "" {
		content = c.renderTemplate(notifications[0].Template+"_body", notifications[0].Data)
	}
	message.AddContent(mail.NewContent("text/html", content))

	response, err := c.client.Send(message)
	if err != nil {
		return fmt.Errorf("failed to send batch email: %w", err)
	}

	if response.StatusCode >= 400 {
		return fmt.Errorf("batch email failed with status %d: %s", response.StatusCode, response.Body)
	}

	return nil
}

func (c *EmailChannel) renderTemplate(templateName string, data map[string]interface{}) string {
	// Simple template rendering - in production, use a proper template engine
	result := templateName
	for k, v := range data {
		result = strings.ReplaceAll(result, "{{."+k+"}}", fmt.Sprintf("%v", v))
	}
	return result
}

func (c *EmailChannel) ChannelType() domain.ChannelType {
	return domain.ChannelEmail
}

func (c *EmailChannel) HealthCheck(ctx context.Context) error {
	// Send a test email to verify configuration
	// For now, just return nil as SendGrid doesn't have a simple health check
	return nil
}

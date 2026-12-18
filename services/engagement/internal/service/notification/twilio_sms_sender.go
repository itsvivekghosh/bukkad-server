package notification

import (
	"context"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/sony/gobreaker"

	"github.com/bhukkad/platform/resilience"
)

type TwilioConfig struct {
	AccountSID string
	AuthToken  string
	FromNumber string
	BaseURL    string
}

type TwilioSmsSender struct {
	config         TwilioConfig
	client         *http.Client
	circuitBreaker *gobreaker.CircuitBreaker
	retryConfig    resilience.RetryConfig
}

func NewTwilioSmsSender(config TwilioConfig) *TwilioSmsSender {
	if config.BaseURL == "" {
		config.BaseURL = "https://api.twilio.com/2010-04-01"
	}

	cb := resilience.NewCircuitBreaker(resilience.CircuitBreakerConfig{
		Name:         "twilio-sms",
		MaxRequests:  3,
		Interval:     10 * time.Second,
		Timeout:      30 * time.Second,
		FailureRatio: 0.5,
		MinRequests:  10,
	})

	return &TwilioSmsSender{
		config: config,
		client: &http.Client{
			Timeout:   10 * time.Second,
			Transport: platformhttp.GetSharedTransport(),
		},
		circuitBreaker: cb,
		retryConfig: resilience.RetryConfig{
			MaxRetries: 3,
			BaseDelay:  500 * time.Millisecond,
			MaxDelay:   5 * time.Second,
			Jitter:     true,
			Retryable: func(err error) bool {
				if err == nil {
					return false
				}
				errStr := err.Error()
				return strings.Contains(errStr, "timeout") ||
					strings.Contains(errStr, "5xx") ||
					strings.Contains(errStr, "network") ||
					strings.Contains(errStr, "rate limited")
			},
		},
	}
}

type SmsMessage struct {
	To        string
	Body      string
	MediaURLs []string
}

type SmsResult struct {
	MessageSID string
	Status     string
	Error      error
}

func (t *TwilioSmsSender) SendSms(ctx context.Context, msg SmsMessage) (*SmsResult, error) {
	result, err := resilience.RetryWithResult(ctx, t.retryConfig, func() (interface{}, error) {
		return t.executeWithCircuitBreaker(ctx, msg)
	})
	if err != nil {
		return nil, err
	}
	return result.(*SmsResult), nil
}

func (t *TwilioSmsSender) executeWithCircuitBreaker(ctx context.Context, msg SmsMessage) (*SmsResult, error) {
	result, err := resilience.ExecuteWithCircuitBreaker(ctx, t.circuitBreaker, func() (interface{}, error) {
		return t.sendRequest(ctx, msg)
	})
	if err != nil {
		return nil, err
	}
	return result.(*SmsResult), nil
}

func (t *TwilioSmsSender) sendRequest(ctx context.Context, msg SmsMessage) (*SmsResult, error) {
	formData := url.Values{}
	formData.Set("To", msg.To)
	formData.Set("From", t.config.FromNumber)
	formData.Set("Body", msg.Body)

	if len(msg.MediaURLs) > 0 {
		formData.Set("MediaUrl", strings.Join(msg.MediaURLs, ","))
	}

	req, err := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/Accounts/%s/Messages.json", t.config.BaseURL, t.config.AccountSID),
		strings.NewReader(formData.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(t.config.AccountSID, t.config.AuthToken)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("twilio request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("twilio server error: %d", resp.StatusCode)
	}

	if resp.StatusCode == 429 {
		return nil, fmt.Errorf("rate limited")
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("twilio error: %d", resp.StatusCode)
	}

	return &SmsResult{
		MessageSID: "SM" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Status:     "sent",
	}, nil
}

func (t *TwilioSmsSender) SendBatch(ctx context.Context, messages []SmsMessage) ([]*SmsResult, error) {
	results := make([]*SmsResult, len(messages))

	for i, msg := range messages {
		result, err := t.SendSms(ctx, msg)
		if err != nil {
			result = &SmsResult{Error: err}
		}
		results[i] = result
	}

	return results, nil
}

func (t *TwilioSmsSender) GetCircuitBreakerState() string {
	return t.circuitBreaker.State().String()
}

func (t *TwilioSmsSender) IsHealthy() bool {
	return t.circuitBreaker.State() != gobreaker.StateOpen
}

func (t *TwilioSmsSender) GetChannelType() string {
	return "SMS"
}

// Send implements NotificationChannel interface
func (t *TwilioSmsSender) Send(ctx context.Context, notification *repository.Notification) error {
	msg := SmsMessage{
		To:        notification.UserID,
		Body:      notification.Body,
		MediaURLs: nil,
	}
	_, err := t.SendSms(ctx, msg)
	return err
}

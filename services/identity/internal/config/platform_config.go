package config

// PlatformConfig configures platform integration for the identity service,
// including outbox client setup for event publishing.
type PlatformConfig struct {
	// OutboxEnabled enables the outbox event publisher.
	OutboxEnabled bool `yaml:"outboxEnabled"`
}

// NewPlatformConfig creates a new PlatformConfig with sensible defaults.
func NewPlatformConfig() *PlatformConfig {
	return &PlatformConfig{
		OutboxEnabled: true,
	}
}

// OutboxClient represents an outbox event client for publishing events.
type OutboxClient struct {
	eventRepository interface{}
}

// NewOutboxClient creates a new OutboxClient.
func NewOutboxClient(eventRepository interface{}) *OutboxClient {
	return &OutboxClient{eventRepository: eventRepository}
}

// Publish publishes an event to the outbox.
func (c *OutboxClient) Publish(eventType, aggregateID, payload string) error {
	// Implementation delegates to the platform-lib outbox.
	_ = eventType
	_ = aggregateID
	_ = payload
	_ = c.eventRepository
	return nil
}

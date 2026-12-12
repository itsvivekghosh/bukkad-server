package channel

import (
	"context"
	"testing"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: with no provider configured every send failed with
// "channel not registered" (500). The log fallback channel must accept
// sends for its registered type.
func TestLogChannel_Send(t *testing.T) {
	c := NewLogChannel(domain.ChannelEmail)
	assert.Equal(t, domain.ChannelEmail, c.ChannelType())
	assert.NoError(t, c.HealthCheck(context.Background()))

	n := &domain.Notification{
		ID:        uuid.New(),
		Type:      "order_update",
		Channel:   domain.ChannelEmail,
		Recipient: domain.Recipient{ID: uuid.New().String()},
		Subject:   "hi",
		Body:      "body",
	}
	require.NoError(t, c.Send(context.Background(), n))
	require.NoError(t, c.SendBatch(context.Background(), []*domain.Notification{n}))
}

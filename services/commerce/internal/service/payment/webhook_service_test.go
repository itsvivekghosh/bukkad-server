package payment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebhookService_NewServiceWiring(t *testing.T) {
	svc := NewWebhookService(nil, nil, nil, "secret")
	assert.NotNil(t, svc)
	assert.Equal(t, "secret", svc.secretKey)

	svc2 := NewWebhookService(nil, nil, nil, "")
	assert.Equal(t, "", svc2.secretKey)
}

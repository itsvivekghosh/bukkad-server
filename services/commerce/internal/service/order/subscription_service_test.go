package order

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSubscriptionService_NewServiceWiring(t *testing.T) {
	svc := NewSubscriptionService(nil, nil, nil)
	assert.NotNil(t, svc)
}

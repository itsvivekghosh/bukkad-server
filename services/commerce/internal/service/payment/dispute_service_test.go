package payment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDisputeService_NewServiceWiring(t *testing.T) {
	svc := NewDisputeService(nil, nil, nil)
	assert.NotNil(t, svc)
}

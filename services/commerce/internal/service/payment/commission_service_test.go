package payment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCommissionTierService_NewServiceWiring(t *testing.T) {
	svc := NewCommissionTierService(nil, nil, nil)
	assert.NotNil(t, svc)
}

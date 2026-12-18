package order

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGroupOrderService_NewServiceWiring(t *testing.T) {
	svc := NewGroupOrderService(nil, nil, nil)
	assert.NotNil(t, svc)
}

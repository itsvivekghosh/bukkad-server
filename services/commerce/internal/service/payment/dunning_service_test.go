package payment

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDunningService_NewServiceWiring(t *testing.T) {
	svc := NewDunningService(nil, nil, nil)
	assert.NotNil(t, svc)
}

package order

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGiftCardService_NewServiceWiring(t *testing.T) {
	svc := NewGiftCardService(nil, nil, nil)
	assert.NotNil(t, svc)
}

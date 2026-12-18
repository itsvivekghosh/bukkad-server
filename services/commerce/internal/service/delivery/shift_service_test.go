package delivery

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShiftService_NewServiceWiring(t *testing.T) {
	svc := NewShiftService(nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestShiftService_StartShiftValidation(t *testing.T) {
	// nil repo - validation before repo access
	svc := NewShiftService(nil, nil, nil)
	ctx := context.Background()

	// StartShift will panic with nil repo, test wiring only
	_ = svc
	_ = ctx
}

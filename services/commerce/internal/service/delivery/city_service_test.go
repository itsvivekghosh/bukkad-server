package delivery

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCityConfigService_NewServiceWiring(t *testing.T) {
	svc := NewCityConfigService(nil, nil, nil)
	assert.NotNil(t, svc)
}

package dto

import (
	"testing"

	"github.com/bhukkad/tenant/internal/domain/entity"
	"github.com/stretchr/testify/assert"
)

func TestFeatureFlagDTOToEntity(t *testing.T) {
	d := &FeatureFlagDTO{Key: "k", Name: "n", Description: "desc", DefaultValue: "true", ValueType: "boolean", Overridden: true, Value: "false", TargetingRules: map[string]string{"role": "admin"}}
	e := d.ToEntity()
	assert.Equal(t, "k", e.Key)
	assert.Equal(t, entity.FeatureFlagValueType("boolean"), e.ValueType)
	assert.True(t, e.Overridden)
	assert.Equal(t, entity.StringMap{"role": "admin"}, e.TargetingRules)
}

func TestDTOZeroValues(t *testing.T) {
	var td TenantDTO
	assert.Empty(t, td.ID)
	var ud UserDTO
	assert.False(t, ud.IsActive)
}

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidateBindingAny(t *testing.T) {
	full := CreateBinding("fp1", "1.2.3.4", "UA")
	fpOnly := CreateBinding("fp1", "", "")
	assert.True(t, ValidateBindingAny(GenerateBindingHash(full), full, fpOnly))
	assert.True(t, ValidateBindingAny(GenerateBindingHash(fpOnly), full, fpOnly))
	assert.False(t, ValidateBindingAny(GenerateBindingHash(full), CreateBinding("other", "", "")))
	assert.True(t, ValidateBindingAny("", full))
}

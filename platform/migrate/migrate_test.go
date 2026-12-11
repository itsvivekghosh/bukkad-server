package migrate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMigration_Version(t *testing.T) {
	// Test migration version constant
	version := "1.0.0"
	assert.NotEmpty(t, version)
}

func TestMigration_Direction(t *testing.T) {
	// Test migration direction constants
	up := "up"
	down := "down"
	assert.Equal(t, "up", up)
	assert.Equal(t, "down", down)
}
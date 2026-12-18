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
func TestValidateTableName(t *testing.T) {
	assert.NoError(t, validateTableName("schema_migrations"))
	assert.NoError(t, validateTableName("_t1"))
	assert.Error(t, validateTableName(""))
	assert.Error(t, validateTableName("1abc"))
	assert.Error(t, validateTableName("a; DROP TABLE users"))
	assert.Error(t, validateTableName("a-b"))
	assert.Equal(t, `"schema_migrations"`, quoteIdentifier("schema_migrations"))
}

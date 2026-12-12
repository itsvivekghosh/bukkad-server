package entity

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: plain map[string]string cannot be scanned from JSONB []byte
// (database/sql), which 500'd every tenant create/select.
func TestStringMap_ScanValueRoundTrip(t *testing.T) {
	m := StringMap{"plan": "pro", "region": "in"}
	v, err := m.Value()
	require.NoError(t, err)
	raw, ok := v.([]byte)
	require.True(t, ok)

	var out StringMap
	require.NoError(t, out.Scan(raw))
	assert.Equal(t, m, out)
}

func TestStringMap_ScanNilAndString(t *testing.T) {
	var m StringMap
	require.NoError(t, m.Scan(nil))
	assert.Equal(t, StringMap{}, m)

	require.NoError(t, m.Scan(`{"a":"1"}`))
	assert.Equal(t, StringMap{"a": "1"}, m)

	require.NoError(t, m.Scan([]byte(`{"b":"2"}`)))
	assert.Equal(t, StringMap{"b": "2"}, m)

	require.NoError(t, m.Scan([]byte(``)))
	assert.Equal(t, StringMap{}, m)
}

func TestStringMap_NilValue(t *testing.T) {
	var m StringMap
	v, err := m.Value()
	require.NoError(t, err)
	assert.Equal(t, []byte("{}"), v)
}

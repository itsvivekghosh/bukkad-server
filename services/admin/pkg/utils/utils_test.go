package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCopyString(t *testing.T) {
	assert.Equal(t, "hello", CopyString("hello"))
	assert.Equal(t, "", CopyString(""))
}

func TestCopyBytes(t *testing.T) {
	original := []byte{1, 2, 3, 4, 5}
	copied := CopyBytes(original)
	assert.Equal(t, original, copied)

	// Verify they're different slices (different underlying arrays) by modifying copy
	copied[0] = 99
	assert.Equal(t, byte(1), original[0])

	// Nil input
	assert.Nil(t, CopyBytes(nil))
}

func TestMinInt(t *testing.T) {
	assert.Equal(t, 1, MinInt(1, 5))
	assert.Equal(t, 1, MinInt(5, 1))
	assert.Equal(t, 0, MinInt(0, 10))
	assert.Equal(t, -5, MinInt(-5, -1))
	assert.Equal(t, -5, MinInt(-1, -5))
}

func TestMaxInt(t *testing.T) {
	assert.Equal(t, 5, MaxInt(1, 5))
	assert.Equal(t, 5, MaxInt(5, 1))
	assert.Equal(t, 10, MaxInt(0, 10))
	assert.Equal(t, -1, MaxInt(-5, -1))
	assert.Equal(t, -1, MaxInt(-1, -5))
}

func TestPreAllocateSlice(t *testing.T) {
	s := PreAllocateSlice[int](10)
	assert.Equal(t, 0, len(s))
	assert.Equal(t, 10, cap(s))

	s = append(s, 1, 2, 3)
	assert.Equal(t, 3, len(s))
	assert.Equal(t, 10, cap(s))
}

func TestContainsString(t *testing.T) {
	slice := []string{"a", "b", "c", "d"}

	assert.True(t, ContainsString(slice, "a"))
	assert.True(t, ContainsString(slice, "c"))
	assert.False(t, ContainsString(slice, "e"))
	assert.False(t, ContainsString(slice, ""))
	assert.False(t, ContainsString(nil, "a"))
	assert.False(t, ContainsString([]string{}, "a"))
}

func TestUniqueStrings(t *testing.T) {
	input := []string{"a", "b", "a", "c", "b", "d"}
	result := UniqueStrings(input)
	assert.Equal(t, []string{"a", "b", "c", "d"}, result)

	// Empty slice
	assert.Equal(t, []string{}, UniqueStrings([]string{}))

	// Already unique
	assert.Equal(t, []string{"x", "y"}, UniqueStrings([]string{"x", "y"}))

	// All same
	assert.Equal(t, []string{"z"}, UniqueStrings([]string{"z", "z", "z"}))
}

func TestMaskString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "****"},
		{"a", "****"},
		{"ab", "****"},
		{"abc", "****"},
		{"abcd", "****"},
		{"abcde", "*bcde"},
		{"abcdef", "**cdef"},
		{"12345678", "****5678"},
		{"password", "****word"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, MaskString(tt.input))
		})
	}
}

func TestIsProduction(t *testing.T) {
	assert.True(t, IsProduction("production"))
	assert.False(t, IsProduction("development"))
	assert.False(t, IsProduction("staging"))
	assert.False(t, IsProduction("test"))
	assert.False(t, IsProduction(""))
	assert.False(t, IsProduction("PRODUCTION")) // Case sensitive
}
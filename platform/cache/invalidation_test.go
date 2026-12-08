package cache

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRedisCacheInvalidator(t *testing.T) {
	// This test requires Redis - skipping for now
	t.Skip("Requires Redis instance")
}

func TestInvalidationMessageParsing(t *testing.T) {
	msg := &InvalidationMessage{
		Pattern:   "test:*",
		Keys:      []string{"test:1", "test:2"},
		Timestamp: time.Now(),
		Source:    "test-source",
	}

	payload := formatInvalidationMessage(msg)
	parsed := &InvalidationMessage{}
	err := parseInvalidationMessage(payload, parsed)

	require.NoError(t, err)
	assert.Equal(t, msg.Pattern, parsed.Pattern)
	assert.Equal(t, msg.Keys, parsed.Keys)
	assert.Equal(t, msg.Source, parsed.Source)
	assert.True(t, parsed.Timestamp.Equal(msg.Timestamp) || parsed.Timestamp.After(msg.Timestamp.Add(-time.Second)))
}

func formatInvalidationMessage(msg *InvalidationMessage) string {
	// Format: pattern|keys|timestamp|source (using | as delimiter to avoid conflicts with : in pattern)
	return msg.Pattern + "|" + joinKeys(msg.Keys) + "|" + msg.Timestamp.Format(time.RFC3339) + "|" + msg.Source
}

func joinKeys(keys []string) string {
	result := ""
	for i, k := range keys {
		if i > 0 {
			result += ","
		}
		result += k
	}
	return result
}

func TestCacheAsideWithInvalidation(t *testing.T) {
	// This test requires Redis - skipping for now
	t.Skip("Requires Redis instance")
}

func TestPublishInvalidation(t *testing.T) {
	// This test requires Redis - skipping for now
	t.Skip("Requires Redis instance")
}

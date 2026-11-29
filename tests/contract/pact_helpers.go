package contract

import (
	"github.com/pact-foundation/pact-go/v2/consumer"
	"github.com/pact-foundation/pact-go/v2/matchers"
)

// Pact helpers - shared across all contract tests
var (
	S        = func(s string) matchers.Matcher { return matchers.String(s) }
	Like     = matchers.Like
	EachLike = matchers.EachLike
	Map      = func(m map[string]interface{}) matchers.Matcher { return matchers.Like(m) }
)

// NewPact creates a new V4 pact with common config
func NewPact(c, p string) (*consumer.V4HTTPMockProvider, error) {
	return consumer.NewV4Pact(consumer.MockHTTPProviderConfig{
		Consumer: c,
		Provider: p,
	})
}
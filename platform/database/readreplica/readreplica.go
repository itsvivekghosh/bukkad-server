package readreplica

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

// readReplicaKeyType is used as context key for read replica routing
type readReplicaKeyType struct{}

var ReadReplicaKey = readReplicaKeyType{}

// ReadReplicaMiddleware routes GET/HEAD requests to read replicas
func ReadReplicaMiddleware(next fiber.Handler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Method() == "GET" || c.Method() == "HEAD" {
			ctx := c.UserContext()
			if ctx == nil {
				ctx = c.UserContext()
			}
			ctx = context.WithValue(ctx, ReadReplicaKey, true)
			c.SetUserContext(ctx)
		}
		return c.Next()
	}
}

// WithReadReplica returns a context that indicates read replica should be used
func WithReadReplica(ctx context.Context) context.Context {
	return context.WithValue(ctx, ReadReplicaKey, true)
}

// ShouldUseReadReplica checks if read replica should be used for this context
func ShouldUseReadReplica(ctx context.Context) bool {
	if v := ctx.Value(ReadReplicaKey); v != nil {
		if b, ok := v.(bool); ok && b {
			return true
		}
	}
	return false
}

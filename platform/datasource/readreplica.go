package datasource

import (
	"context"

	"github.com/bhukkad/platform/database/readreplica"
	"github.com/gofiber/fiber/v2"
)

// ReadReplicaMiddleware routes GET/HEAD requests to read replicas.
//
// NOTE: routing only takes effect when the service's data source is a
// *database.MultiPoolDataSource configured with ReadReplicaDSNs. Services
// using a plain *pgxpool.Pool (e.g. catalog's search read-replica pool)
// are unaffected — this middleware is then a harmless no-op. The context
// key is owned by platform/database/readreplica so the type identity matches the
// check inside MultiPoolDataSource.Query/QueryRow.
func ReadReplicaMiddleware(next fiber.Handler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Method() == "GET" || c.Method() == "HEAD" {
			c.SetUserContext(readreplica.WithReadReplica(c.UserContext()))
		}
		return c.Next()
	}
}

// WithReadReplica returns a context that indicates read replica should be used.
func WithReadReplica(ctx context.Context) context.Context {
	return readreplica.WithReadReplica(ctx)
}

// ShouldUseReadReplica checks if read replica should be used for this context.
func ShouldUseReadReplica(ctx context.Context) bool {
	return readreplica.ShouldUseReadReplica(ctx)
}

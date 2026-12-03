package bootstrap

import (
	"context"
	"github.com/bhukkad/commerce/pkg/logger"
)
func HealthCheck(ctx context.Context, log *logger.Logger) error { log.DebugContext(ctx, "health_check"); return nil }

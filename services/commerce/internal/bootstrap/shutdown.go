package bootstrap

import (
	"context"
	"github.com/bhukkad/commerce/pkg/logger"
)
func GracefulShutdown(ctx context.Context, log *logger.Logger) { log.InfoContext(ctx, "graceful_shutdown_started"); log.InfoContext(ctx, "graceful_shutdown_complete") }

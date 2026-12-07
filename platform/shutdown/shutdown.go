package platform

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// GracefulShutdown handles graceful shutdown for services
type GracefulShutdown struct {
	timeout time.Duration
	logger  *zap.Logger
	shutdownFuncs []func(context.Context) error
}

// NewGracefulShutdown creates a new graceful shutdown handler
func NewGracefulShutdown(timeout time.Duration, logger *zap.Logger) *GracefulShutdown {
	return &GracefulShutdown{
		timeout:       timeout,
		logger:        logger,
		shutdownFuncs: make([]func(context.Context) error, 0),
	}
}

// AddShutdownFunc adds a function to be called during shutdown
func (g *GracefulShutdown) AddShutdownFunc(fn func(context.Context) error) {
	g.shutdownFuncs = append(g.shutdownFuncs, fn)
}

// WaitForSignal waits for SIGINT or SIGTERM and then executes shutdown functions
func (g *GracefulShutdown) WaitForSignal() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	g.logger.Info("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), g.timeout)
	defer cancel()

	// Execute shutdown functions in reverse order (LIFO)
	for i := len(g.shutdownFuncs) - 1; i >= 0; i-- {
		if err := g.shutdownFuncs[i](ctx); err != nil {
			g.logger.Error("Error during shutdown", zap.Error(err))
		}
	}

	g.logger.Info("Shutdown complete")
}

// Shutdown executes all registered shutdown functions
func (g *GracefulShutdown) Shutdown(ctx context.Context) error {
	for i := len(g.shutdownFuncs) - 1; i >= 0; i-- {
		if err := g.shutdownFuncs[i](ctx); err != nil {
			g.logger.Error("Error during shutdown", zap.Error(err))
			return err
		}
	}
	return nil
}

// DefaultTimeout is the default shutdown timeout
const DefaultTimeout = 10 * time.Second
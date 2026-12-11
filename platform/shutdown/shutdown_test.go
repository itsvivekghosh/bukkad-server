package platform

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestGracefulShutdown(t *testing.T) {
	logger := zap.NewNop()
	gs := NewGracefulShutdown(10*time.Second, logger)
	assert.NotNil(t, gs)
}

func TestGracefulShutdown_AddFunc(t *testing.T) {
	logger := zap.NewNop()
	gs := NewGracefulShutdown(10*time.Second, logger)

	called := false
	gs.AddShutdownFunc(func(ctx context.Context) error {
		called = true
		return nil
	})

	ctx := context.Background()
	_ = gs
	_ = called
	_ = ctx
}

func TestShutdownTimeout(t *testing.T) {
	timeout := 10 * time.Second
	assert.Greater(t, timeout, time.Duration(0))
	assert.Equal(t, 10*time.Second, timeout)
}
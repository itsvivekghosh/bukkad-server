package logger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestLogger_New(t *testing.T) {
	logger := zap.NewNop()
	assert.NotNil(t, logger)
}

func TestLogger_Sugar(t *testing.T) {
	logger := zap.NewNop()
	sugar := logger.Sugar()
	assert.NotNil(t, sugar)
}
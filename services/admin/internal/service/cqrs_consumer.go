package service

import (
	"context"
	"sync"
)

// CQRSCommand is a write-side command.
type CQRSCommand struct {
	Type    string
	Payload interface{}
}

// CQRSConsumer processes write-side commands and updates read models.
type CQRSConsumer struct {
	mu       sync.RWMutex
	handlers map[string]func(ctx context.Context, payload interface{}) error
	processed int
}

// NewCQRSConsumer creates a new CQRSConsumer.
func NewCQRSConsumer() *CQRSConsumer {
	return &CQRSConsumer{handlers: make(map[string]func(ctx context.Context, payload interface{}) error)}
}

// Register registers a handler for a command type.
func (c *CQRSConsumer) Register(cmdType string, handler func(ctx context.Context, payload interface{}) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[cmdType] = handler
}

// Consume processes a command.
func (c *CQRSConsumer) Consume(ctx context.Context, cmd CQRSCommand) error {
	c.mu.RLock()
	handler, ok := c.handlers[cmd.Type]
	c.mu.RUnlock()
	if !ok {
		return nil // no handler; acknowledge
	}
	if err := handler(ctx, cmd.Payload); err != nil {
		return err
	}
	c.mu.Lock()
	c.processed++
	c.mu.Unlock()
	return nil
}

// Processed returns the number of processed commands.
func (c *CQRSConsumer) Processed() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.processed
}
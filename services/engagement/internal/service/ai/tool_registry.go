package ai

import (
	"context"
	"errors"
	"sync"
	"time"
)

// InMemoryToolRegistry is an in-memory implementation of ToolRegistry.
type InMemoryToolRegistry struct {
	mu     sync.RWMutex
	tools  map[string]ToolExecutor
}

func NewInMemoryToolRegistry() *InMemoryToolRegistry {
	return &InMemoryToolRegistry{
		tools: make(map[string]ToolExecutor),
	}
}

func (r *InMemoryToolRegistry) Register(executor ToolExecutor) error {
	if executor == nil {
		return errors.New("executor cannot be nil")
	}
	
	name := executor.Name()
	if name == "" {
		return errors.New("tool name cannot be empty")
	}
	
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.tools[name]; exists {
		return errors.New("tool already registered: " + name)
	}
	
	r.tools[name] = executor
	return nil
}

func (r *InMemoryToolRegistry) Get(name string) (ToolExecutor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	executor, ok := r.tools[name]
	return executor, ok
}

func (r *InMemoryToolRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

func (r *InMemoryToolRegistry) Execute(ctx context.Context, name string, params map[string]interface{}) (interface{}, error) {
	r.mu.RLock()
	executor, ok := r.tools[name]
	r.mu.RUnlock()
	
	if !ok {
		return nil, errors.New("tool not found: " + name)
	}
	
	return executor.Execute(ctx, params)
}

// DefaultToolRegistry creates a registry with all default tools. Optional
// extra tools (e.g. menu lookup, loyalty checker) can be supplied by the
// caller and are registered alongside the defaults.
func DefaultToolRegistry(
	orderService interface {
		GetOrderDetails(ctx context.Context, orderID string) (interface{}, error)
	},
	paymentService interface {
		RefundPayment(ctx context.Context, paymentID string, amount float64, reason string) (interface{}, error)
	},
	supportService interface {
		CreateSupportTicket(ctx context.Context, userID int64, subject string) (interface{}, error)
	},
	vectorStore VectorStore,
	embeddingProvider EmbeddingProvider,
	extra ...ToolExecutor,
) *InMemoryToolRegistry {
	registry := NewInMemoryToolRegistry()

	// Register default tools
	tools := []ToolExecutor{
		NewOrderLookupTool(orderService),
		NewRefundTool(paymentService),
		NewSupportTicketTool(supportService),
		NewPIIRedactorTool(),
		NewKnowledgeIngestionTool(vectorStore, embeddingProvider),
	}
	tools = append(tools, extra...)
	
	for _, tool := range tools {
		if err := registry.Register(tool); err != nil {
			// Log but continue
		}
	}
	
	return registry
}

// ToolExecutorChain executes multiple tools in sequence.
type ToolExecutorChain struct {
	tools []ToolExecutor
}

func NewToolExecutorChain(tools []ToolExecutor) *ToolExecutorChain {
	return &ToolExecutorChain{tools: tools}
}

func (c *ToolExecutorChain) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	var lastResult interface{}
	var lastErr error
	
	for _, tool := range c.tools {
		result, err := tool.Execute(ctx, params)
		if err != nil {
			lastErr = err
			// Continue with next tool or break based on policy
			continue
		}
		lastResult = result
	}
	
	return lastResult, lastErr
}

// ToolExecutorWithRetry wraps a tool executor with retry logic.
type ToolExecutorWithRetry struct {
	executor    ToolExecutor
	maxRetries  int
	retryDelay  time.Duration
}

func NewToolExecutorWithRetry(executor ToolExecutor, maxRetries int, retryDelay time.Duration) *ToolExecutorWithRetry {
	return &ToolExecutorWithRetry{
		executor:   executor,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

func (r *ToolExecutorWithRetry) Name() string {
	return r.executor.Name() + "_with_retry"
}

func (r *ToolExecutorWithRetry) Description() string {
	return r.executor.Description() + " (with retry)"
}

func (r *ToolExecutorWithRetry) Parameters() map[string]interface{} {
	return r.executor.Parameters()
}

func (r *ToolExecutorWithRetry) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	var lastErr error
	
	for attempt := 0; attempt <= r.maxRetries; attempt++ {
		result, err := r.executor.Execute(ctx, params)
		if err == nil {
			return result, nil
		}
		
		lastErr = err
		
		if attempt < r.maxRetries {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(r.retryDelay):
				// Retry
			}
		}
	}
	
	return nil, lastErr
}
package ai

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockToolExecutor for testing
type MockToolExecutor struct {
	mock.Mock
	name string
}

func NewMockToolExecutor(name string) *MockToolExecutor {
	return &MockToolExecutor{name: name}
}

func (m *MockToolExecutor) Name() string {
	return m.name
}

func (m *MockToolExecutor) Description() string {
	return "Mock tool: " + m.name
}

func (m *MockToolExecutor) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": map[string]interface{}{},
	}
}

func (m *MockToolExecutor) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	args := m.Called(ctx, params)
	return args.Get(0), args.Error(1)
}

func TestInMemoryToolRegistry_New(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	require.NotNil(t, registry)
	assert.Empty(t, registry.List())
}

func TestInMemoryToolRegistry_Register_Success(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	tool := NewMockToolExecutor("test_tool")

	err := registry.Register(tool)
	require.NoError(t, err)
	assert.Contains(t, registry.List(), "test_tool")
}

func TestInMemoryToolRegistry_Register_NilTool(t *testing.T) {
	registry := NewInMemoryToolRegistry()

	err := registry.Register(nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "executor cannot be nil")
}

func TestInMemoryToolRegistry_Register_EmptyName(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	tool := NewMockToolExecutor("")

	err := registry.Register(tool)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tool name cannot be empty")
}

func TestInMemoryToolRegistry_Register_Duplicate(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	tool1 := NewMockToolExecutor("test_tool")
	tool2 := NewMockToolExecutor("test_tool")

	err := registry.Register(tool1)
	require.NoError(t, err)

	err = registry.Register(tool2)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tool already registered")
}

func TestInMemoryToolRegistry_Get_Success(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	tool := NewMockToolExecutor("test_tool")

	registry.Register(tool)

	retrieved, ok := registry.Get("test_tool")
	require.True(t, ok)
	assert.Equal(t, tool, retrieved)
}

func TestInMemoryToolRegistry_Get_NotFound(t *testing.T) {
	registry := NewInMemoryToolRegistry()

	_, ok := registry.Get("nonexistent")
	assert.False(t, ok)
}

func TestInMemoryToolRegistry_List(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	tool1 := NewMockToolExecutor("tool1")
	tool2 := NewMockToolExecutor("tool2")

	registry.Register(tool1)
	registry.Register(tool2)

	list := registry.List()
	assert.Len(t, list, 2)
	assert.Contains(t, list, "tool1")
	assert.Contains(t, list, "tool2")
}

func TestInMemoryToolRegistry_Execute_Success(t *testing.T) {
	registry := NewInMemoryToolRegistry()
	tool := NewMockToolExecutor("test_tool")

	expectedResult := map[string]interface{}{"result": "success"}
	tool.On("Execute", mock.Anything, mock.Anything).Return(expectedResult, nil)

	registry.Register(tool)

	result, err := registry.Execute(context.Background(), "test_tool", map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)

	tool.AssertExpectations(t)
}

func TestInMemoryToolRegistry_Execute_NotFound(t *testing.T) {
	registry := NewInMemoryToolRegistry()

	_, err := registry.Execute(context.Background(), "nonexistent", map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "tool not found")
}

func TestDefaultToolRegistry(t *testing.T) {
	mockOrder := new(MockOrderService)
	mockPayment := new(MockPaymentService)
	mockSupport := new(MockSupportService)
	vectorStore := NewInMemoryVectorStore(384)
	embeddingProvider := NewMockEmbeddingProvider(384)

	registry := DefaultToolRegistry(mockOrder, mockPayment, mockSupport, vectorStore, embeddingProvider)

	// Should have default tools plus any extra
	tools := registry.List()
	assert.Contains(t, tools, "order_lookup")
	assert.Contains(t, tools, "process_refund")
	assert.Contains(t, tools, "create_support_ticket")
	assert.Contains(t, tools, "pii_redactor")
	assert.Contains(t, tools, "knowledge_ingestion")
}

type MockOrderService struct {
	mock.Mock
}

func (m *MockOrderService) GetOrderDetails(ctx context.Context, orderID string) (interface{}, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0), args.Error(1)
}

type MockPaymentService struct {
	mock.Mock
}

func (m *MockPaymentService) RefundPayment(ctx context.Context, paymentID string, amount float64, reason string) (interface{}, error) {
	args := m.Called(ctx, paymentID, amount, reason)
	return args.Get(0), args.Error(1)
}

type MockSupportService struct {
	mock.Mock
}

func (m *MockSupportService) CreateSupportTicket(ctx context.Context, userID int64, subject string) (interface{}, error) {
	args := m.Called(ctx, userID, subject)
	return args.Get(0), args.Error(1)
}

func TestToolExecutorChain_Execute(t *testing.T) {
	tool1 := NewMockToolExecutor("tool1")
	tool2 := NewMockToolExecutor("tool2")

	tool1.On("Execute", mock.Anything, mock.Anything).Return("result1", nil)
	tool2.On("Execute", mock.Anything, mock.Anything).Return("result2", nil)

	chain := NewToolExecutorChain([]ToolExecutor{tool1, tool2})

	result, err := chain.Execute(context.Background(), map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, "result2", result) // Last result

	tool1.AssertExpectations(t)
	tool2.AssertExpectations(t)
}

func TestToolExecutorChain_Execute_WithError(t *testing.T) {
	tool1 := NewMockToolExecutor("tool1")
	tool2 := NewMockToolExecutor("tool2")

	tool1.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("tool1 error"))
	tool2.On("Execute", mock.Anything, mock.Anything).Return("result2", nil)

	chain := NewToolExecutorChain([]ToolExecutor{tool1, tool2})

	result, err := chain.Execute(context.Background(), map[string]interface{}{})
	require.Error(t, err) // Chain returns last error
	assert.Equal(t, "tool1 error", err.Error())
	assert.Equal(t, "result2", result)

	tool1.AssertExpectations(t)
	tool2.AssertExpectations(t)
}

func TestToolExecutorWithRetry_Success(t *testing.T) {
	tool := NewMockToolExecutor("test_tool")

	expectedResult := map[string]interface{}{"result": "success"}
	tool.On("Execute", mock.Anything, mock.Anything).Return(expectedResult, nil)

	retryTool := NewToolExecutorWithRetry(tool, 3, 10*time.Millisecond)

	result, err := retryTool.Execute(context.Background(), map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)

	tool.AssertExpectations(t)
}

func TestToolExecutorWithRetry_RetriesOnError(t *testing.T) {
	tool := NewMockToolExecutor("test_tool")

	tool.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("error")).Times(2)
	expectedResult := map[string]interface{}{"result": "success"}
	tool.On("Execute", mock.Anything, mock.Anything).Return(expectedResult, nil).Once()

	retryTool := NewToolExecutorWithRetry(tool, 3, 10*time.Millisecond)

	result, err := retryTool.Execute(context.Background(), map[string]interface{}{})
	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)

	tool.AssertExpectations(t)
}

func TestToolExecutorWithRetry_MaxRetriesExceeded(t *testing.T) {
	tool := NewMockToolExecutor("test_tool")

	tool.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("persistent error")).Times(4)

	retryTool := NewToolExecutorWithRetry(tool, 3, 10*time.Millisecond)

	_, err := retryTool.Execute(context.Background(), map[string]interface{}{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "persistent error")

	tool.AssertExpectations(t)
}

func TestToolExecutorWithRetry_ContextCancellation(t *testing.T) {
	tool := NewMockToolExecutor("test_tool")

	tool.On("Execute", mock.Anything, mock.Anything).Return(nil, errors.New("error"))

	retryTool := NewToolExecutorWithRetry(tool, 3, 100*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := retryTool.Execute(ctx, map[string]interface{}{})
	require.Error(t, err)
	assert.Equal(t, context.Canceled, err)
}
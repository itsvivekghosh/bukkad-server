package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAIService_New(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	require.NotNil(t, service)
}

func TestAIService_Initialize(t *testing.T) {
	service := NewAIService(nil, nil, nil, nil, nil)
	ctx := context.Background()

	err := service.Initialize(ctx)
	require.NoError(t, err)

	// Verify all components are initialized
	assert.NotNil(t, service.GetEmbeddingProvider())
	assert.NotNil(t, service.GetVectorStore())
	assert.NotNil(t, service.GetIntentClassifier())
	assert.NotNil(t, service.GetSupportBot())
	assert.NotNil(t, service.GetToolRegistry())
}

func TestAIService_Initialize_Idempotent(t *testing.T) {
	service := NewAIService(nil, nil, nil, nil, nil)
	ctx := context.Background()

	err := service.Initialize(ctx)
	require.NoError(t, err)

	err = service.Initialize(ctx)
	require.NoError(t, err)
}

func TestAIService_ProcessUserMessage(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	ctx := context.Background()

	response, err := service.ProcessUserMessage(ctx, "session-1", "user-1", "I want to order food")
	require.NoError(t, err)
	assert.NotEmpty(t, response)
}

func TestAIService_ExecuteTool(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	// Register a test tool that matches the intent mapping
	testTool := &MockToolExecutorForTest{name: "survey_generator"}
	toolRegistry.Register(testTool)

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	ctx := context.Background()

	// Use "survey" intent which maps to "survey_generator" tool
	result, err := service.ExecuteTool(ctx, "survey", map[string]interface{}{"intent": "survey"})
	require.NoError(t, err)
	assert.NotNil(t, result)
}

type MockToolExecutorForTest struct {
	name string
}

func (m *MockToolExecutorForTest) Name() string            { return m.name }
func (m *MockToolExecutorForTest) Description() string     { return "Test tool" }
func (m *MockToolExecutorForTest) Parameters() map[string]interface{} { return map[string]interface{}{} }
func (m *MockToolExecutorForTest) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	return map[string]interface{}{"executed": true}, nil
}

func TestAIService_IngestKnowledge(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	ctx := context.Background()

	documents := []Document{
		{ID: "doc1", Content: "This is test content", Metadata: map[string]interface{}{"source": "test"}},
		{ID: "doc2", Content: "Another document", Metadata: map[string]interface{}{"source": "test"}},
	}

	err := service.IngestKnowledge(ctx, documents)
	require.NoError(t, err)
}

func TestAIService_IngestKnowledge_EmptyContent(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	ctx := context.Background()

	documents := []Document{
		{ID: "doc1", Content: "", Metadata: map[string]interface{}{}},
	}

	err := service.IngestKnowledge(ctx, documents)
	require.NoError(t, err) // Should skip empty content
}

func TestAIService_SearchKnowledge(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	ctx := context.Background()

	// First ingest some knowledge
	documents := []Document{
		{ID: "doc1", Content: "Pizza is delicious", Metadata: map[string]interface{}{"topic": "food"}},
	}
	service.IngestKnowledge(ctx, documents)

	// Then search
	results, err := service.SearchKnowledge(ctx, "pizza", 5, nil)
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "doc1", results[0].ID)
}

func TestAIService_SearchKnowledge_WithFilter(t *testing.T) {
	embeddingProvider := NewMockEmbeddingProvider(384)
	vectorStore := NewInMemoryVectorStore(384)
	intentClassifier := NewRuleBasedIntentClassifier()
	supportBot := NewMockSupportBotService(intentClassifier)
	toolRegistry := NewInMemoryToolRegistry()

	service := NewAIService(embeddingProvider, vectorStore, intentClassifier, supportBot, toolRegistry)
	ctx := context.Background()

	documents := []Document{
		{ID: "doc1", Content: "Pizza is delicious", Metadata: map[string]interface{}{"topic": "food"}},
		{ID: "doc2", Content: "Delivery is fast", Metadata: map[string]interface{}{"topic": "delivery"}},
	}
	service.IngestKnowledge(ctx, documents)

	results, err := service.SearchKnowledge(ctx, "pizza", 5, map[string]string{"topic": "food"})
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "doc1", results[0].ID)
}
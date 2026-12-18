package ai

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockSupportBotService_New(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	require.NotNil(t, bot)
}

func TestMockSupportBotService_ProcessMessage_Greeting(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	response, err := bot.ProcessMessage(ctx, "session-1", "user-1", "hello")
	require.NoError(t, err)
	assert.Contains(t, response, "Hello")
}

func TestMockSupportBotService_ProcessMessage_Goodbye(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	response, err := bot.ProcessMessage(ctx, "session-1", "user-1", "goodbye")
	require.NoError(t, err)
	assert.Contains(t, response, "Thank you")
}

func TestMockSupportBotService_ProcessMessage_OrderFood(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	response, err := bot.ProcessMessage(ctx, "session-1", "user-1", "I want to order food")
	require.NoError(t, err)
	assert.Contains(t, response, "place an order")
}

func TestMockSupportBotService_ProcessMessage_TrackOrder(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	response, err := bot.ProcessMessage(ctx, "session-1", "user-1", "track my order")
	require.NoError(t, err)
	assert.Contains(t, response, "track your order")
}

func TestMockSupportBotService_ProcessMessage_Refund(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	response, err := bot.ProcessMessage(ctx, "session-1", "user-1", "I want a refund")
	require.NoError(t, err)
	assert.Contains(t, response, "refund")
}

func TestMockSupportBotService_ProcessMessage_Complaint(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	response, err := bot.ProcessMessage(ctx, "session-1", "user-1", "I have a complaint")
	require.NoError(t, err)
	assert.Contains(t, response, "sorry")
}

func TestMockSupportBotService_ProcessMessage_EmptyMessage(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	_, err := bot.ProcessMessage(ctx, "session-1", "user-1", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty message")
}

func TestMockSupportBotService_GetSuggestions(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	// Process a few messages first
	bot.ProcessMessage(ctx, "session-1", "user-1", "hello")
	bot.ProcessMessage(ctx, "session-1", "user-1", "I want to order food")

	suggestions, err := bot.GetSuggestions(ctx, "session-1")
	require.NoError(t, err)
	assert.Len(t, suggestions, 2)
}

func TestMockSupportBotService_GetSuggestions_EmptySession(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	suggestions, err := bot.GetSuggestions(ctx, "nonexistent")
	require.NoError(t, err)
	assert.Empty(t, suggestions)
}

func TestMockSupportBotService_Train(t *testing.T) {
	classifier := NewRuleBasedIntentClassifier()
	bot := NewMockSupportBotService(classifier)
	ctx := context.Background()

	examples := []TrainingExample{
		{Input: "custom input", Intent: "custom", Response: "custom response"},
	}

	err := bot.Train(ctx, examples)
	require.NoError(t, err)
}

func TestSupportBotServiceImpl_New(t *testing.T) {
	bot := NewSupportBotServiceImpl("test-key", "")
	require.NotNil(t, bot)
	assert.Equal(t, "gpt-4o-mini", bot.model)
}

func TestSupportBotServiceImpl_NewWithModel(t *testing.T) {
	bot := NewSupportBotServiceImpl("test-key", "gpt-4")
	require.NotNil(t, bot)
	assert.Equal(t, "gpt-4", bot.model)
}

func TestSupportBotServiceImpl_SetToolRegistry(t *testing.T) {
	bot := NewSupportBotServiceImpl("test-key", "")
	registry := NewInMemoryToolRegistry()

	bot.SetToolRegistry(registry)
	// Just verify it doesn't panic
}

func TestSupportBotServiceImpl_ProcessMessage_MissingAPIKey(t *testing.T) {
	bot := NewSupportBotServiceImpl("", "")
	ctx := context.Background()

	_, err := bot.ProcessMessage(ctx, "session-1", "user-1", "hello")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LLM API key is required")
}

func TestSupportBotServiceImpl_ProcessMessage_EmptyMessage(t *testing.T) {
	bot := NewSupportBotServiceImpl("test-key", "")
	ctx := context.Background()

	_, err := bot.ProcessMessage(ctx, "session-1", "user-1", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty message")
}

func TestSupportBotServiceImpl_Train(t *testing.T) {
	bot := NewSupportBotServiceImpl("test-key", "")
	ctx := context.Background()

	examples := []TrainingExample{
		{Input: "test", Intent: "test", Response: "test response"},
	}

	err := bot.Train(ctx, examples)
	require.NoError(t, err)
}

func TestSupportBotServiceImpl_GetSuggestions(t *testing.T) {
	bot := NewSupportBotServiceImpl("test-key", "")
	ctx := context.Background()

	suggestions, err := bot.GetSuggestions(ctx, "session-1")
	require.NoError(t, err)
	assert.Len(t, suggestions, 3)
	assert.Contains(t, suggestions, "Track my order")
	assert.Contains(t, suggestions, "View menu")
	assert.Contains(t, suggestions, "Contact support")
}
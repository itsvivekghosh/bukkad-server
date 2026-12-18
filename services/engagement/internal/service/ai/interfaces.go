package ai

import (
	"context"
)

// EmbeddingProvider generates vector embeddings for text.
type EmbeddingProvider interface {
	// Embed generates an embedding vector for the given text.
	Embed(ctx context.Context, text string) ([]float32, error)
	// EmbedBatch generates embeddings for multiple texts.
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	// Dimension returns the dimension of the embedding vectors.
	Dimension() int
}

// VectorStore provides vector similarity search capabilities.
type VectorStore interface {
	// Upsert inserts or updates vectors with metadata.
	Upsert(ctx context.Context, vectors []VectorRecord) error
	// Query finds the top-k most similar vectors to the query vector.
	Query(ctx context.Context, queryVector []float32, topK int, filter map[string]string) ([]ScoredVector, error)
	// Delete removes vectors by ID.
	Delete(ctx context.Context, ids []string) error
}

// VectorRecord represents a vector with metadata.
type VectorRecord struct {
	ID       string
	Vector   []float32
	Metadata map[string]interface{}
}

// ScoredVector represents a vector with its similarity score.
type ScoredVector struct {
	VectorRecord
	Score float32
}

// IntentClassifier classifies user intent from text.
type IntentClassifier interface {
	// Classify determines the intent and confidence from text.
	Classify(ctx context.Context, text string) (IntentResult, error)
	// GetSupportedIntents returns the list of supported intent types.
	GetSupportedIntents() []string
}

// IntentResult represents the result of intent classification.
type IntentResult struct {
	Intent     string                 `json:"intent"`
	Confidence float64                `json:"confidence"`
	Entities   map[string]interface{} `json:"entities"`
}

// SupportBotService provides AI-powered support bot functionality.
type SupportBotService interface {
	// ProcessMessage processes a user message and generates a bot response.
	ProcessMessage(ctx context.Context, sessionID, userID, message string) (string, error)
	// GetSuggestions returns suggested responses for an agent.
	GetSuggestions(ctx context.Context, sessionID string) ([]string, error)
	// Train trains the bot with new examples.
	Train(ctx context.Context, examples []TrainingExample) error
}

// TrainingExample represents a training example for the bot.
type TrainingExample struct {
	Input    string `json:"input"`
	Intent   string `json:"intent"`
	Response string `json:"response"`
}

// ToolExecutor executes a tool with given parameters.
type ToolExecutor interface {
	// Name returns the tool name.
	Name() string
	// Description returns the tool description.
	Description() string
	// Parameters returns the JSON schema for tool parameters.
	Parameters() map[string]interface{}
	// Execute executes the tool with given parameters.
	Execute(ctx context.Context, params map[string]interface{}) (interface{}, error)
}

// ToolRegistry manages available tools.
type ToolRegistry interface {
	// Register registers a new tool.
	Register(executor ToolExecutor) error
	// Get retrieves a tool by name.
	Get(name string) (ToolExecutor, bool)
	// List returns all registered tool names.
	List() []string
	// Execute executes a tool by name with parameters.
	Execute(ctx context.Context, name string, params map[string]interface{}) (interface{}, error)
}

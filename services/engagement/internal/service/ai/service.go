package ai

import (
	"context"
	"fmt"
	"sync"
)

// AIService is the main facade for AI services.
type AIService struct {
	mu               sync.RWMutex
	embeddingProvider EmbeddingProvider
	vectorStore       VectorStore
	intentClassifier  IntentClassifier
	supportBot        SupportBotService
	toolRegistry      ToolRegistry
	initialized       bool
}

func NewAIService(
	embeddingProvider EmbeddingProvider,
	vectorStore VectorStore,
	intentClassifier IntentClassifier,
	supportBot SupportBotService,
	toolRegistry ToolRegistry,
) *AIService {
	return &AIService{
		embeddingProvider: embeddingProvider,
		vectorStore:       vectorStore,
		intentClassifier:  intentClassifier,
		supportBot:        supportBot,
		toolRegistry:      toolRegistry,
	}
}

// Initialize initializes the AI service with default components if not provided.
func (s *AIService) Initialize(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if s.initialized {
		return nil
	}
	
	// Initialize embedding provider if not set
	if s.embeddingProvider == nil {
		s.embeddingProvider = NewMockEmbeddingProvider(384)
	}
	
	// Initialize vector store if not set
	if s.vectorStore == nil {
		s.vectorStore = NewInMemoryVectorStore(384)
	}
	
	// Initialize intent classifier if not set
	if s.intentClassifier == nil {
		s.intentClassifier = NewRuleBasedIntentClassifier()
	}
	
	// Initialize support bot if not set
	if s.supportBot == nil {
		s.supportBot = NewMockSupportBotService(s.intentClassifier)
	}
	
	// Initialize tool registry if not set
	if s.toolRegistry == nil {
		s.toolRegistry = NewInMemoryToolRegistry()
	}
	
	s.initialized = true
	return nil
}

// GetEmbeddingProvider returns the embedding provider.
func (s *AIService) GetEmbeddingProvider() EmbeddingProvider {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.embeddingProvider
}

// GetVectorStore returns the vector store.
func (s *AIService) GetVectorStore() VectorStore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.vectorStore
}

// GetIntentClassifier returns the intent classifier.
func (s *AIService) GetIntentClassifier() IntentClassifier {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.intentClassifier
}

// GetSupportBot returns the support bot service.
func (s *AIService) GetSupportBot() SupportBotService {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.supportBot
}

// GetToolRegistry returns the tool registry.
func (s *AIService) GetToolRegistry() ToolRegistry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.toolRegistry
}

// ProcessUserMessage processes a user message through the AI pipeline.
func (s *AIService) ProcessUserMessage(ctx context.Context, sessionID, userID, message string) (string, error) {
	if err := s.Initialize(ctx); err != nil {
		return "", err
	}
	
	// Classify intent
	_, err := s.intentClassifier.Classify(ctx, message)
	if err != nil {
		return "", err
	}
	
	// Process with support bot
	response, err := s.supportBot.ProcessMessage(ctx, sessionID, "", message)
	if err != nil {
		return "", err
	}
	
	return response, nil
}

// ExecuteTool executes a tool by name with parameters.
func (s *AIService) ExecuteTool(ctx context.Context, toolName string, params map[string]interface{}) (interface{}, error) {
	if err := s.Initialize(ctx); err != nil {
		return nil, err
	}
	
	return s.toolRegistry.Execute(ctx, s.GetToolNameFromIntent(ctx, params), params)
}

// GetToolNameFromIntent determines which tool to use based on intent.
func (s *AIService) GetToolNameFromIntent(ctx context.Context, params map[string]interface{}) string {
	// This is a simplified implementation
	// In a real system, this would use the intent classifier and entity extraction
	if intent, ok := params["intent"].(string); ok {
		switch intent {
		case "order_food", "track_order":
			return "order_lookup"
		case "refund":
			return "process_refund"
		case "complaint":
			return "create_support_ticket"
		case "menu_search", "menu_lookup":
			return "menu_lookup"
		case "restaurant_search":
			return "restaurant_search"
		case "loyalty":
			return "loyalty_checker"
		case "fraud", "fraud_check":
			return "fraud_checker"
		case "track_delivery", "delivery_tracking":
			return "delivery_tracker"
		case "promotion", "coupon", "coupon_validate":
			return "promotion_validator"
		case "survey":
			return "survey_generator"
		}
	}
	return ""
}

// IngestKnowledge ingests documents into the knowledge base.
func (s *AIService) IngestKnowledge(ctx context.Context, documents []Document) error {
	if err := s.Initialize(ctx); err != nil {
		return err
	}
	
	records := make([]VectorRecord, 0, len(documents))
	for i, doc := range documents {
		if doc.Content == "" {
			continue
		}
		
		id := doc.ID
		if id == "" {
			id = fmt.Sprintf("doc_%d", i)
		}
		
		embedding, err := s.embeddingProvider.Embed(ctx, doc.Content)
		if err != nil {
			return err
		}
		
		metadata := map[string]interface{}{
			"content": doc.Content,
		}
		for k, v := range doc.Metadata {
			metadata[k] = v
		}
		
		records = append(records, VectorRecord{
			ID:       id,
			Vector:   embedding,
			Metadata: metadata,
		})
	}
	
	return s.vectorStore.Upsert(ctx, records)
}

// SearchKnowledge searches the knowledge base.
func (s *AIService) SearchKnowledge(ctx context.Context, query string, topK int, filter map[string]string) ([]ScoredVector, error) {
	if err := s.Initialize(ctx); err != nil {
		return nil, err
	}
	
	embedding, err := s.embeddingProvider.Embed(ctx, query)
	if err != nil {
		return nil, err
	}
	
	return s.vectorStore.Query(ctx, embedding, topK, filter)
}

// Document represents a document for knowledge ingestion.
type Document struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}
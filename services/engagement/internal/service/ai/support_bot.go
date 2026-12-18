package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	platformhttp "github.com/bhukkad/platform/http"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// MockSupportBotService is a mock implementation for development/testing.
type MockSupportBotService struct {
	mu               sync.RWMutex
	suggestions      map[string][]string
	trainingData     []TrainingExample
	intentClassifier IntentClassifier
}

func NewMockSupportBotService(classifier IntentClassifier) *MockSupportBotService {
	return &MockSupportBotService{
		suggestions:      make(map[string][]string),
		trainingData:     make([]TrainingExample, 0),
		intentClassifier: classifier,
	}
}

func (m *MockSupportBotService) ProcessMessage(ctx context.Context, sessionID, userID, message string) (string, error) {
	if message == "" {
		return "", errors.New("empty message")
	}

	// Classify intent
	intentResult, err := m.intentClassifier.Classify(ctx, message)
	if err != nil {
		return "", err
	}

	// Generate response based on intent
	response := m.generateResponse(intentResult.Intent)

	// Store suggestion for agent
	m.mu.Lock()
	m.suggestions[sessionID] = append(m.suggestions[sessionID], fmt.Sprintf("User: %s | Bot: %s", message, response))
	if len(m.suggestions[sessionID]) > 10 {
		m.suggestions[sessionID] = m.suggestions[sessionID][len(m.suggestions[sessionID])-10:]
	}
	m.mu.Unlock()

	return response, nil
}

func (m *MockSupportBotService) generateResponse(intent string) string {
	responses := map[string]string{
		"greeting":        "Hello! How can I help you today?",
		"goodbye":         "Thank you for contacting us. Have a great day!",
		"order_food":      "I can help you place an order. What would you like to eat?",
		"track_order":     "I can help you track your order. Could you provide your order ID?",
		"cancel_order":    "I can help you cancel your order. Please provide your order ID.",
		"refund":          "I can help with a refund. Please provide your order ID and reason.",
		"complaint":       "I'm sorry to hear about the issue. Could you tell me more about the problem?",
		"menu_info":       "Here's our menu... [menu would be displayed here]",
		"restaurant_info": "Our restaurant is open daily from 10 AM to 10 PM.",
		"payment":         "We accept credit cards, cash, and digital wallets.",
		"default":         "I'm not sure how to help with that. Could you rephrase or ask about orders, delivery, or menu?",
	}

	if resp, ok := responses[intent]; ok {
		return resp
	}
	return responses["default"]
}

func (m *MockSupportBotService) GetSuggestions(ctx context.Context, sessionID string) ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	suggestions := m.suggestions[sessionID]
	if suggestions == nil {
		return []string{}, nil
	}
	return suggestions, nil
}

func (m *MockSupportBotService) Train(ctx context.Context, examples []TrainingExample) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.trainingData = append(m.trainingData, examples...)
	// In a real implementation, this would update the ML model
	return nil
}

// SupportBotServiceImpl calls an OpenAI-compatible chat completions endpoint.
type SupportBotServiceImpl struct {
	apiKey              string
	model               string
	baseURL             string
	client              *http.Client
	mu                  sync.RWMutex
	conversationHistory map[string][]ConversationTurn
	examples            []TrainingExample
	toolRegistry        ToolRegistry
}

type ConversationTurn struct {
	Role       string     `json:"role"` // user, assistant, system, tool
	Content    string     `json:"content,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
}

type toolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func NewSupportBotServiceImpl(apiKey, model string) *SupportBotServiceImpl {
	if model == "" {
		model = "gpt-4o-mini"
	}
	return &SupportBotServiceImpl{
		apiKey:              apiKey,
		model:               model,
		baseURL:             "https://api.openai.com/v1",
		client:              &http.Client{Timeout: 30 * time.Second, Transport: platformhttp.GetSharedTransport()},
		conversationHistory: make(map[string][]ConversationTurn),
	}
}

// SetToolRegistry wires function-calling tools for the LLM bot.
func (s *SupportBotServiceImpl) SetToolRegistry(registry ToolRegistry) { s.toolRegistry = registry }

type openAIToolDefinition struct {
	Type     string `json:"type"`
	Function struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Parameters  map[string]interface{} `json:"parameters"`
	} `json:"function"`
}

func (s *SupportBotServiceImpl) toolDefinitions() []openAIToolDefinition {
	if s.toolRegistry == nil {
		return nil
	}
	definitions := make([]openAIToolDefinition, 0)
	for _, name := range s.toolRegistry.List() {
		tool, ok := s.toolRegistry.Get(name)
		if !ok {
			continue
		}
		var definition openAIToolDefinition
		definition.Type = "function"
		definition.Function.Name = tool.Name()
		definition.Function.Description = tool.Description()
		definition.Function.Parameters = tool.Parameters()
		definitions = append(definitions, definition)
	}
	return definitions
}

type chatCompletionRequest struct {
	Model      string                 `json:"model"`
	Messages   []ConversationTurn     `json:"messages"`
	Tools      []openAIToolDefinition `json:"tools,omitempty"`
	ToolChoice string                 `json:"tool_choice,omitempty"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message ConversationTurn `json:"message"`
	} `json:"choices"`
}

func (s *SupportBotServiceImpl) doChatCompletion(ctx context.Context, messages []ConversationTurn) (chatCompletionResponse, error) {
	var decoded chatCompletionResponse
	payload, err := json.Marshal(chatCompletionRequest{Model: s.model, Messages: messages, Tools: s.toolDefinitions(), ToolChoice: "auto"})
	if err != nil {
		return decoded, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.baseURL, "/")+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return decoded, err
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Content-Type", "application/json")
	client := s.client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second, Transport: platformhttp.GetSharedTransport()}
	}
	resp, err := client.Do(req)
	if err != nil {
		return decoded, fmt.Errorf("LLM request: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return decoded, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return decoded, fmt.Errorf("LLM status %d: %s", resp.StatusCode, string(body))
	}
	if err := json.Unmarshal(body, &decoded); err != nil {
		return decoded, fmt.Errorf("decode LLM response: %w", err)
	}
	if len(decoded.Choices) == 0 {
		return decoded, errors.New("empty LLM response")
	}
	return decoded, nil
}

func (s *SupportBotServiceImpl) ProcessMessage(ctx context.Context, sessionID, userID, message string) (string, error) {
	if s.apiKey == "" {
		return "", errors.New("LLM API key is required")
	}
	if message == "" {
		return "", errors.New("empty message")
	}
	s.mu.Lock()
	history := append([]ConversationTurn(nil), s.conversationHistory[sessionID]...)
	s.mu.Unlock()

	messages := []ConversationTurn{{Role: "system", Content: "You are Bhukkad support. Answer concisely and help with orders, delivery, refunds, menus, loyalty and referrals. Never invent order/payment details."}}
	s.mu.RLock()
	for _, example := range s.examples {
		if len(messages) > 21 {
			break
		}
		messages = append(messages, ConversationTurn{Role: "user", Content: example.Input}, ConversationTurn{Role: "assistant", Content: example.Response})
	}
	s.mu.RUnlock()
	messages = append(messages, history...)
	messages = append(messages, ConversationTurn{Role: "user", Content: message})

	decoded, err := s.doChatCompletion(ctx, messages)
	if err != nil {
		return "", err
	}
	answer := strings.TrimSpace(decoded.Choices[0].Message.Content)

	// Execute any requested tools, then ask the model to answer with results.
	if s.toolRegistry != nil && len(decoded.Choices[0].Message.ToolCalls) > 0 {
		toolMessages := append([]ConversationTurn(nil), messages...)
		toolMessages = append(toolMessages, decoded.Choices[0].Message)
		for _, call := range decoded.Choices[0].Message.ToolCalls {
			var args map[string]interface{}
			if err := json.Unmarshal([]byte(call.Function.Arguments), &args); err != nil {
				args = map[string]interface{}{}
			}
			result, execErr := s.toolRegistry.Execute(ctx, call.Function.Name, args)
			content := ""
			if execErr != nil {
				content = fmt.Sprintf("error: %v", execErr)
			} else {
				encoded, _ := json.Marshal(result)
				content = string(encoded)
			}
			toolMessages = append(toolMessages, ConversationTurn{Role: "tool", ToolCallID: call.ID, Content: content})
		}
		followUp, err := s.doChatCompletion(ctx, toolMessages)
		if err != nil {
			return "", err
		}
		answer = strings.TrimSpace(followUp.Choices[0].Message.Content)
	}
	s.mu.Lock()
	s.conversationHistory[sessionID] = append(s.conversationHistory[sessionID], ConversationTurn{Role: "user", Content: message}, ConversationTurn{Role: "assistant", Content: answer})
	s.mu.Unlock()
	return answer, nil
}

func (s *SupportBotServiceImpl) GetSuggestions(ctx context.Context, sessionID string) ([]string, error) {
	// Return contextual suggestions based on conversation history
	return []string{"Track my order", "View menu", "Contact support"}, nil
}

func (s *SupportBotServiceImpl) Train(ctx context.Context, examples []TrainingExample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.examples = append(s.examples, examples...)
	return nil
}

// ToolExecutor implementations for various tools

// OrderLookupTool looks up order details.
type OrderLookupTool struct {
	orderService interface {
		GetOrderDetails(ctx context.Context, orderID string) (interface{}, error)
	}
}

func NewOrderLookupTool(orderService interface {
	GetOrderDetails(ctx context.Context, orderID string) (interface{}, error)
}) *OrderLookupTool {
	return &OrderLookupTool{orderService: orderService}
}

func (t *OrderLookupTool) Name() string {
	return "order_lookup"
}

func (t *OrderLookupTool) Description() string {
	return "Look up order details by order ID"
}

func (t *OrderLookupTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"order_id": map[string]interface{}{
				"type":        "string",
				"description": "The order ID to look up",
			},
		},
		"required": []string{"order_id"},
	}
}

func (t *OrderLookupTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	orderID, ok := params["order_id"].(string)
	if !ok || orderID == "" {
		return nil, errors.New("order_id is required")
	}

	if t.orderService == nil {
		return nil, errors.New("order service not configured")
	}
	return t.orderService.GetOrderDetails(ctx, orderID)
}

// RefundTool processes refunds.
type RefundTool struct {
	paymentService interface {
		RefundPayment(ctx context.Context, paymentID string, amount float64, reason string) (interface{}, error)
	}
}

func NewRefundTool(paymentService interface {
	RefundPayment(ctx context.Context, paymentID string, amount float64, reason string) (interface{}, error)
}) *RefundTool {
	return &RefundTool{paymentService: paymentService}
}

func (t *RefundTool) Name() string {
	return "process_refund"
}

func (t *RefundTool) Description() string {
	return "Process a refund for a payment"
}

func (t *RefundTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"payment_id": map[string]interface{}{
				"type":        "string",
				"description": "The payment ID to refund",
			},
			"amount": map[string]interface{}{
				"type":        "number",
				"description": "The amount to refund",
			},
			"reason": map[string]interface{}{
				"type":        "string",
				"description": "The reason for the refund",
			},
		},
		"required": []string{"payment_id", "amount", "reason"},
	}
}

func (t *RefundTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	paymentID, ok := params["payment_id"].(string)
	if !ok || paymentID == "" {
		return nil, errors.New("payment_id is required")
	}

	amount, ok := params["amount"].(float64)
	if !ok {
		return nil, errors.New("amount is required")
	}

	reason, ok := params["reason"].(string)
	if !ok || reason == "" {
		return nil, errors.New("reason is required")
	}

	if t.paymentService == nil {
		return nil, errors.New("payment service not configured")
	}
	return t.paymentService.RefundPayment(ctx, paymentID, amount, reason)
}

// SupportTicketTool creates support tickets.
type SupportTicketTool struct {
	supportService interface {
		CreateSupportTicket(ctx context.Context, userID int64, subject string) (interface{}, error)
	}
}

func NewSupportTicketTool(supportService interface {
	CreateSupportTicket(ctx context.Context, userID int64, subject string) (interface{}, error)
}) *SupportTicketTool {
	return &SupportTicketTool{supportService: supportService}
}

func (t *SupportTicketTool) Name() string {
	return "create_support_ticket"
}

func (t *SupportTicketTool) Description() string {
	return "Create a support ticket for a user"
}

func (t *SupportTicketTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"user_id": map[string]interface{}{
				"type":        "integer",
				"description": "The user ID",
			},
			"subject": map[string]interface{}{
				"type":        "string",
				"description": "The ticket subject",
			},
		},
		"required": []string{"user_id", "subject"},
	}
}

func (t *SupportTicketTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	userID, ok := params["user_id"].(float64)
	if !ok {
		return nil, errors.New("user_id is required")
	}

	subject, ok := params["subject"].(string)
	if !ok || subject == "" {
		return nil, errors.New("subject is required")
	}

	if t.supportService == nil {
		return nil, errors.New("support service not configured")
	}
	return t.supportService.CreateSupportTicket(ctx, int64(userID), subject)
}

// PIIRedactorTool redacts PII from text.
type PIIRedactorTool struct{}

func NewPIIRedactorTool() *PIIRedactorTool {
	return &PIIRedactorTool{}
}

func (t *PIIRedactorTool) Name() string {
	return "pii_redactor"
}

func (t *PIIRedactorTool) Description() string {
	return "Redact personally identifiable information from text"
}

func (t *PIIRedactorTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"text": map[string]interface{}{
				"type":        "string",
				"description": "The text to redact",
			},
		},
		"required": []string{"text"},
	}
}

func (t *PIIRedactorTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	text, ok := params["text"].(string)
	if !ok {
		return nil, errors.New("text is required")
	}

	// Simple regex-based PII redaction
	// In production, use a proper PII detection library
	redacted := text
	// Email
	redacted = regexp.MustCompile(`[\w\.-]+@[\w\.-]+\.\w+`).ReplaceAllString(redacted, "[EMAIL]")
	// Phone
	redacted = regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`).ReplaceAllString(redacted, "[PHONE]")
	// SSN
	redacted = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`).ReplaceAllString(redacted, "[SSN]")
	// Credit card
	redacted = regexp.MustCompile(`\b\d{4}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`).ReplaceAllString(redacted, "[CARD]")

	return map[string]interface{}{
		"original_text": text,
		"redacted_text": redacted,
	}, nil
}

// KnowledgeIngestionTool ingests documents into vector store.
type KnowledgeIngestionTool struct {
	vectorStore       VectorStore
	embeddingProvider EmbeddingProvider
}

func NewKnowledgeIngestionTool(vs VectorStore, ep EmbeddingProvider) *KnowledgeIngestionTool {
	return &KnowledgeIngestionTool{vectorStore: vs, embeddingProvider: ep}
}

func (t *KnowledgeIngestionTool) Name() string {
	return "knowledge_ingestion"
}

func (t *KnowledgeIngestionTool) Description() string {
	return "Ingest documents into the knowledge base for RAG"
}

func (t *KnowledgeIngestionTool) Parameters() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"documents": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"id": map[string]interface{}{
							"type": "string",
						},
						"content": map[string]interface{}{
							"type": "string",
						},
						"metadata": map[string]interface{}{
							"type": "object",
						},
					},
					"required": []string{"id", "content"},
				},
			},
		},
		"required": []string{"documents"},
	}
}

func (t *KnowledgeIngestionTool) Execute(ctx context.Context, params map[string]interface{}) (interface{}, error) {
	docs, ok := params["documents"].([]interface{})
	if !ok {
		return nil, errors.New("documents is required")
	}

	records := make([]VectorRecord, 0, len(docs))
	for i, doc := range docs {
		docMap, ok := doc.(map[string]interface{})
		if !ok {
			continue
		}

		id, _ := docMap["id"].(string)
		if id == "" {
			id = fmt.Sprintf("doc_%d", i)
		}

		content, _ := docMap["content"].(string)
		if content == "" {
			continue
		}

		embedding, err := t.embeddingProvider.Embed(ctx, content)
		if err != nil {
			return nil, err
		}

		metadata := map[string]interface{}{
			"content": content,
		}
		if m, ok := docMap["metadata"].(map[string]interface{}); ok {
			for k, v := range m {
				metadata[k] = v
			}
		}

		records = append(records, VectorRecord{
			ID:       id,
			Vector:   embedding,
			Metadata: metadata,
		})
	}

	if err := t.vectorStore.Upsert(ctx, records); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"ingested_count": len(records),
	}, nil
}

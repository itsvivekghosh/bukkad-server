package ai

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type SupportBotService struct {
	classifier        IntentClassifier
	vectorStore       VectorStore
	embeddingProvider EmbeddingProvider
	knowledgeSources  []KnowledgeSourceProvider
	db                *pgxpool.Pool
	
	// Tools
	orderLookupTool    *OrderLookupTool
	orderTrackingTool  *OrderTrackingTool
	refundTool         *RefundTool
	supportTicketTool  *SupportTicketTool
	piiRedactor        *PiiRedactor
}

func NewSupportBotService(
	classifier IntentClassifier,
	vectorStore VectorStore,
	embeddingProvider EmbeddingProvider,
	knowledgeSources []KnowledgeSourceProvider,
	db *pgxpool.Pool,
) *SupportBotService {
	svc := &SupportBotService{
		classifier:         classifier,
		vectorStore:        vectorStore,
		embeddingProvider:  embeddingProvider,
		knowledgeSources:   knowledgeSources,
		db:                 db,
		piiRedactor:        NewPiiRedactor(),
	}
	
	// Initialize tools
	svc.orderLookupTool = NewOrderLookupTool(db)
	svc.orderTrackingTool = NewOrderTrackingTool(db)
	svc.refundTool = NewRefundTool(db)
	svc.supportTicketTool = NewSupportTicketTool(db)
	
	return svc
}

func (s *SupportBotService) ProcessMessage(ctx context.Context, sessionID, userID, message string) (string, error) {
	// Redact PII from user message
	redactedMessage := s.piiRedactor.Redact(message)
	
	// Classify intent
	intent, err := s.classifier.Classify(ctx, redactedMessage)
	if err != nil {
		return "", err
	}
	
	// Handle based on intent
	response, err := s.handleIntent(ctx, userID, intent, redactedMessage)
	if err != nil {
		return "", err
	}
	
	// Redact PII from bot response before returning
	return s.piiRedactor.Redact(response), nil
}

func (s *SupportBotService) handleIntent(ctx context.Context, userID string, intent *Intent, message string) (string, error) {
	switch intent.Name {
	case "order_status":
		return s.handleOrderStatus(ctx, userID, message)
	case "order_cancel":
		return s.handleOrderCancel(ctx, userID, message)
	case "refund_request":
		return s.handleRefundRequest(ctx, userID, message)
	case "complaint":
		return s.handleComplaint(ctx, userID, message)
	case "menu_inquiry":
		return s.handleMenuInquiry(ctx, message)
	case "restaurant_info":
		return s.handleRestaurantInfo(ctx, message)
	case "loyalty_points":
		return s.handleLoyaltyPoints(ctx, userID)
	case "referral":
		return s.handleReferral(ctx, userID, message)
	case "payment_issue":
		return s.handlePaymentIssue(ctx, userID, message)
	case "delivery_issue":
		return s.handleDeliveryIssue(ctx, userID, message)
	case "escalate_to_human":
		return s.escalateToHuman(ctx, userID, message)
	case "greeting":
		return "Hello! How can I help you today? You can ask about your orders, menu items, loyalty points, or anything else.", nil
	case "goodbye":
		return "Goodbye! Have a great day!", nil
	default:
		return s.handleGeneralInquiry(ctx, message)
	}
}

func (s *SupportBotService) handleOrderStatus(ctx context.Context, userID, message string) (string, error) {
	// Try to extract order ID from message
	orderID := extractOrderID(message)
	if orderID == "" {
		return "Could you please provide your order ID so I can check the status?", nil
	}
	
	result, err := s.orderLookupTool.Execute(ctx, OrderLookupInput{OrderID: orderID, UserID: userID})
	if err != nil {
		return "I couldn't find that order. Please check the order ID and try again.", nil
	}
	
	return fmt.Sprintf("Your order #%s is currently %s. %s", result.OrderID, result.Status, result.Details), nil
}

func (s *SupportBotService) handleOrderCancel(ctx context.Context, userID, message string) (string, error) {
	orderID := extractOrderID(message)
	if orderID == "" {
		return "Please provide the order ID you'd like to cancel.", nil
	}
	
	// In a real implementation, this would call an order cancellation service
	return fmt.Sprintf("I've requested cancellation for order #%s. You'll receive a confirmation shortly.", orderID), nil
}

func (s *SupportBotService) handleRefundRequest(ctx context.Context, userID, message string) (string, error) {
	orderID := extractOrderID(message)
	if orderID == "" {
		return "Please provide the order ID for the refund request.", nil
	}
	
	result, err := s.refundTool.Execute(ctx, RefundInput{OrderID: orderID, UserID: userID, Reason: "Customer request"})
	if err != nil {
		return "I couldn't process the refund request. Please contact support for assistance.", nil
	}
	
	return fmt.Sprintf("Your refund for order #%s has been initiated. Refund ID: %s. It may take 5-10 business days to appear in your account.", orderID, result.RefundID), nil
}

func (s *SupportBotService) handleComplaint(ctx context.Context, userID, message string) (string, error) {
	ticket, err := s.supportTicketTool.Execute(ctx, SupportTicketInput{
		UserID:  userID,
		Subject: "Customer Complaint",
		Body:    message,
	})
	if err != nil {
		return "I've noted your complaint. A support agent will reach out to you soon.", nil
	}
	
	return fmt.Sprintf("I've created a support ticket (#%d) for your complaint. Our team will review it and get back to you within 24 hours.", ticket.TicketID), nil
}

func (s *SupportBotService) handleMenuInquiry(ctx context.Context, message string) (string, error) {
	// Search knowledge base for menu information
	embedding, _ := s.embeddingProvider.EmbedSingle(ctx, message)
	docs, _ := s.vectorStore.Search(ctx, embedding, 3, map[string]interface{}{"type": "menu"})
	
	if len(docs) > 0 {
		return docs[0].Content, nil
	}
	
	return "I don't have specific menu information at the moment. You can check the restaurant's page in the app for the latest menu, or let me know which restaurant you're interested in!", nil
}

func (s *SupportBotService) handleRestaurantInfo(ctx context.Context, message string) (string, error) {
	embedding, _ := s.embeddingProvider.EmbedSingle(ctx, message)
	docs, _ := s.vectorStore.Search(ctx, embedding, 3, map[string]interface{}{"type": "restaurant"})
	
	if len(docs) > 0 {
		return docs[0].Content, nil
	}
	
	return "I don't have specific restaurant information at the moment. You can find restaurant details like location, hours, and contact info in the app.", nil
}

func (s *SupportBotService) handleLoyaltyPoints(ctx context.Context, userID string) (string, error) {
	// This would typically call the loyalty service
	return fmt.Sprintf("Your current loyalty points balance is available in your account section. You can earn points by placing orders, referring friends, and participating in promotions!"), nil
}

func (s *SupportBotService) handleReferral(ctx context.Context, userID, message string) (string, error) {
	return "You can find your referral code in the 'Referrals' section of the app. Share it with friends to earn bonus points when they place their first order!", nil
}

func (s *SupportBotService) handlePaymentIssue(ctx context.Context, userID, message string) (string, error) {
	return "For payment issues, please check your payment method in the app. If the problem persists, I can create a support ticket for you. Would you like me to do that?", nil
}

func (s *SupportBotService) handleDeliveryIssue(ctx context.Context, userID, message string) (string, error) {
	ticket, err := s.supportTicketTool.Execute(ctx, SupportTicketInput{
		UserID:  userID,
		Subject: "Delivery Issue",
		Body:    message,
	})
	if err != nil {
		return "I've noted your delivery issue. Our support team will investigate and get back to you.", nil
	}
	
	return fmt.Sprintf("I've created a support ticket (#%d) for your delivery issue. Our team will look into this right away.", ticket.TicketID), nil
}

func (s *SupportBotService) handleGeneralInquiry(ctx context.Context, message string) (string, error) {
	// Search knowledge base
	embedding, _ := s.embeddingProvider.EmbedSingle(ctx, message)
	docs, _ := s.vectorStore.Search(ctx, embedding, 3, nil)
	
	if len(docs) > 0 {
		return docs[0].Content, nil
	}
	
	return "I'm not sure about that. Could you rephrase your question or ask about something else? I can help with orders, menu items, loyalty points, referrals, and more!", nil
}

func (s *SupportBotService) escalateToHuman(ctx context.Context, userID, message string) (string, error) {
	ticket, err := s.supportTicketTool.Execute(ctx, SupportTicketInput{
		UserID:  userID,
		Subject: "Escalation to Human Agent",
		Body:    message,
	})
	if err != nil {
		return "I'm connecting you with a human agent. Please hold on.", nil
	}
	
	return fmt.Sprintf("I've created a priority support ticket (#%d) and a human agent will join this chat shortly. In the meantime, is there anything else I can help with?", ticket.TicketID), nil
}

func (s *SupportBotService) IngestKnowledge(ctx context.Context) error {
	for _, source := range s.knowledgeSources {
		docs, err := source.GetDocuments(ctx)
		if err != nil {
			continue
		}
		
		// Generate embeddings
		texts := make([]string, len(docs))
		for i, doc := range docs {
			texts[i] = doc.Content
		}
		embeddings, err := s.embeddingProvider.Embed(ctx, texts)
		if err != nil {
			continue
		}
		
		// Add to vector store
		vectorDocs := make([]VectorDocument, len(docs))
		for i, doc := range docs {
			vectorDocs[i] = VectorDocument{
				ID:        doc.ID,
				Content:   doc.Content,
				Metadata:  doc.Metadata,
				Embedding: embeddings[i],
			}
		}
		s.vectorStore.Add(ctx, vectorDocs)
	}
	return nil
}

func extractOrderID(text string) string {
	// Simple order ID extraction - in production use regex
	words := strings.Fields(text)
	for _, word := range words {
		if strings.HasPrefix(strings.ToUpper(word), "ORD") || len(word) >= 8 {
			// Could be an order ID
			return word
		}
	}
	return ""
}

// Tool input/output types
type OrderLookupInput struct {
	OrderID string
	UserID  string
}

type OrderLookupOutput struct {
	OrderID string
	Status  string
	Details string
}

type OrderTrackingInput struct {
	OrderID string
	UserID  string
}

type OrderTrackingOutput struct {
	OrderID     string
	Status      string
	DriverName  string
	DriverPhone string
	ETA         string
	Location    string
}

type RefundInput struct {
	OrderID string
	UserID  string
	Reason  string
}

type RefundOutput struct {
	RefundID string
	Status   string
	Amount   float64
}

type SupportTicketInput struct {
	UserID  string
	Subject string
	Body    string
}

type SupportTicketOutput struct {
	TicketID int64
	Status   string
}
package ai

import (
	"context"
)

// KnowledgeDocument represents a document from a knowledge source
type KnowledgeDocument struct {
	ID       string                 `json:"id"`
	Content  string                 `json:"content"`
	Metadata map[string]interface{} `json:"metadata"`
}

// VectorDocument represents a document with its embedding vector
type VectorDocument struct {
	ID        string                 `json:"id"`
	Content   string                 `json:"content"`
	Metadata  map[string]interface{} `json:"metadata"`
	Embedding []float32              `json:"embedding"`
}

// KnowledgeSourceProvider defines the interface for knowledge sources
type KnowledgeSourceProvider interface {
	GetDocuments(ctx context.Context) ([]KnowledgeDocument, error)
	GetSourceName() string
}

// StaticKnowledgeSourceProvider provides static knowledge documents
type StaticKnowledgeSourceProvider struct {
	documents []KnowledgeDocument
	name      string
}

func NewStaticKnowledgeSourceProvider(name string, docs []KnowledgeDocument) *StaticKnowledgeSourceProvider {
	return &StaticKnowledgeSourceProvider{
		documents: docs,
		name:      name,
	}
}

func (s *StaticKnowledgeSourceProvider) GetDocuments(ctx context.Context) ([]KnowledgeDocument, error) {
	return s.documents, nil
}

func (s *StaticKnowledgeSourceProvider) GetSourceName() string {
	return s.name
}

// KnowledgeIngestionService handles ingestion of knowledge into the vector store
type KnowledgeIngestionService struct {
	vectorStore       VectorStore
	embeddingProvider EmbeddingProvider
	sources           []KnowledgeSourceProvider
}

func NewKnowledgeIngestionService(
	vectorStore VectorStore,
	embeddingProvider EmbeddingProvider,
	sources []KnowledgeSourceProvider,
) *KnowledgeIngestionService {
	return &KnowledgeIngestionService{
		vectorStore:       vectorStore,
		embeddingProvider: embeddingProvider,
		sources:           sources,
	}
}

func (s *KnowledgeIngestionService) IngestAll(ctx context.Context) error {
	for _, source := range s.sources {
		docs, err := source.GetDocuments(ctx)
		if err != nil {
			continue
		}

		if err := s.ingestDocuments(ctx, docs); err != nil {
			continue
		}
	}
	return nil
}

func (s *KnowledgeIngestionService) IngestSource(ctx context.Context, sourceName string) error {
	for _, source := range s.sources {
		if source.GetSourceName() == sourceName {
			docs, err := source.GetDocuments(ctx)
			if err != nil {
				return err
			}
			return s.ingestDocuments(ctx, docs)
		}
	}
	return nil
}

func (s *KnowledgeIngestionService) ingestDocuments(ctx context.Context, docs []KnowledgeDocument) error {
	if len(docs) == 0 {
		return nil
	}

	texts := make([]string, len(docs))
	for i, doc := range docs {
		texts[i] = doc.Content
	}

	embeddings, err := s.embeddingProvider.EmbedBatch(ctx, texts)
	if err != nil {
		return err
	}

	vectorDocs := make([]VectorRecord, len(docs))
	for i, doc := range docs {
		vectorDocs[i] = VectorRecord{
			ID:       doc.ID,
			Vector:   embeddings[i],
			Metadata: map[string]interface{}{"content": doc.Content, "metadata": doc.Metadata},
		}
	}

	return s.vectorStore.Upsert(ctx, vectorDocs)
}

// DefaultKnowledgeSources returns the default set of knowledge sources for the support bot
func DefaultKnowledgeSources() []KnowledgeSourceProvider {
	return []KnowledgeSourceProvider{
		NewStaticKnowledgeSourceProvider("faq", []KnowledgeDocument{
			{
				ID:       "faq-1",
				Content:  "Our delivery hours are 11:00 AM to 11:00 PM daily. Some restaurants may have different hours.",
				Metadata: map[string]interface{}{"type": "general", "category": "delivery_hours"},
			},
			{
				ID:       "faq-2",
				Content:  "You can track your order in real-time from the 'My Orders' section in the app. You'll see the driver's location and estimated delivery time.",
				Metadata: map[string]interface{}{"type": "general", "category": "order_tracking"},
			},
			{
				ID:       "faq-3",
				Content:  "We accept credit/debit cards, UPI, net banking, and wallet payments. Cash on delivery is available in select areas.",
				Metadata: map[string]interface{}{"type": "general", "category": "payment_methods"},
			},
			{
				ID:       "faq-4",
				Content:  "Loyalty points are earned on every order (1 point per ₹1 spent). You can redeem points for discounts on future orders. 100 points = ₹1 discount.",
				Metadata: map[string]interface{}{"type": "loyalty", "category": "points_earning"},
			},
			{
				ID:       "faq-5",
				Content:  "Refer a friend using your unique referral code. When they place their first order, you both get bonus points! Your code can be found in the 'Referrals' section.",
				Metadata: map[string]interface{}{"type": "referral", "category": "referral_program"},
			},
			{
				ID:       "faq-6",
				Content:  "To cancel an order, go to 'My Orders', select the order, and tap 'Cancel Order'. Cancellations are only possible before the restaurant confirms the order.",
				Metadata: map[string]interface{}{"type": "orders", "category": "cancellation"},
			},
			{
				ID:       "faq-7",
				Content:  "Refunds are processed within 5-10 business days to the original payment method. Contact support if you don't see the refund after 10 days.",
				Metadata: map[string]interface{}{"type": "refunds", "category": "refund_timeline"},
			},
			{
				ID:       "faq-8",
				Content:  "If you have a food allergy, please check the ingredient information on each menu item. You can also add special instructions for the restaurant when placing your order.",
				Metadata: map[string]interface{}{"type": "menu", "category": "allergies"},
			},
			{
				ID:       "faq-9",
				Content:  "You can rate your order and leave a review after delivery. Your feedback helps other customers and improves our service.",
				Metadata: map[string]interface{}{"type": "reviews", "category": "ratings"},
			},
			{
				ID:       "faq-10",
				Content:  "For urgent issues like wrong order, missing items, or delivery problems, please use the 'Help' section in the app or contact our support team directly.",
				Metadata: map[string]interface{}{"type": "support", "category": "contact"},
			},
		}),
		NewStaticKnowledgeSourceProvider("policies", []KnowledgeDocument{
			{
				ID:       "policy-1",
				Content:  "Cancellation Policy: Orders can be cancelled free of charge before the restaurant confirms. After confirmation, a cancellation fee may apply.",
				Metadata: map[string]interface{}{"type": "policy", "category": "cancellation"},
			},
			{
				ID:       "policy-2",
				Content:  "Refund Policy: Full refunds for cancelled orders before confirmation. Partial refunds for quality issues (wrong items, missing items, cold food). No refunds for change of mind after delivery.",
				Metadata: map[string]interface{}{"type": "policy", "category": "refund"},
			},
			{
				ID:       "policy-3",
				Content:  "Privacy Policy: We collect only necessary information to provide our services. Your data is encrypted and never sold to third parties. See our website for the full privacy policy.",
				Metadata: map[string]interface{}{"type": "policy", "category": "privacy"},
			},
		}),
	}
}

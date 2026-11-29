package service

import (
	"context"
	"strings"
)

// KnowledgeSourceProvider supplies knowledge documents.
type KnowledgeSourceProvider interface {
	Sources(ctx context.Context) []string
}

// StaticKnowledgeSourceProvider returns a fixed set of sources.
type StaticKnowledgeSourceProvider struct{ docs []string }

// NewStaticKnowledgeSourceProvider creates a static provider.
func NewStaticKnowledgeSourceProvider(docs ...string) *StaticKnowledgeSourceProvider {
	return &StaticKnowledgeSourceProvider{docs: docs}
}

// Sources returns the configured documents.
func (p *StaticKnowledgeSourceProvider) Sources(_ context.Context) []string { return p.docs }

// SupportBotService answers support queries using a knowledge base.
type SupportBotService struct {
	provider KnowledgeSourceProvider
}

// NewSupportBotService creates a support bot.
func NewSupportBotService(provider KnowledgeSourceProvider) *SupportBotService {
	return &SupportBotService{provider: provider}
}

// Answer returns the best-matching knowledge snippet for a query.
func (s *SupportBotService) Answer(ctx context.Context, query string) string {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return ""
	}
	var best string
	bestScore := 0
	for _, doc := range s.provider.Sources(ctx) {
		dl := strings.ToLower(doc)
		score := 0
		for _, w := range strings.Fields(q) {
			if strings.Contains(dl, w) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			best = doc
		}
	}
	if bestScore == 0 {
		return "I don't have information about that. A support agent will help you."
	}
	return best
}

// LoyaltyReconciliationService reconciles loyalty points.
type LoyaltyReconciliationService struct{}

// NewLoyaltyReconciliationService creates a reconciliation service.
func NewLoyaltyReconciliationService() *LoyaltyReconciliationService {
	return &LoyaltyReconciliationService{}
}

// Reconcile computes the delta between ledger sum and balance.
func (s *LoyaltyReconciliationService) Reconcile(ledgerSum, balance int64) (int64, bool) {
	delta := ledgerSum - balance
	return delta, delta == 0
}
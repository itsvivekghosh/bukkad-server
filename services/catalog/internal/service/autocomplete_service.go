package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/bhukkad/catalog/internal/model"
)

// Autocomplete operations
func (s *CatalogService) Suggest(ctx context.Context, prefix string, limit int) ([]model.AutocompleteSuggestion, error) {
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	if err := s.ensureAutocompleteLoaded(ctx); err != nil {
		return nil, err
	}

	s.autocomplete.mu.RLock()
	node := trieWalk(s.autocomplete.root, prefix)
	var matches []string
	if node != nil {
		sb := []rune(strings.ToLower(strings.TrimSpace(prefix)))
		const cap = 200
		trieCollect(node, sb, &matches, cap)
	}
	s.autocomplete.mu.RUnlock()

	return rankSuggestions(matches, prefix, limit), nil
}

func (s *CatalogService) ensureAutocompleteLoaded(ctx context.Context) error {
	s.autocomplete.mu.RLock()
	loaded := s.autocomplete.loaded
	s.autocomplete.mu.RUnlock()
	if loaded {
		return nil
	}
	return s.RefreshAutocomplete(ctx)
}

// RefreshAutocomplete rebuilds the in-memory autocomplete index from menu
// item names. Concurrent readers keep serving the previous index.
func (s *CatalogService) RefreshAutocomplete(ctx context.Context) error {
	if s.menuItemRepo == nil {
		return fmt.Errorf("menu item repository not configured")
	}
	names, err := s.menuItemRepo.ListAllMenuItemNames(ctx)
	if err != nil {
		return err
	}
	fresh := &trieNode{children: make(map[rune]*trieNode)}
	for _, name := range names {
		trieInsert(fresh, name)
	}

	s.autocomplete.mu.Lock()
	s.autocomplete.root = fresh
	s.autocomplete.loaded = true
	s.autocomplete.mu.Unlock()
	return nil
}

// trieInsert adds a word to the trie rooted at node and reports whether the
// word was non-empty.
func trieInsert(node *trieNode, word string) bool {
	word = strings.ToLower(strings.TrimSpace(word))
	if word == "" {
		return false
	}
	for _, r := range word {
		next, ok := node.children[r]
		if !ok {
			next = &trieNode{children: make(map[rune]*trieNode)}
			node.children[r] = next
		}
		node = next
	}
	node.terminal = true
	return true
}

// trieWalk returns the node reached by following prefix, or nil when the
// prefix is not present.
func trieWalk(root *trieNode, prefix string) *trieNode {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if prefix == "" {
		return nil
	}
	node := root
	for _, r := range prefix {
		next, ok := node.children[r]
		if !ok {
			return nil
		}
		node = next
	}
	return node
}

// trieCollect gathers up to cap completions beneath node into out.
func trieCollect(node *trieNode, sb []rune, out *[]string, cap int) {
	if node == nil || len(*out) >= cap {
		return
	}
	if node.terminal {
		*out = append(*out, string(sb))
	}
	for r, child := range node.children {
		if len(*out) >= cap {
			return
		}
		*out = append(*out, "")
		*out = (*out)[:len(*out)-1]
		sb = append(sb, r)
		trieCollect(child, sb, out, cap)
		sb = sb[:len(sb)-1]
	}
}

// rankSuggestions ranks raw autocomplete matches for a prefix. Exact matches
// score highest, then prefix matches, then shorter strings; ties break
// alphabetically. The result is capped at limit (clamped to [1, 50]).
func rankSuggestions(matches []string, prefix string, limit int) []model.AutocompleteSuggestion {
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	needle := strings.ToLower(strings.TrimSpace(prefix))

	type scored struct {
		text  string
		score float64
	}
	ranked := make([]scored, 0, len(matches))
	for _, m := range matches {
		lower := strings.ToLower(m)
		score := 0.0
		if lower == needle {
			score = 3.0
		} else if strings.HasPrefix(lower, needle) {
			score = 2.0
		} else if strings.Contains(lower, needle) {
			score = 1.0
		} else {
			continue
		}
		// Shorter completions rank slightly higher.
		score += 1.0 / float64(len(m)+1)
		ranked = append(ranked, scored{text: m, score: score})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].text < ranked[j].text
	})

	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	out := make([]model.AutocompleteSuggestion, 0, len(ranked))
	for _, r := range ranked {
		out = append(out, model.AutocompleteSuggestion{Text: r.text, Score: r.score})
	}
	return out
}
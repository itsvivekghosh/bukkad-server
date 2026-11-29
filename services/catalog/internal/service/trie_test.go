package service

import (
	"testing"
)

func TestTrie_InsertAndSearch(t *testing.T) {
	trie := NewTrie()
	trie.Insert("pizza", 10)
	trie.Insert("pizzeria", 5)
	trie.Insert("pasta", 8)
	trie.Insert("burger", 3)

	got := trie.Search("piz", 10)
	if len(got) != 2 {
		t.Fatalf("expected 2 results for 'piz', got %d: %v", len(got), got)
	}
	// pizza (weight 10) should come before pizzeria (weight 5)
	if got[0] != "pizza" {
		t.Fatalf("expected 'pizza' first, got %v", got)
	}
}

func TestTrie_NoMatch(t *testing.T) {
	trie := NewTrie()
	trie.Insert("pizza", 10)
	got := trie.Search("xyz", 10)
	if len(got) != 0 {
		t.Fatalf("expected no results, got %v", got)
	}
}

func TestTrie_Limit(t *testing.T) {
	trie := NewTrie()
	for i := 0; i < 10; i++ {
		trie.Insert("item"+string(rune('a'+i)), i)
	}
	got := trie.Search("item", 3)
	if len(got) > 3 {
		t.Fatalf("expected at most 3 results, got %d", len(got))
	}
}

func TestTrie_CaseInsensitive(t *testing.T) {
	trie := NewTrie()
	trie.Insert("Pizza", 10)
	got := trie.Search("piz", 10)
	if len(got) != 1 || got[0] != "pizza" {
		t.Fatalf("expected case-insensitive match 'pizza', got %v", got)
	}
}
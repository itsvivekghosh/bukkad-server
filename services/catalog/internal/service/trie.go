package service

import (
	"sort"
	"strings"
)

// Trie is a prefix tree for autocomplete suggestions.
type Trie struct {
	root *trieNode
}

type trieNode struct {
	children map[rune]*trieNode
	isWord   bool
	weight   int
}

// NewTrie creates an empty Trie.
func NewTrie() *Trie {
	return &Trie{root: &trieNode{children: make(map[rune]*trieNode)}}
}

// Insert adds a word with an optional weight (higher = more relevant).
func (t *Trie) Insert(word string, weight int) {
	word = strings.ToLower(strings.TrimSpace(word))
	if word == "" {
		return
	}
	node := t.root
	for _, r := range word {
		if node.children[r] == nil {
			node.children[r] = &trieNode{children: make(map[rune]*trieNode)}
		}
		node = node.children[r]
	}
	node.isWord = true
	node.weight = weight
}

// Search returns up to limit completions for the prefix, sorted by weight desc then alpha.
func (t *Trie) Search(prefix string, limit int) []string {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	node := t.root
	for _, r := range prefix {
		if node.children[r] == nil {
			return []string{}
		}
		node = node.children[r]
	}
	var results []string
	var walk func(n *trieNode, path string)
	walk = func(n *trieNode, path string) {
		if len(results) >= limit*5 { // collect extra for sorting
			return
		}
		if n.isWord {
			results = append(results, path)
		}
		for r, child := range n.children {
			walk(child, path+string(r))
		}
	}
	walk(node, prefix)

	// sort by weight desc, then alpha
	sort.Slice(results, func(i, j int) bool {
		wi := t.weightOf(results[i])
		wj := t.weightOf(results[j])
		if wi != wj {
			return wi > wj
		}
		return results[i] < results[j]
	})

	if len(results) > limit {
		results = results[:limit]
	}
	return results
}

func (t *Trie) weightOf(word string) int {
	node := t.root
	for _, r := range word {
		if node.children[r] == nil {
			return 0
		}
		node = node.children[r]
	}
	return node.weight
}
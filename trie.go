package main

import "fmt"

func main() {
	words := []string{"golang", "is", "cool"}
	trie := NewTrie()
	for _, w := range words {
		trie.Insert(w, 0)
	}

	fmt.Println(trie)
}

// Here I am thinking to build a trie or k-ary tree

// TrieNode of trie
type TrieNode struct {
	Children [26]*TrieNode
	isLast   bool
}

// NewTrie function creates a new node and returns the reference of it
func NewTrie() *TrieNode {
	return &TrieNode{Children: [26]*TrieNode{}, isLast: false}
}

// Insert function is used to insert a new word into the trie
func (t *TrieNode) Insert(word string, idx int) {
	if idx == len(word) {
		return
	}

	char := word[idx]
	i := int(char) - int('a')

	// If the item at index is nil
	if t.Children[i] == nil {
		t.Children[i] = NewTrie()
	}

	if idx == len(word)-1 {
		t.Children[i].isLast = true
	}

	t.Children[i].Insert(word, idx+1)
}

func (t *TrieNode) Find(word string, idx int) bool {
	if idx == len(word) {
		return t.isLast
	}

	i := int(word[idx] - 'a')
	if t.Children[i] == nil {
		return false
	}

	return t.Children[i].Find(word, idx+1)
}

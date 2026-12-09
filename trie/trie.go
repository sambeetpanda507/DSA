// Package trie implements a prefix tree (trie) for storing and searching
// lowercase words a-z.
package trie

// Trie is a node in a prefix tree; each node has up to 26 children.
type Trie struct {
	Children [26]*Trie
	isLast   bool
}

// NewTrie function creates a new node and returns the reference of it
func NewTrie() *Trie {
	return &Trie{Children: [26]*Trie{}, isLast: false}
}

// Insert function is used to insert a new word into the trie
func (t *Trie) Insert(word string, idx int) {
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

func (t *Trie) Find(word string, idx int) bool {
	if idx == len(word) {
		return t.isLast
	}

	i := int(word[idx] - 'a')
	if t.Children[i] == nil {
		return false
	}

	return t.Children[i].Find(word, idx+1)
}

func (t *Trie) StartsWith(prefix string, idx int) bool {
	if idx == len(prefix) {
		return true
	}

	i := int(prefix[idx] - 'a')
	if t.Children[i] == nil {
		return false
	}

	return t.Children[i].StartsWith(prefix, idx+1)
}

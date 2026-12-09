package main

func main() {}

type Trie struct {
	Children [26]*Trie
	IsLast   bool
}

func Constructor() Trie {
	trie := Trie{}
	return trie
}

func (this *Trie) Insert(word string) {
	var helper func(t *Trie, word string, idx int)
	helper = func(node *Trie, word string, idx int) {
		if idx == len(word) {
			return
		}

		i := int(word[idx] - 'a')
		if node.Children[i] == nil {
			t := Constructor()
			node.Children[i] = &t
		}

		if idx == len(word)-1 {
			node.Children[i].IsLast = true
		}

		helper(node.Children[i], word, idx+1)
	}

	helper(this, word, 0)
}

func (this *Trie) Search(word string) bool {
	var helper func(node *Trie, word string, idx int) bool
	helper = func(node *Trie, word string, idx int) bool {
		if idx == len(word) {
			return node.IsLast
		}

		i := int(word[idx] - 'a')
		if node.Children[i] == nil {
			return false
		}

		return helper(node.Children[i], word, idx+1)
	}

	return helper(this, word, 0)
}

func (this *Trie) StartsWith(word string) bool {
	var helper func(node *Trie, word string, idx int) bool
	helper = func(node *Trie, word string, idx int) bool {
		if idx == len(word) {
			return true
		}

		i := int(word[idx] - 'a')
		if node.Children[i] == nil {
			return false
		}

		return helper(node.Children[i], word, idx+1)
	}

	return helper(this, word, 0)
}

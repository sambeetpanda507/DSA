package main

import "fmt"

func main() {
	dict := Constructor()
	dict.AddWord("bad")
	dict.AddWord("dad")
	dict.AddWord("mad")
	isPresent := dict.Search("b..")
	fmt.Println(isPresent)
}

type WordDictionary struct {
	children [26]*WordDictionary
	isLast   bool
}

func Constructor() WordDictionary {
	return WordDictionary{}
}

func (this *WordDictionary) AddWord(word string) {
	var helper func(node *WordDictionary, word string, idx int)
	helper = func(node *WordDictionary, word string, idx int) {
		if idx == len(word) {
			return
		}

		i := int(word[idx] - 'a')
		if node.children[i] == nil {
			n := Constructor()
			node.children[i] = &n
		}

		if idx == len(word)-1 {
			node.children[i].isLast = true
		}

		helper(node.children[i], word, idx+1)
	}

	helper(this, word, 0)
}

func (this *WordDictionary) Search(word string) bool {
	var helper func(node *WordDictionary, word string, idx int) bool
	helper = func(node *WordDictionary, word string, idx int) bool {
		if idx == len(word) {
			return node.isLast
		}

		// Check if the current char is .
		i := int(word[idx] - 'a')
		if word[idx] == '.' {
			matchCount := 0
			for j := range len(node.children) {
				if node.children[j] != nil && helper(node.children[j], word, idx+1) {
					matchCount++
				}
			}

			return matchCount > 0
		}

		if node.children[i] == nil {
			return false
		}

		return helper(node.children[i], word, idx+1)
	}

	return helper(this, word, 0)
}

/**
 * Your WordDictionary object will be instantiated and called as such:
 * obj := Constructor();
 * obj.AddWord(word);
 * param_2 := obj.Search(word);
 */

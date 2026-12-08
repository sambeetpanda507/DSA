package main

import (
	"fmt"
)

func main() {
	words := []string{"golang", "is", "cool"}
	fmt.Printf("words: %s\n", words)
}

// Here I am thinking to build a trie or k-ary tree

// Node of trie
type Node struct {
	Children []*Node
	isLast   bool
}

// NewNode function creates a new node and returns the reference of it
func NewNode() *Node {
	return &Node{Children: []*Node{}, isLast: false}
}

// Insert function is used to insert a new word into the trie
func Insert(word string) {}

// Find function is used to find a single word in the trie and returns a bool value
// func Find(word string) bool {
// }

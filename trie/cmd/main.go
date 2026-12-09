package main

import (
	"fmt"
	"trie"
)

func main() {
	t := trie.NewTrie()
	t.Insert("is", 0)
	fmt.Println(t.Find("is", 0))      // true
	fmt.Println(t.Find("i", 0))       // false
	fmt.Println(t.StartsWith("i", 0)) // true
}

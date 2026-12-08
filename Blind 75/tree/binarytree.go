package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func buildTree(seq []int, i *int) *TreeNode {
	if *i == len(seq) {
		*i = *i + 1
		return nil
	}

	if seq[*i] == -1 {
		*i = *i + 1
		return nil
	}

	root := &TreeNode{Val: seq[*i], Left: nil, Right: nil}
	*i = *i + 1
	root.Left = buildTree(seq, i)
	root.Right = buildTree(seq, i)
	return root
}

// Build the tree from the pre-order sequence (DLR) -> process the root, then process the left and process the right
func main() {
	// pre order sequence
	seq := []int{1, 2, -1, -1, 1, -1, -1}
	i := 0
	p := buildTree(seq, &i)

	seq = []int{1, 1, -1, -1, 2, -1, -1}
	i = 0
	q := buildTree(seq, &i)
	isSame := isSameTree(p, q)
	fmt.Printf("isSame: %v", isSame)
}
